package scenario

import (
	"encoding/json"

	"bluefire/internal/check"
)

type S = map[string]any

func arr(items S) S { return S{"type": "array", "items": items} }
func strs() S {
	return S{"type": "array", "items": S{"type": "string", "minLength": 1}, "uniqueItems": true}
}
func obj(props S, req ...string) S {
	o := S{"type": "object", "properties": props, "additionalProperties": false}
	if len(req) > 0 {
		r := []any{}
		for _, x := range req {
			r = append(r, x)
		}
		o["required"] = r
	}
	return o
}
func enum(vals ...string) S {
	e := []any{}
	for _, v := range vals {
		e = append(e, v)
	}
	return S{"type": "string", "enum": e}
}

const idPattern = `^[a-z0-9][a-z0-9_-]*$`
const namePattern = `^[A-Za-z_][A-Za-z0-9_.-]*$`

// Schema builds the JSON Schema for scenario files from the check registry.
func Schema() S {
	var typeNames []string
	var conds []any
	for _, t := range check.Types() {
		typeNames = append(typeNames, t.Name)
		conds = append(conds, S{
			"if":   S{"properties": S{"type": S{"const": t.Name}}},
			"then": S{"properties": S{"params": t.Schema()}},
		})
	}
	account := obj(S{
		"name":     S{"type": "string", "pattern": namePattern},
		"password": S{"type": "string", "minLength": 1},
	}, "name")
	checkDef := obj(S{
		"id":            S{"type": "string", "pattern": idPattern, "description": "Unique id of this check."},
		"type":          merge(enum(typeNames...), S{"description": "Check type; see docs/CHECKS.md."}),
		"points":        S{"type": "integer", "minimum": -100, "maximum": 100, "description": "Positive for scored checks, negative for penalty checks. Omit for members of a group."},
		"params":        S{"type": "object", "description": "Parameters of the check type."},
		"requires":      merge(strs(), S{"description": "Ids that must pass before this check can score."}),
		"after":         merge(strs(), S{"description": "Ids (usually forensics questions) that should be done first."}),
		"early_penalty": S{"type": "integer", "minimum": 0, "maximum": 100, "description": "Points lost once if this check passes before every id in `after` has passed."},
		"group":         S{"type": "string", "pattern": idPattern, "description": "Partial-credit group this check belongs to."},
		"hint":          S{"type": "string", "description": "Extra text for the answer key."},
	}, "id", "type")
	checkDef["allOf"] = conds
	varDef := obj(S{
		"pick_from": S{"type": "array", "minItems": 1, "items": S{"type": []any{"string", "integer"}}, "description": "The seed picks one of these."},
		"int_range": S{"type": "array", "minItems": 2, "maxItems": 2, "items": S{"type": "integer"}, "description": "[low, high]; the seed picks an integer in the range."},
		"username":  S{"type": "boolean", "description": "The seed picks a plausible account name that is not an authorized user."},
		"word":      S{"type": "boolean", "description": "The seed picks a dictionary word (for weak passwords)."},
		"hex":       S{"type": "integer", "minimum": 1, "maximum": 32, "description": "The seed generates this many random bytes, hex-encoded."},
	})
	root := obj(S{
		"bluefire":   S{"type": "integer", "const": 1, "description": "Scenario format version."},
		"id":         S{"type": "string", "pattern": idPattern},
		"name":       S{"type": "string", "minLength": 1},
		"target":     obj(S{"os": enum("ubuntu", "mint", "debian", "windows", "windows-server", "freebsd"), "versions": strs()}, "os"),
		"difficulty": enum("easy", "medium", "hard"),
		"seed":       S{"type": "integer", "description": "Default seed; `--seed` overrides it."},
		"story": obj(S{
			"company": S{"type": "string"},
			"text":    S{"type": "string", "description": "Scenario story shown at the top of the README."},
		}),
		"you": obj(S{"name": S{"type": "string", "pattern": namePattern}, "password": S{"type": "string"}}, "name"),
		"users": obj(S{
			"admins":   arr(account),
			"standard": S{"type": "array", "uniqueItems": true, "items": S{"type": "string", "pattern": namePattern}},
		}),
		"services":       obj(S{"critical": strs()}),
		"software":       obj(S{"required": strs(), "authorized_tools": strs()}),
		"firewall":       enum("ufw", "nftables", "firewalld", "iptables", "windows", "pf", "ipfw", "none"),
		"routes_traffic": S{"type": "boolean", "description": "True if the README says this machine forwards packets."},
		"business_dirs":  merge(strs(), S{"description": "Directories whose files (including media) are business data and must be kept."}),
		"domain":         S{"type": "string", "pattern": `^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`, "description": "Windows Server only: promote the machine to the first domain controller of this Active Directory domain (e.g. aldermoor.internal) before the build. services.critical must then list ad and dns."},
		"bind_addr":      S{"type": "string", "pattern": `^[0-9.]+$`, "description": "Address inert listeners bind to (default 127.0.0.1; set to a lab-subnet address if you want them visible to scanners)."},
		"packages": obj(S{
			"deb_cache": S{"type": "string", "description": "Directory of .deb files; when set, nothing is downloaded."},
			"msi_cache": S{"type": "string", "description": "Directory of .msi/.exe installers for Windows targets."},
			"pkg_cache": S{"type": "string", "description": "Directory of .pkg files for FreeBSD targets; when set, pkg installs only from a local repository made of them."},
		}),
		"engine": obj(S{
			"interval":      S{"type": "integer", "minimum": 5, "maximum": 3600, "description": "Seconds between scoring passes."},
			"notifications": S{"type": "boolean"},
			"sounds":        S{"type": "boolean"},
			"report_port":   S{"type": "integer", "minimum": 1024, "maximum": 65535},
			"time_limit":    S{"type": "integer", "minimum": 0, "description": "Round length in minutes (0 = none). When it runs out the score freezes: later fixes and breaks change nothing, and the report says time is up. With start_button it counts from Start round."},
			"stop_penalty":  S{"type": "integer", "minimum": 0, "maximum": 100, "description": "Points lost each time the scoring engine is found to have been stopped (0 = flag only)."},
			"start_button":  S{"type": "boolean", "description": "Hold the round clock until the competitor presses Start round on http://127.0.0.1:<report_port>/start; on Windows a full-screen window opens it at logon (default false)."},
			"team_id":       merge(enum("off", "optional", "required"), S{"description": "Team ID box: off = none, never asked (default; solo practice); optional = a box on the control page; required = Start round is refused until a valid ID is entered. A configured scoreboard implies optional when this is unset."}),
			"team_format":   S{"type": "string", "description": "Regular expression a required team ID must match (default ^[0-9]{2}-[0-9]{4}$). Only used when team_id is required."},
			"scoreboard":    obj(S{"url": S{"type": "string", "pattern": `^https?://`}, "round_key": S{"type": "string", "minLength": 8}}, "url", "round_key"),
		}),
		"auto_penalties": S{"type": "boolean", "description": "Generate penalty checks for authorized users, admins, critical services and required software (default true)."},
		"penalty_points": S{"type": "integer", "minimum": 1, "maximum": 100, "description": "Size of each generated penalty (default 5)."},
		"vars":           S{"type": "object", "additionalProperties": varDef, "description": "Seeded variables; use as ${name} anywhere below."},
		"checks":         arr(S{"$ref": "#/$defs/check"}),
		"pools": arr(obj(S{
			"id":   S{"type": "string", "pattern": idPattern},
			"pick": S{"type": "integer", "minimum": 1},
			"from": S{"type": "array", "minItems": 1, "items": S{"$ref": "#/$defs/check"}},
		}, "id", "pick", "from")),
		"groups": arr(obj(S{
			"id":     S{"type": "string", "pattern": idPattern},
			"title":  S{"type": "string"},
			"points": S{"type": "integer", "minimum": 1, "maximum": 100},
			"mode":   enum("proportional", "all_or_nothing"),
		}, "id", "points")),
	}, "bluefire", "id", "name", "target", "you")
	root["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	root["$id"] = "https://bluefire.invalid/schema/scenario-1.json"
	root["title"] = "Bluefire scenario"
	root["$defs"] = S{"check": checkDef}
	return root
}

func merge(a, b S) S {
	for k, v := range b {
		a[k] = v
	}
	return a
}

// SchemaJSON is the published form of Schema.
func SchemaJSON() []byte {
	b, _ := json.MarshalIndent(Schema(), "", "  ")
	return append(b, '\n')
}
