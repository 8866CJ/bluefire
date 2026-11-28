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
	for k, v := range map[string]string{"MinimumPasswordAge": "0", "MaximumPasswordAge": "42", "MinimumPasswordLength": "0", "PasswordComplexity": "0",
		"PasswordHistorySize": "0", "LockoutBadCount": "0", "ResetLockoutCount": "30", "LockoutDuration": "30", "ClearTextPassword": "0"} {
		f.PolicySet("secpol", k, v)
	}
	for _, k := range []string{"Logon", "Logoff", "Account Lockout", "User Account Management", "Security Group Management", "Audit Policy Change", "Process Creation", "Credential Validation", "Sensitive Privilege Use"} {
		f.PolicySet("auditpol", k, "No Auditing")
	}
	f.PolicySet("defender", "pref:DisableRealtimeMonitoring", "False")
	f.PolicySet("defender", "pref:MAPSReporting", "2")
	f.PolicySet("defender", "status:IsTamperProtected", "False")
	f.PolicySet("iis", "directoryBrowse", "false")
	f.PolicySet("iis", "ftpAnonymous", "false")
	f.pkgs["mozilla firefox"] = "1.0"
	ok := func(*Fake, []string) (string, int) { return "", 0 }
	for _, c := range []string{"sc.exe", "msg.exe", "wevtutil.exe"} {
		f.Cmds[c] = ok
	}
	return f
}
