# Write a new check in 15 minutes

A check is a Go type with four methods, registered together with a fixture
that proves it works. This walk-through adds a check that scores removing a
world-readable private SSH host key.

## 1. Pick a file

Checks live in `internal/checks/`, one file per category. Add yours to the
file that fits (here `files2.go`) or create a new one. FreeBSD-only checks live
in the `bsd_*.go` files, Windows ones in `windows*.go` and `forensics_win.go`.

## 2. Write the module (the four functions)

```go
type hostKeyPerm struct{}

const hostKey = "/etc/ssh/ssh_host_ed25519_key"

// Describe: text for the plan, the answer key and the validator.
func (m *hostKeyPerm) Describe() Desc {
	return Desc{
		Title:   "SSH host private key is no longer world-readable",
		Fix:     "`sudo chmod 600 " + hostKey + "`",
		Changes: []string{"chmod 644 " + hostKey},   // shown by `bluefire plan`
		Dedupe:  "perm:" + hostKey,                  // identity of the fact being scored
	}
}

// Inject: plant the bad state. Save what Revert needs in c.Stash.
func (m *hostKeyPerm) Inject(c *Ctx) error {
	fi, err := c.Host.Stat(hostKey)
	if err != nil {
		return ev2("%s does not exist", hostKey)
	}
	c.Stash["mode"] = strconv.FormatUint(uint64(fi.Mode), 8)
	return c.Host.Chmod(hostKey, 0o644)
}

// Check: Pass = good state. Always return evidence.
func (m *hostKeyPerm) Check(c *Ctx) (check.State, string) {
	fi, err := c.Host.Stat(hostKey)
	if err != nil {
		return check.Fail, hostKey + " is missing"
	}
	if fi.Mode&0o077 != 0 {
		return check.Fail, ev("%s has mode %o", hostKey, fi.Mode)
	}
	return check.Pass, ev("%s has mode %o", hostKey, fi.Mode)
}

// Revert: undo Inject. Must be safe to call twice.
func (m *hostKeyPerm) Revert(c *Ctx) error {
	if s, ok := c.Stash["mode"]; ok && host.Exists(c.Host, hostKey) {
		mode, _ := strconv.ParseUint(s, 8, 32)
		return c.Host.Chmod(hostKey, uint32(mode))
	}
	return nil
}
```

Rules that keep checks honest:

* Talk to the machine only through `c.Host` (files, users, services,
  packages, policy stores, registry). That is what lets the same check run on
  a real machine and on the in-memory fake.
* Keep no state in struct fields between calls. The engine rebuilds your
  module from its parameters and `c.Stash` on every pass.
* `Pass` always means "the machine is in the good state". A penalty check is
  the same shape; it just registers with `Penalty: true` and negative points.
* Planted "malware" must be inert. Say why in `Desc.Inert`; it is printed in
  the answer key.
* If the build's final cleanup (it clears the event logs) would destroy your
  evidence, also implement `check.AfterCleanup` (`AfterCleanup(c *Ctx) error`): the
  build calls it once more after the cleanup with the same `c.Stash`.

## 3. Register it, with a fixture

```go
func init() {
	check.Register(&check.Type{
		Name: "ssh.host_key_perms", Category: "Files and permissions", OS: linux,
		Summary: "The SSH host private key is world-readable; scored when it is private again.",
		// Params: []check.Param{…} generates the schema and the builder UI form.
		New: func(p P, f *Facts) check.Module { return &hostKeyPerm{} },
		Fixtures: []check.Fixture{{
			Name: "chmod",
			Setup: func(h host.Host) error {                 // optional precondition
				if !host.Exists(h, hostKey) {
					return h.WriteFile(hostKey, []byte("key"), 0o600)
				}
				return nil
			},
			Fix: func(h host.Host) error { return h.Chmod(hostKey, 0o600) },  // what a competitor does
		}},
	})
}
```

`OS` is one of the lists in `util.go`: `linux`, `windows`, `freebsd`, `unix` (Linux and
FreeBSD) or `allOS`. A fixture with `OS: ""` runs on every OS the type lists; give
OS-specific fixtures `OS: "linux"` and so on. `alsoBSD(fixtures...)` copies each Linux
fixture as a FreeBSD one when it holds unchanged. The test fails if a type claims an OS
for which it has no fixture. Optional fixture fields: `Restore` (undoes `Break`,
so the harness also checks "penalty cleared"), `FakeOnly` (the fixture needs
something a real host cannot offer; `selftest` skips it) and `KeepsFix` (the fix is a
lasting change that `Revert` should not undo).

`Register` panics if the type has no fixture (and, for a penalty type, no
`Break`; for a scored type, no `Fix`), so an untested check cannot be shipped.

## 4. Run the harness

```
go test ./internal/checks -run TestLifecycleAllTypes/ssh.host_key_perms
```

The harness runs `Inject → Check (must fail) → Fix → Check (must pass) →
Revert → Revert again` on the fake machine and compares the machine before
and after, so a Revert that leaves anything behind fails the test. There is one
fake per target OS: `host.NewFakeLinux`, `host.NewFakeWindows` and
`host.NewFakeFreeBSD` (`internal/host/fake*.go`); a check that supports all three
runs on all three. A subtest is named `type/fixture/os`.

Then run it on a real system. For Linux, in a disposable container:

```
make linux && mkdir -p bin && cp dist/linux/* bin/
ONLY=ssh.host_key DOCKER="sudo docker" test/docker/run.sh ubuntu:22.04
```

For a Windows or FreeBSD check, copy `dist/windows/bluefire.exe` or
`dist/freebsd/bluefire` into a throwaway VM, create the marker file
(`C:\bluefire-practice-vm` or `/etc/bluefire-practice-vm`) and run
`bluefire selftest --only <type-prefix>`. CI does this for Windows only.

## 5. Regenerate the schema and catalog

```
make docs      # schema/scenario.schema.json and docs/CHECKS.md
make test
```

Now `type: ssh.host_key_perms` validates in scenario files and appears in the
builder UI.

## Useful helpers

| Helper | Use |
|---|---|
| `confModule{…}` | one key in a key/value or INI config file; scored or `keep: true` penalty |
| `plantConf` / `revertConf` | set a key and restore it precisely, even if the file changed since |
| `plantFile` / `unplantFile` | create a new file and remove it plus any directories it needed |
| `lineDoor{…}` | a one-line backdoor in a text file |
| `matches(expect, actual)` | the expectation mini-language: `no`, `a\|b`, `<=4`, `!=x`, `~regex` |
| `ensureUser` / `dropCreatedUser` | make an account exist and remove it only if you created it |
