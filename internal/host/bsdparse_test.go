package host

import "testing"

func TestParseMasterPasswd(t *testing.T) {
	data := "# comment\nroot:*:0:0::0:0:Charlie &:/root:/bin/sh\n" +
		"kestrel:$6$salt$hash:1001:1001::0:0:Kestrel:/home/kestrel:/bin/sh\n" +
		"tobias:*LOCKED*$6$s$h:1002:1002::1:0::/home/tobias:/bin/sh\n" +
		"mina:$6$s$h:1003:1003::9999999999:0::/home/mina:/bin/sh\n"
	us := parseMasterPasswd(data, 1700000000)
	if len(us) != 4 {
		t.Fatalf("got %d users", len(us))
	}
	if us[1].Name != "kestrel" || us[1].UID != 1001 || us[1].Home != "/home/kestrel" || us[1].Disabled || us[1].MustChange {
		t.Errorf("kestrel: %+v", us[1])
	}
	if !us[2].Disabled || !us[2].MustChange {
		t.Errorf("tobias should be locked and due a password change: %+v", us[2])
	}
	if us[3].MustChange {
		t.Errorf("mina's change date is in the future: %+v", us[3])
	}
}

func TestParseRcvar(t *testing.T) {
	out := "# sshd\n#\nsshd_enable=\"YES\"\n#   (default: \"\")\n\n"
	if v := parseRcvar(out); v != "sshd_enable" {
		t.Errorf("got %q", v)
	}
}

func TestFakeChflags(t *testing.T) {
	f := NewFakeFreeBSD()
	f.WriteFile("/etc/x", []byte("x"), 0o644)
	f.PolicySet("flags", "/etc/x", "schg,uarch")
	if v, _ := f.PolicyGet("flags", "/etc/x"); v != "schg,uarch" {
		t.Fatalf("flags %q", v)
	}
	f.PolicySet("flags", "/etc/x", "noschg")
	if v, _ := f.PolicyGet("flags", "/etc/x"); v != "uarch" {
		t.Fatalf("flags after noschg %q", v)
	}
	f.Remove("/etc/x")
	if _, err := f.PolicyGet("flags", "/etc/x"); err == nil {
		t.Fatal("flags of a removed file still readable")
	}
}
