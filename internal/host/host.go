// Package host is the only way check modules touch a machine. Three
// implementations exist: linux, windows, and an in-memory fake used by tests.
package host

import (
	"errors"
	"sort"
	"strings"
)

type Distro struct {
	ID      string // ubuntu, linuxmint, debian, windows, freebsd
	Version string // "22.04", "21.3", "12", "10.0.19045", "15.0"
	Server  bool   // Windows Server
}

type FileInfo struct {
	Mode  uint32 // unix permission bits including 04000/02000/01000
	Owner string
	Group string
	Size  int64
	IsDir bool
}

type User struct {
	Name       string
	UID, GID   int
	Comment    string
	Home       string
	Shell      string
	Hash       string // Linux shadow hash ("" = empty password). Unused on Windows.
	Disabled   bool   // locked (Linux) or disabled (Windows)
	MustChange bool   // password must be changed at next logon
}

type UserSpec struct {
	Name    string
	UID     int // -1 = automatic
	System  bool
	Home    string // "" = default
	NoHome  bool
	Shell   string // "" = default
	Comment string
	DupUID  bool // allow a non-unique UID (hidden UID-0 accounts)
}

type UserChange struct {
	Shell      *string
	Disabled   *bool
	MustChange *bool
}

type Group struct {
	Name    string
	GID     int
	Members []string
}

// Service startup types.
const (
	Auto     = "auto"
	Manual   = "manual"
	Disabled = "disabled"
)

type Service struct {
	Exists  bool
	Startup string
	Active  bool
}

var ErrNotExist = errors.New("does not exist")
var ErrUnsupported = errors.New("not supported on this platform")

type Host interface {
	OS() string // "linux", "windows" or "freebsd"
	Distro() Distro

	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte, mode uint32) error // creates parent directories
	Remove(path string) error                              // nil if already absent
	RemoveAll(path string) error
	MkdirAll(path string, mode uint32) error
	Stat(path string) (FileInfo, error) // ErrNotExist if absent
	Chmod(path string, mode uint32) error
	Chown(path, user, group string) error
	List(dir string) ([]string, error) // entry names, sorted
	Walk(root string, fn func(path string, fi FileInfo) error) error

	Users() ([]User, error)
	Groups() ([]Group, error)
	UserAdd(UserSpec) error
	UserDel(name string) error
	UserMod(name string, c UserChange) error
	SetPassword(name, plain, salt string) error // plain "" = empty password
	PasswordIs(name, plain string) (bool, error)
	GroupAdd(name string) error
	GroupDel(name string) error
	GroupAddMember(group, user string) error
	GroupDelMember(group, user string) error

	Service(name string) (Service, error)
	ServiceSet(name, startup string, active *bool) error // startup "" = leave

	Package(name string) (installed bool, version string, err error)
	PkgInstall(names ...string) error
	PkgRemove(names ...string) error

	// Policy stores: "sysctl", "secpol", "auditpol", "defender", "netaccounts".
	PolicyGet(domain, key string) (string, error)
	PolicySet(domain, key, value string) error

	RegGet(key, name string) (value string, ok bool, err error)
	RegSet(key, name, typ, value string) error // typ: REG_DWORD, REG_SZ
	RegDel(key, name string) error             // name "" deletes the key

	Run(name string, args ...string) (out string, code int, err error)
}

// ---- helpers shared by modules ----

func Exists(h Host, path string) bool {
	_, err := h.Stat(path)
	return err == nil
}

func FindUser(h Host, name string) (User, bool) {
	us, _ := h.Users()
	for _, u := range us {
		if eqName(h, u.Name, name) {
			return u, true
		}
	}
	return User{}, false
}

func FindGroup(h Host, name string) (Group, bool) {
	gs, _ := h.Groups()
	for _, g := range gs {
		if eqName(h, g.Name, name) {
			return g, true
		}
	}
	return Group{}, false
}

func eqName(h Host, a, b string) bool {
	if h.OS() == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// Unix reports whether h is a Unix-like machine (Linux or FreeBSD).
func Unix(h Host) bool { return h.OS() != "windows" }

// InGroup reports membership, including (on Unix) primary-group membership.
func InGroup(h Host, group, user string) bool {
	g, ok := FindGroup(h, group)
	if !ok {
		return false
	}
	for _, m := range g.Members {
		if eqName(h, m, user) {
			return true
		}
	}
	if u, ok := FindUser(h, user); ok && Unix(h) && u.GID == g.GID {
		return true
	}
	return false
}

// AdminGroups are the groups that confer administrator rights.
func AdminGroups(h Host) []string {
	switch h.OS() {
	case "windows":
		return []string{"Administrators"}
	case "freebsd":
		return []string{"wheel"} // su, and the %wheel rule in sudoers / doas.conf
	}
	return []string{"sudo", "admin", "wheel"}
}

// AdminGroup is the group Bluefire adds admins to.
func AdminGroup(h Host) string { return AdminGroups(h)[0] }

func IsAdmin(h Host, user string) bool {
	for _, g := range AdminGroups(h) {
		if InGroup(h, g, user) {
			return true
		}
	}
	return false
}

func ReadString(h Host, path string) string {
	b, err := h.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

func Bool(b bool) *bool    { return &b }
func Str(s string) *string { return &s }
func SortedCopy(s []string) []string {
	c := append([]string(nil), s...)
	sort.Strings(c)
	return c
}

// HomeOf returns the home directory of a user (or the conventional path).
func HomeOf(h Host, user string) string {
	if u, ok := FindUser(h, user); ok && u.Home != "" {
		return u.Home
	}
	if h.OS() == "windows" {
		return `C:\Users\` + user
	}
	return "/home/" + user
}

// DesktopOf returns where files for a user's desktop go. On Windows an
// account that has never logged on has no profile yet, and creating
// C:\Users\<name> by hand would make Windows build the real profile somewhere
// else; such accounts get the shared Public desktop instead.
func DesktopOf(h Host, user string) string {
	home := HomeOf(h, user)
	if h.OS() == "windows" && !Exists(h, home) {
		return `C:\Users\Public\Desktop`
	}
	return Join(h, home, "Desktop")
}

// Join joins path elements with the host's separator.
func Join(h Host, elem ...string) string {
	sep := "/"
	if h.OS() == "windows" {
		sep = `\`
	}
	return strings.Join(elem, sep)
}
