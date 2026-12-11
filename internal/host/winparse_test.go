package host

import (
	"errors"
	"strings"
	"testing"
)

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

func TestEnabledFeaturesJSON(t *testing.T) {
	fail := errors.New("timed out")
	cases := []struct {
		name          string
		cim, dism     error
		want          string
		wantErr       bool
		wantDISMCalls int
	}{
		{"wmi answers", nil, nil, `["TFTP"]`, false, 0},
		{"wmi fails, dism answers", fail, nil, `["dism"]`, false, 1},
		{"both fail: error, not an empty list", fail, fail, "", true, 1},
	}
	for _, c := range cases {
		dismCalls := 0
		run := func(s string) (string, error) {
			if s == featuresCIM {
				return `["TFTP"]`, c.cim
			}
			dismCalls++
			if c.dism != nil {
				return "", c.dism
			}
			return `["dism"]`, nil
		}
		got, err := enabledFeaturesJSON(run)
		if (err != nil) != c.wantErr || got != c.want || dismCalls != c.wantDISMCalls {
			t.Errorf("%s: got %q, %v (dism calls %d)", c.name, got, err, dismCalls)
		}
	}
}

func TestEnableFeature(t *testing.T) {
	fail := errors.New("One or several parent features are disabled")
	cases := []struct {
		name         string
		cmdlet, dism error
		wantErr      bool
		wantDISM     bool
	}{
		{"cmdlet works", nil, nil, false, false},
		{"cmdlet fails, dism.exe works", fail, nil, false, true},
		{"both fail: the cmdlet's error", fail, errors.New("dism.exe exit 50"), true, true},
	}
	for _, c := range cases {
		usedDISM := false
		run := func(s string) (string, error) {
			if strings.Contains(s, "dism.exe") {
				usedDISM = true
				if !strings.Contains(s, "/featurename:'TFTP' /all") {
					t.Errorf("%s: dism.exe call %q", c.name, s)
				}
				return "", c.dism
			}
			return "", c.cmdlet
		}
		err := enableFeature(run, "TFTP")
		if (err != nil) != c.wantErr || usedDISM != c.wantDISM || (c.wantErr && err != fail) {
			t.Errorf("%s: err %v, dism used %v", c.name, err, usedDISM)
		}
	}
}
