package host

import (
	"regexp"
	"strconv"
	"strings"
)

// Parsers for FreeBSD output, kept free of build tags so they are tested everywhere.

// parseMasterPasswd reads /etc/master.passwd:
// name:password:uid:gid:class:change:expire:gecos:home:shell
func parseMasterPasswd(data string, now int64) []User {
	var out []User
	for _, line := range strings.Split(data, "\n") {
		f := strings.Split(line, ":")
		if len(f) < 10 || strings.HasPrefix(line, "#") {
			continue
		}
		u := User{Name: f[0], Hash: f[1], Comment: f[7], Home: f[8], Shell: f[9]}
		u.UID, _ = strconv.Atoi(f[2])
		u.GID, _ = strconv.Atoi(f[3])
		// "*" (no login) and "*LOCKED*…" (pw lock) cannot log in with a password
		u.Disabled = strings.HasPrefix(f[1], "*")
		// change: when the password must next be changed (seconds since the epoch, 0 = never)
		if ch, err := strconv.ParseInt(f[5], 10, 64); err == nil && ch != 0 && ch <= now {
			u.MustChange = true
		}
		out = append(out, u)
	}
	return out
}

var rcvarLine = regexp.MustCompile(`(?m)^([A-Za-z0-9_]+)=`)

// parseRcvar takes the output of `service <name> rcvar` and returns the
// variable that enables the service (sshd_enable), or "".
func parseRcvar(out string) string {
	if m := rcvarLine.FindStringSubmatch(out); m != nil {
		return m[1]
	}
	return ""
}
