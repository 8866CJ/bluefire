package host

import "testing"

func TestWindowsParsers(t *testing.T) {
	raw := "\xff\xfe" // BOM
	for _, r := range "[System Access]\r\nMinimumPasswordLength = 7\r\nPasswordComplexity = 0\r\nNewAdministratorName = \"Administrator\"\r\n" {
		raw += string([]byte{byte(r), 0})
	}
	p := ParseSecedit(DecodeUTF16([]byte(raw)))
	if p["minimumpasswordlength"] != "7" || p["passwordcomplexity"] != "0" || p["newadministratorname"] != "Administrator" {
		t.Fatalf("secedit: %v", p)
	}
	a := ParseAuditpol("Machine Name,Policy Target,Subcategory,Subcategory GUID,Inclusion Setting,Exclusion Setting\r\nPC,System,Logon,{0CCE9215-69AE-11D9-BED3-505054503030},Success and Failure,\r\nPC,System,Logoff,{0CCE9216},No Auditing,\r\n")
	if a["logon"] != "Success and Failure" || a["logoff"] != "No Auditing" {
		t.Fatalf("auditpol: %v", a)
	}
	if s, f := AuditFlags("Success and Failure"); s != "enable" || f != "enable" {
		t.Fatal("flags")
	}
	if s, f := AuditFlags("No Auditing"); s != "disable" || f != "disable" {
		t.Fatal("flags none")
	}
	if StripDomain(`DESKTOP-1\mina`) != "mina" || StripDomain("mina") != "mina" {
		t.Fatal("StripDomain")
	}
	if !IcaclsGrantsEveryone("C:\\Shares Everyone:(OI)(CI)(F)\n          BUILTIN\\Administrators:(F)\n") ||
		IcaclsGrantsEveryone("C:\\Shares Everyone:(OI)(CI)(RX)\n") || IcaclsGrantsEveryone("C:\\x BUILTIN\\Users:(F)\n") {
		t.Fatal("icacls")
	}
}
