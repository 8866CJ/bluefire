package checks

import "errors"
import "testing"

func TestMissingWindowsInstaller(t *testing.T) {
	if !missingWindowsInstaller(errors.New(`cannot install "TightVNC": set packages.msi_cache to a directory holding its installer`)) {
		t.Fatal("empty cache")
	}
	if !missingWindowsInstaller(errors.New(`no installer matching "TightVNC" in C:\cache`)) {
		t.Fatal("missing file")
	}
	if missingWindowsInstaller(errors.New("msiexec failed")) {
		t.Fatal("a real install failure is not a missing installer")
	}
	if missingWindowsInstaller(nil) {
		t.Fatal("nil")
	}
}
