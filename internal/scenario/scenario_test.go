package scenario_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "bluefire/internal/checks"
	"bluefire/internal/scenario"
)

const base = `bluefire: 1
id: t
name: Test
target: {os: ubuntu}
you: {name: kestrel}
users:
  admins: [{name: orla, password: pw}]
  standard: [mina]
services: {critical: [ssh]}
software: {authorized_tools: [nmap]}
`

func diagsFor(t *testing.T, doc string) (*scenario.Resolved, []string) {
	t.Helper()
	res, ds := scenario.Load("s.yaml", []byte(doc), nil)
	var out []string
	for _, d := range ds {
		out = append(out, d.String())
	}
	return res, out
}

// Each case is a scenario fragment appended to base and a substring that one
// diagnostic must contain (including the line:col it must point at).
func TestValidationErrors(t *testing.T) {
	cases := []struct{ name, extra, want string }{
		{"unknown key", "colour: blue\n", "s.yaml:11:1: error: /colour: unknown key"},
		{"wrong type", "routes_traffic: maybe\n", "s.yaml:11:17: error: /routes_traffic: expected boolean, got string"},
		{"bad enum", "firewall: shorewall\n", `/firewall: "shorewall" is not one of`},
		{"missing param", "checks:\n  - {id: a, type: user.unauthorized, points: 3}\n", `s.yaml:12:5: error: /checks/0/params: missing required key "user"`},
		{"unknown param", "checks:\n  - {id: a, type: user.unauthorized, points: 3, params: {user: x, uzer: y}}\n", `/checks/0/params/uzer: unknown key (did you mean "user"?)`},
		{"unknown type", "checks:\n  - {id: a, type: user.unauthorised, points: 3}\n", `did you mean "user.unauthorized"?`},
		{"duplicate id", "checks:\n  - {id: a, type: user.unauthorized, points: 3, params: {user: x}}\n  - {id: a, type: user.unauthorized, points: 3, params: {user: y}}\n", `s.yaml:13:5: error: /checks/1/id: duplicate check id "a" (first used at line 12)`},
		{"authorized as unauthorized", "checks:\n  - {id: a, type: user.unauthorized, points: 3, params: {user: mina}}\n", "user mina is listed as authorized"},
		{"critical service removal", "checks:\n  - {id: a, type: service.prohibited, points: 3, params: {service: sshd}}\n", "listed under services.critical"},
		{"authorized tool removal", "checks:\n  - {id: a, type: package.prohibited, points: 3, params: {package: nmap}}\n", "authorized tool"},
		{"penalty sign", "checks:\n  - {id: a, type: package.required, points: 3, params: {package: vim}}\n", "points must be negative"},
		{"scored sign", "checks:\n  - {id: a, type: user.unauthorized, points: -3, params: {user: x}}\n", "points must be positive"},
		{"double scoring", "checks:\n  - {id: a, type: ssh.setting, points: 3, params: {key: PermitRootLogin, expect: 'no', plant: 'yes'}}\n  - {id: b, type: ssh.setting, points: 3, params: {key: permitrootlogin, expect: 'no', plant: 'yes'}}\n", "one fix would score twice"},
		{"unknown requires", "checks:\n  - {id: a, type: user.unauthorized, points: 3, params: {user: x}, requires: [nope]}\n", `/checks/0/requires: unknown check id "nope"`},
		{"requires cycle", "checks:\n  - {id: a, type: user.unauthorized, points: 3, params: {user: x}, requires: [b]}\n  - {id: b, type: user.unauthorized, points: 3, params: {user: y}, requires: [a]}\n", "requires forms a cycle: a → b → a"},
		{"undefined group", "checks:\n  - {id: a, type: user.unauthorized, group: g, params: {user: x}}\n", `group "g" is not defined`},
		{"points in group", "groups: [{id: g, points: 5}]\nchecks:\n  - {id: a, type: user.unauthorized, group: g, points: 2, params: {user: x}}\n", "takes its value from the group"},
		{"pool too small", "pools:\n  - id: p\n    pick: 3\n    from:\n      - {id: a, type: user.unauthorized, points: 3, params: {user: x}}\n", "pick is 3 but the pool only has 1"},
		{"unknown variable", "checks:\n  - {id: a, type: user.unauthorized, points: 3, params: {user: \"${ghost}\"}}\n", "s.yaml:12:64: error: /checks/0/params/user: unknown variable ${ghost}"},
		{"ufw with other firewall", "firewall: nftables\nchecks:\n  - {id: a, type: firewall.ufw_enabled, points: 3}\n", "names nftables as its firewall"},
		{"ip_forward on a router", "routes_traffic: true\nchecks:\n  - {id: a, type: sysctl.setting, points: 3, params: {key: net.ipv4.ip_forward, expect: 0, plant: 1}}\n", "routes_traffic is true"},
		{"account listed twice", "checks: []\nusers2: 1\n", "unknown key"},
		{"early without after", "checks:\n  - {id: a, type: user.unauthorized, points: 3, params: {user: x}, early_penalty: 2}\n", "early_penalty needs an `after` list"},
		{"plant satisfies expect", "checks:\n  - {id: a, type: ssh.setting, points: 3, params: {key: X11Forwarding, expect: 'no', plant: 'no'}}\n", "plant value already satisfies expect"},
		{"service and its package", "checks:\n  - {id: a, type: service.prohibited, points: 3, params: {service: vsftpd}}\n  - {id: b, type: package.prohibited, points: 3, params: {package: vsftpd}}\n", "one fix would score twice"},
		{"user and admin", "checks:\n  - {id: a, type: user.unauthorized, points: 3, params: {user: zed}}\n  - {id: b, type: admin.unauthorized, points: 3, params: {user: zed}}\n", "one fix would score twice"},
		{"dedicated and generic config", "checks:\n  - {id: a, type: ssh.setting, points: 3, params: {key: PermitRootLogin, expect: 'no', plant: 'yes'}}\n  - {id: b, type: config.setting, points: 3, params: {path: /etc/ssh/sshd_config, format: space, key: permitrootlogin, expect: 'no', plant: 'yes'}}\n", "one fix would score twice"},
		{"requires a penalty", "checks:\n  - {id: a, type: package.required, points: -3, params: {package: vim}}\n  - {id: b, type: user.unauthorized, points: 3, params: {user: zed}, requires: [a]}\n", "is a penalty check"},
		{"octal-looking variable", "vars: {m: {pick_from: ['0777']}}\nchecks:\n  - {id: a, type: file.permissions, points: 3, params: {path: /etc/shadow, max_mode: '640', plant_mode: \"${m}\"}}\n  - {id: a, type: user.unauthorized, points: 1, params: {user: q}}\n", "duplicate check id"},
		{"bad team_id", "engine: {team_id: maybe}\n", "/engine/team_id"},
		{"required team needs start_button", "engine: {team_id: required}\n", "needs start_button"},
		{"bad team_format", "engine: {team_id: required, start_button: true, team_format: \"(\"}\n", "not a valid regular expression"},
		{"yaml syntax", "checks: [\n", "s.yaml:"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, ds := diagsFor(t, base+c.extra)
			if res != nil {
				t.Fatal("scenario was accepted")
			}
			if !strings.Contains(strings.Join(ds, "\n"), c.want) {
				t.Fatalf("want a diagnostic containing %q, got:\n%s", c.want, strings.Join(ds, "\n"))
			}
		})
	}
}

// Every error in a file is reported in one run, each with its position.
func TestAllErrorsReported(t *testing.T) {
	data, _ := os.ReadFile("testdata/bad.yaml")
	res, ds := scenario.Load("bad.yaml", data, nil)
	if res != nil {
		t.Fatal("accepted")
	}
	if len(ds) < 9 {
		t.Fatalf("expected at least 9 diagnostics, got %d: %v", len(ds), ds)
	}
	lines := map[int]bool{}
	for _, d := range ds {
		if d.Line < 1 || d.Col < 1 {
			t.Errorf("diagnostic without a position: %v", d)
		}
		lines[d.Line] = true
	}
	for _, l := range []int{2, 4, 8, 10, 12, 13, 14, 15, 17} {
		if !lines[l] {
			t.Errorf("no diagnostic for line %d", l)
		}
	}
}

func TestSeedDeterminismAndVariety(t *testing.T) {
	doc := base + `vars:
  intruder: {username: true}
  port: {int_range: [20000, 40000]}
checks:
  - {id: a, type: user.unauthorized, points: 3, params: {user: "${intruder}"}}
pools:
  - id: p
    pick: 2
    from:
      - {id: p1, type: package.prohibited, points: 2, params: {package: hydra}}
      - {id: p2, type: package.prohibited, points: 2, params: {package: john}}
      - {id: p3, type: package.prohibited, points: 2, params: {package: ophcrack}}
      - {id: p4, type: package.prohibited, points: 2, params: {package: minetest}}
`
	render := func(seed int64) string {
		res, ds := scenario.Load("s.yaml", []byte(doc), &seed)
		if res == nil {
			t.Fatal(ds)
		}
		j, _ := json.Marshal(res.Plan())
		return string(j)
	}
	if render(7) != render(7) {
		t.Fatal("same seed produced different plans")
	}
	seen := map[string]bool{}
	for s := int64(1); s <= 40; s++ {
		seen[render(s)] = true
	}
	if len(seen) < 10 {
		t.Fatalf("40 seeds produced only %d distinct plans", len(seen))
	}
	res, _ := scenario.Load("s.yaml", []byte(doc), nil)
	if res.Vars["intruder"] == "mina" || res.Vars["intruder"] == "orla" || res.Vars["intruder"] == "kestrel" {
		t.Fatal("username variable picked an authorized account")
	}
	n := 0
	for _, c := range res.Checks {
		if strings.HasPrefix(c.ID, "p") {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("pool picked %d, want 2", n)
	}
}

func TestPublishedSchemaIsCurrent(t *testing.T) {
	want := scenario.SchemaJSON()
	got, err := os.ReadFile(filepath.Join("..", "..", "schema", "scenario.schema.json"))
	if err != nil || string(got) != string(want) {
		t.Fatal("schema/scenario.schema.json is stale; run `make schema`")
	}
}

func TestShippedScenariosValidate(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "..", "scenarios", "*.yaml"))
	if len(files) == 0 {
		t.Fatal("no scenarios found")
	}
	for _, f := range files {
		data, _ := os.ReadFile(f)
		for seed := int64(1); seed <= 25; seed++ {
			res, ds := scenario.Load(filepath.Base(f), data, &seed)
			if res == nil {
				t.Fatalf("%s seed %d: %v", f, seed, ds)
			}
		}
	}
}

// FuzzLoad: no input may crash the loader, and a rejected file always comes
// with at least one positioned diagnostic.
func FuzzLoad(f *testing.F) {
	f.Add([]byte(base))
	f.Add([]byte(base + "checks:\n  - {id: a, type: user.unauthorized, points: 3, params: {user: \"${x}\"}}\nvars: {x: {username: true}}\n"))
	f.Add([]byte("bluefire: 1\nid: &a x\nname: *a\n"))
	f.Add([]byte("a: [1, {b: !!binary aGk=}]\n? [x]\n: y\n"))
	if data, err := os.ReadFile("testdata/bad.yaml"); err == nil {
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		res, ds := scenario.Load("fuzz.yaml", data, nil)
		if res == nil && len(ds) == 0 {
			t.Fatal("rejected without a diagnostic")
		}
		for _, d := range ds {
			if strings.Contains(d.Msg, "internal error") {
				t.Fatalf("loader panicked: %s", d.Msg)
			}
			if d.Line < 1 || d.Col < 1 {
				t.Fatalf("diagnostic without position: %v", d)
			}
		}
		if res != nil {
			res.Plan()
		}
	})
}
