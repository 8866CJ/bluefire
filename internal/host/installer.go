package host

import (
	"os"
	"path/filepath"
	"strings"
)

// FindInstaller returns the installer in dir for a program name, or "": a .msi whose name starts with
// name, then one that contains it, then the same for .exe. Matching ignores case: filepath.Glob is
// case-sensitive even on Windows, so "VLC" never found vlc-3.0.11-win64.msi and the build failed.
func FindInstaller(dir, name string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	n := strings.ToLower(name)
	for _, p := range []struct {
		ext    string
		prefix bool
	}{{".msi", true}, {".msi", false}, {".exe", true}, {".exe", false}} {
		for _, e := range entries { // ReadDir is sorted by name: the result is deterministic
			f := strings.ToLower(e.Name())
			if e.IsDir() || !strings.HasSuffix(f, p.ext) {
				continue
			}
			if (p.prefix && strings.HasPrefix(f, n)) || (!p.prefix && strings.Contains(f, n)) {
				return filepath.Join(dir, e.Name())
			}
		}
	}
	// Second pass on letters and digits only: "Google Chrome" finds googlechromestandaloneenterprise64.msi
	// and "FileZilla Server" finds FileZilla_Server_1.13.1_win64-setup.exe.
	if a := alnumOnly(n); a != "" {
		for _, ext := range []string{".msi", ".exe"} {
			for _, e := range entries {
				f := strings.ToLower(e.Name())
				if !e.IsDir() && strings.HasSuffix(f, ext) && strings.Contains(alnumOnly(strings.TrimSuffix(f, ext)), a) {
					return filepath.Join(dir, e.Name())
				}
			}
		}
	}
	return ""
}

func alnumOnly(s string) string {
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, s)
}
