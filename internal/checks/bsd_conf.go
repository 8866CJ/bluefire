package checks

import (
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/host"
)

// FreeBSD keeps most settings in sh-style `key="value"` files layered over a
// defaults file: rc.conf, loader.conf, periodic.conf.

// shStyle reads and writes `key="value"` lines (later lines win).
type shStyle struct{}

func (shStyle) get(content, key string) (string, bool) {
	v, ok := styleEquals.get(content, key)
	return strings.Trim(v, `'`), ok
}
func (shStyle) set(content, key, value string) string {
	return styleEquals.set(content, key, `"`+value+`"`)
}
func (shStyle) unset(content, key string) string { return styleEquals.unset(content, key) }
func (shStyle) sepText() string                  { return "=" }

// layered returns a reader for key over files read in order (later files win).
// A file entry ending in /*.conf stands for every .conf file of that directory.
func layered(key string, files ...string) func(h host.Host) (string, bool) {
	return func(h host.Host) (string, bool) {
		val, found := "", false
		for _, f := range files {
			list := []string{f}
			if dir, ok := strings.CutSuffix(f, "/*.conf"); ok {
				list = nil
				names, _ := h.List(dir)
				for _, n := range names {
					if strings.HasSuffix(n, ".conf") {
						list = append(list, dir+"/"+n)
					}
				}
			}
			for _, x := range list {
				if v, ok := (shStyle{}).get(host.ReadString(h, x), key); ok {
					val, found = v, true
				}
			}
		}
		return val, found
	}
}

var (
	rcConfFiles       = []string{"/etc/defaults/rc.conf", "/etc/rc.conf", "/etc/rc.conf.local"}
	loaderConfFiles   = []string{"/boot/defaults/loader.conf", "/boot/loader.conf", "/boot/loader.conf.d/*.conf", "/boot/loader.conf.local"}
	periodicConfFiles = []string{"/etc/defaults/periodic.conf", "/etc/periodic.conf", "/etc/periodic.conf.local"}
)

// rcGet is the effective rc.conf value of key (defaults, rc.conf, rc.conf.local).
func rcGet(h host.Host, key string) (string, bool) { return layered(key, rcConfFiles...)(h) }

// shConf is a scored setting in a layered FreeBSD file; it is planted in write.
func shConf(what, write string, files []string, p P, hint string) *confModule {
	k := p.Str("key")
	return &confModule{what: what, path: write, style: shStyle{}, key: k, expect: p.Str("expect"), plant: p.Str("plant"),
		read: layered(k, files...), fixHint: hint}
}

func plantNotExpect(p P, f *Facts) []string {
	if matches(p.Str("expect"), p.Str("plant")) {
		return []string{"plant value already satisfies expect"}
	}
	return nil
}

func init() {
	check.Register(&check.Type{
		Name: "bsd.rc_conf", Category: "Service hardening", OS: freebsd,
		Summary: "An rc.conf setting is insecure (sendmail_enable, syslogd_flags without -ss, clear_tmp_enable, icmp_drop_redirect, a daemon's _enable or _flags…); scored when the effective value (defaults, rc.conf, rc.conf.local) meets the expectation.",
		Params: []check.Param{
			str("key", "rc.conf variable, e.g. syslogd_flags or sendmail_enable.", true),
			str("expect", "Expected value: `NO`, `NONE|NO`, `~-ss`, …", true),
			str("plant", "Insecure value written to /etc/rc.conf, e.g. `YES`.", true),
		},
		Validate: plantNotExpect,
		New: func(p P, f *Facts) check.Module {
			return shConf("rc.conf", "/etc/rc.conf", rcConfFiles, p,
				" `sudo sysrc "+p.Str("key")+"=<value>` does it; check /etc/rc.conf.local too. The change takes effect when the service restarts (`sudo service <name> restart`) or at the next boot.")
		},
		Fixtures: []check.Fixture{
			{Name: "syslogd", Params: P{"key": "syslogd_flags", "expect": "~-ss", "plant": "-s"},
				Fix: func(h host.Host) error { return setFile(h, shStyle{}, "/etc/rc.conf", "syslogd_flags", "-ss") }},
			{Name: "sendmail", Params: P{"key": "sendmail_enable", "expect": "NONE|NO", "plant": "YES"},
				Fix: func(h host.Host) error { return setFile(h, shStyle{}, "/etc/rc.conf", "sendmail_enable", "NONE") }},
		},
	})
	check.Register(&check.Type{
		Name: "bsd.loader_conf", Category: "Kernel and network", OS: freebsd,
		Summary: "A boot loader tunable is insecure (security.bsd.allow_destructive_dtrace, kern.elf64.aslr.enable, autoboot_delay…); scored when the effective value (defaults, loader.conf, loader.conf.d, loader.conf.local) meets the expectation. Takes effect at the next boot.",
		Params: []check.Param{
			str("key", "loader.conf variable, e.g. security.bsd.allow_destructive_dtrace.", true),
			str("expect", "Expected value, e.g. `0`.", true),
			str("plant", "Insecure value written to /boot/loader.conf, e.g. `1`.", true),
		},
		Validate: plantNotExpect,
		New: func(p P, f *Facts) check.Module {
			return shConf("loader.conf", "/boot/loader.conf", loaderConfFiles, p, " Also look in /boot/loader.conf.d/ and /boot/loader.conf.local.")
		},
		Fixtures: []check.Fixture{{Name: "dtrace", Params: P{"key": "security.bsd.allow_destructive_dtrace", "expect": "0", "plant": "1"},
			Fix: func(h host.Host) error {
				return setFile(h, shStyle{}, "/boot/loader.conf", "security.bsd.allow_destructive_dtrace", "0")
			}}},
	})
	check.Register(&check.Type{
		Name: "bsd.periodic", Category: "Kernel and network", OS: freebsd,
		Summary: "A daily or security periodic(8) job is switched off (security_status_chksetuid_enable, daily_status_security_enable, security_status_loginfail_enable…); scored when the effective value meets the expectation.",
		Params: []check.Param{
			str("key", "periodic.conf variable, e.g. security_status_chksetuid_enable.", true),
			{Name: "expect", Kind: "string", Default: "YES", Help: "Expected value."},
			{Name: "plant", Kind: "string", Default: "NO", Help: "Value written to /etc/periodic.conf."},
		},
		Validate: plantNotExpect,
		New: func(p P, f *Facts) check.Module {
			return shConf("periodic.conf", "/etc/periodic.conf", periodicConfFiles, p, " /etc/periodic.conf overrides /etc/defaults/periodic.conf.")
		},
		Fixtures: []check.Fixture{{Name: "chksetuid", Params: P{"key": "security_status_chksetuid_enable"},
			Fix: func(h host.Host) error {
				return setFile(h, shStyle{}, "/etc/periodic.conf", "security_status_chksetuid_enable", "YES")
			}}},
	})
}
