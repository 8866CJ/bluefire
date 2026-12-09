package engine

import (
	"encoding/base64"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestToastScript(t *testing.T) {
	s := toastScript("It's <b>&", "a\"b'c", `C:\x\gain.wav`, true)
	for _, w := range []string{"$t='It''s <b>&'", "$b='a\"b''c'", `SoundPlayer('C:\x\gain.wav')`, "SecurityElement]::Escape", "msg.exe", "1AC14E77"} {
		if !strings.Contains(s, w) {
			t.Errorf("missing %q in script:\n%s", w, s)
		}
	}
	if strings.Contains(toastScript("t", "b", "w.wav", false), "SoundPlayer") {
		t.Error("sound played with sounds off")
	}
}

func TestEncodedCommand(t *testing.T) {
	raw, err := base64.StdEncoding.DecodeString(encodedCommand("Write-Host 'é'"))
	if err != nil || len(raw)%2 != 0 {
		t.Fatal(err, len(raw))
	}
	u := make([]uint16, len(raw)/2)
	for i := range u {
		u[i] = uint16(raw[2*i]) | uint16(raw[2*i+1])<<8
	}
	if got := string(utf16.Decode(u)); got != "Write-Host 'é'" {
		t.Errorf("roundtrip %q", got)
	}
}

func TestToastFallbackOnFake(t *testing.T) {
	if windowsToast != nil && windowsToast(nil, "x") {
		t.Error("launcher must refuse a non-Windows host")
	}
}
