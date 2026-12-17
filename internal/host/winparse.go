package host

import (
	"encoding/csv"
	"strings"
	"unicode/utf16"
)

// Parsers for the output of Windows tools. They live in an untagged file so
// they are unit-tested on every platform.

// DecodeUTF16 turns the UTF-16LE (with or without BOM) that secedit writes
// into a Go string; other input is returned unchanged.
func DecodeUTF16(b []byte) string {
	if len(b) >= 2 && b[0] == 0xff && b[1] == 0xfe {
		b = b[2:]
	} else if len(b) < 2 || b[1] != 0 {
		return string(b)
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	return string(utf16.Decode(u))
}

// ParseSecedit reads "key = value" pairs from a secedit /export file.
func ParseSecedit(text string) map[string]string {
	out := map[string]string{}
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		if k, v, ok := strings.Cut(l, "="); ok && !strings.HasPrefix(strings.TrimSpace(l), "[") {
			out[strings.ToLower(strings.TrimSpace(k))] = strings.Trim(strings.TrimSpace(v), `"`)
		}
	}
	return out
}

// ParseAuditpol reads `auditpol /get /category:* /r` CSV into
// subcategory → inclusion setting ("Success and Failure", "No Auditing", …).
func ParseAuditpol(text string) map[string]string {
	out := map[string]string{}
	r := csv.NewReader(strings.NewReader(strings.ReplaceAll(text, "\r", "")))
	r.FieldsPerRecord = -1
	rows, _ := r.ReadAll()
	sub, inc := 2, 4
	for i, row := range rows {
		if i == 0 {
			for j, h := range row {
				switch strings.ToLower(strings.TrimSpace(h)) {
				case "subcategory":
					sub = j
				case "inclusion setting":
					inc = j
				}
			}
			continue
		}
		if len(row) > inc && len(row) > sub {
			out[strings.ToLower(strings.TrimSpace(row[sub]))] = strings.TrimSpace(row[inc])
		}
	}
	return out
}

// AuditFlags converts an inclusion setting into auditpol /set switches.
func AuditFlags(setting string) (success, failure string) {
	s := strings.ToLower(setting)
	success, failure = "disable", "disable"
	if strings.Contains(s, "success") {
		success = "enable"
	}
	if strings.Contains(s, "failure") {
		failure = "enable"
	}
	return
}

// StripDomain turns "PC\name" or "BUILTIN\Administrators" into the bare name.
func StripDomain(s string) string {
	if i := strings.LastIndexAny(s, `\/`); i >= 0 {
		return s[i+1:]
	}
	return s
}

// IcaclsGrantsEveryone reports whether icacls output gives Everyone (or
// Authenticated Users / Users, when broad is set) write-level access.
func IcaclsGrantsEveryone(out string) bool {
	for _, l := range strings.Split(out, "\n") {
		i := strings.Index(l, "Everyone:")
		if i < 0 {
			continue
		}
		rights := l[i+len("Everyone:"):]
		if strings.Contains(rights, "(DENY)") {
			continue
		}
		for _, r := range []string{"(F)", "(M)", "(W)", "(D)", "(WD)", "(GA)", "(GW)"} {
			if strings.Contains(rights, r) {
				return true
			}
		}
	}
	return false
}

// Enabled optional features as a JSON list of names. WMI answers in seconds; Get-WindowsOptionalFeature goes
// through DISM, which can take minutes (past the PowerShell timeout) while removed features wait for a reboot,
// so it is only the fallback.
const (
	featuresCIM  = `@(Get-CimInstance Win32_OptionalFeature -Filter 'InstallState = 1' -ErrorAction Stop | ForEach-Object { $_.Name }) | ConvertTo-Json -Compress`
	featuresDISM = `@(Get-WindowsOptionalFeature -Online | Where-Object { $_.State -eq 'Enabled' } | ForEach-Object { $_.FeatureName }) | ConvertTo-Json -Compress`
)

// enabledFeaturesJSON asks WMI, then DISM. When both fail it returns the error, so a feature check reads
// unknown and never "removed".
func enabledFeaturesJSON(run func(string) (string, error)) (string, error) {
	if out, err := run(featuresCIM); err == nil {
		return out, nil
	}
	return run(featuresDISM)
}

// enableFeature turns on an optional feature and its parents. The DISM cmdlet sometimes fails on a busy image
// ("One or several parent features are disabled" even with -All, seen right after other feature changes);
// dism.exe then gets one try, and the cmdlet's error is returned only if that fails too.
func enableFeature(run func(string) (string, error), name string) error {
	_, err := run("Enable-WindowsOptionalFeature -Online -All -NoRestart -FeatureName " + psq(name) + " | Out-Null")
	if err == nil {
		return nil
	}
	if _, derr := run("$o = & dism.exe /online /enable-feature /featurename:" + psq(name) + " /all /norestart /quiet; if ($LASTEXITCODE -notin 0, 3010) { throw \"dism.exe exit $LASTEXITCODE: $o\" }"); derr != nil {
		return err
	}
	return nil
}

// psq quotes s as a PowerShell single-quoted string.
func psq(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// bitsNotifyCmd is one command line for cmd /c. bitsadmin re-reads that raw line;
// a split argument list is "Invalid number of arguments" on /SetNotifyCmdLine.
func bitsNotifyCmd(job, script string) string {
	return "bitsadmin /SetNotifyCmdLine " + cmdQuote(job) + ` C:\Windows\System32\cmd.exe ` + cmdQuote("/c "+script)
}

func cmdQuote(s string) string {
	if strings.ContainsAny(s, " \t\"") {
		return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
	}
	return s
}

// stubUninstallID is the Uninstall key name for an inert stand-in program.
// PkgRemove deletes keys with this prefix instead of running an uninstaller.
func stubUninstallID(name string) string {
	safe := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		case r >= 'A' && r <= 'Z':
			return r + ('a' - 'A')
		default:
			return '-'
		}
	}, name)
	safe = strings.Trim(safe, "-")
	if safe == "" {
		safe = "program"
	}
	if len(safe) > 40 {
		safe = safe[:40]
	}
	return "bf-stub-" + safe
}
