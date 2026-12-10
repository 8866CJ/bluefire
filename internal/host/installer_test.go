package host

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindInstaller(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"7z1900-x64.msi", "npp.7.9.5.Installer.x64.exe", "Firefox Setup 102.15.0esr.msi", "vlc-3.0.11-win64.msi", "vlc-notes.txt", "googlechromestandaloneenterprise64.msi", "FileZilla_Server_1.13.1_win64-setup.exe", "CCleaner-ccsetup.exe"} {
		os.WriteFile(filepath.Join(dir, f), nil, 0o644)
	}
	for name, want := range map[string]string{
		"VLC":                       "vlc-3.0.11-win64.msi", // the build failure: upper-case name, lower-case file
		"7z1900-x64":                "7z1900-x64.msi",
		"npp.7.9.5.Installer.x64":   "npp.7.9.5.Installer.x64.exe",
		"Firefox Setup 102.15.0esr": "Firefox Setup 102.15.0esr.msi",
		"firefox":                   "Firefox Setup 102.15.0esr.msi",
		"notepad++":                 "", // not a substring of the file name
		"Wireshark":                 "",
		"Google Chrome":             "googlechromestandaloneenterprise64.msi",  // spaces ignored
		"FileZilla Server":          "FileZilla_Server_1.13.1_win64-setup.exe", // underscore vs space
		"CCleaner":                  "CCleaner-ccsetup.exe",
	} {
		got := FindInstaller(dir, name)
		if want == "" {
			if got != "" {
				t.Errorf("%s: found %s, want none", name, got)
			}
			continue
		}
		if filepath.Base(got) != want {
			t.Errorf("%s: found %q, want %s", name, got, want)
		}
	}
	if FindInstaller(filepath.Join(dir, "missing"), "VLC") != "" {
		t.Error("a missing cache folder must find nothing")
	}
}
