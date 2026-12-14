package build

import (
	"strings"
	"testing"

	"bluefire/internal/host"
)

func TestChromeDefault(t *testing.T) {
	h := host.NewFakeWindows(true)
	h.PkgRemove("Google Chrome")
	st := map[string]string{}
	chromeDefault(h, st, &Options{})
	if ok, _, _ := h.Package("Google Chrome"); !ok {
		t.Fatal("Chrome was not installed")
	}
	if v, ok, _ := h.RegGet(defAssocKey, "DefaultAssociationsConfiguration"); !ok || v != defAssocXML {
		t.Fatalf("default-associations policy = %q, %v", v, ok)
	}
	if x := host.ReadString(h, defAssocXML); len(x) == 0 || !strings.Contains(x, `Identifier="https" ProgId="ChromeHTML"`) {
		t.Fatalf("associations file wrong: %q", x)
	}
	revertBase(h, st)
	if _, ok, _ := h.RegGet(defAssocKey, "DefaultAssociationsConfiguration"); ok || host.Exists(h, defAssocXML) {
		t.Fatal("revert left the default-browser setting behind")
	}
	if ok, _, _ := h.Package("Google Chrome"); ok {
		t.Fatal("revert left Chrome installed")
	}
}
