//go:build linux

package host

import (
	"os"
	"path/filepath"
	"testing"
)

// These touch only a temp directory, so they are safe on a developer machine.
func TestLinuxWriteFileKeepsSymlinksAndModes(t *testing.T) {
	dir := t.TempDir()
	l := &Linux{}
	real := filepath.Join(dir, "available", "security.conf")
	link := filepath.Join(dir, "enabled", "security.conf")
	if err := l.WriteFile(real, []byte("ServerTokens OS\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Dir(link), 0o755)
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if err := l.WriteFile(link, []byte("ServerTokens Prod\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Lstat(link); st.Mode()&os.ModeSymlink == 0 {
		t.Fatal("WriteFile replaced a symlink with a regular file")
	}
	if b, _ := os.ReadFile(real); string(b) != "ServerTokens Prod\n" {
		t.Fatalf("target not updated: %q", b)
	}
	fi, err := l.Stat(real)
	if err != nil || fi.Mode != 0o640 {
		t.Fatalf("mode: %o %v", fi.Mode, err)
	}
	if err := l.Chmod(real, 0o4755); err != nil {
		t.Fatal(err)
	}
	if fi, _ = l.Stat(real); fi.Mode != 0o4755 {
		t.Fatalf("setuid bit lost: %o", fi.Mode)
	}
	if err := l.Remove(filepath.Join(dir, "missing")); err != nil {
		t.Fatal("removing a missing file must not be an error")
	}
	if _, err := l.Stat(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("Stat of a missing file must fail")
	}
}
