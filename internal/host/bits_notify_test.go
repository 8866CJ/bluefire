package host

import "strings"
import "testing"

func TestBitsNotifyCmd(t *testing.T) {
	got := bitsNotifyCmd("sync", `C:\ProgramData\sync.cmd`)
	want := `bitsadmin /SetNotifyCmdLine sync C:\Windows\System32\cmd.exe "/c C:\ProgramData\sync.cmd"`
	if got != want {
		t.Fatalf("got %s", got)
	}
	spaced := bitsNotifyCmd("my job", `C:\ProgramData\my job.cmd`)
	if !strings.Contains(spaced, `"my job"`) || !strings.Contains(spaced, `"/c C:\ProgramData\my job.cmd"`) {
		t.Fatalf("spaces not quoted: %s", spaced)
	}
}

func TestStubUninstallID(t *testing.T) {
	if got := stubUninstallID("TightVNC"); got != "bf-stub-tightvnc" {
		t.Fatalf("got %s", got)
	}
}
