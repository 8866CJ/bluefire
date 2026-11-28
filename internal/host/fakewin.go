package host

// NewFakeWindows returns a fake Windows 10/11 or Server machine.
func NewFakeWindows(server bool) *Fake {
	f := newFake("windows", Distro{ID: "windows", Version: "10.0.19045", Server: server})
	f.users = []User{
		{Name: "Administrator", UID: 500, Disabled: true, Home: `C:\Users\Administrator`},
		{Name: "Guest", UID: 501, Disabled: true},
		{Name: "DefaultAccount", UID: 503, Disabled: true},
	}
	f.groups = []Group{{Name: "Administrators", GID: 544, Members: []string{"Administrator"}}, {Name: "Users", GID: 545}, {Name: "Guests", GID: 546, Members: []string{"Guest"}}, {Name: "Remote Desktop Users", GID: 555}}
	for _, d := range []string{`C:\Windows\System32`, `C:\Users\Public`, `C:\ProgramData\Microsoft\Windows\Start Menu\Programs\StartUp`, `C:\inetpub\wwwroot`, `C:\Program Files`, `C:\Windows\System32\Tasks`} {
		f.MkdirAll(d, 0o755)
	}
	for _, u := range []string{"kestrel", "orla", "tobias", "mina"} {
		f.UserAdd(UserSpec{Name: u, UID: -1})
		f.SetPassword(u, "Start#"+u+"1", "")
		f.GroupAddMember("Users", u)
	}
	f.GroupAddMember("Administrators", "kestrel")
	f.GroupAddMember("Administrators", "orla")
	for n, st := range map[string]string{"TermService": Manual, "RemoteRegistry": Disabled, "LanmanServer": Auto, "Spooler": Auto, "WinDefend": Auto, "mpssvc": Auto, "wuauserv": Manual, "EventLog": Auto, "W3SVC": Auto, "FTPSVC": Auto, "SNMP": Auto, "TlntSvr": Disabled, "upnphost": Manual, "SSDPSRV": Manual, "WinRM": Manual} {
		f.AddService(n, st, st == Auto)
	}
	return f
}
