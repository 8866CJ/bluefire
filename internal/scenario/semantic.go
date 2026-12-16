package scenario

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"bluefire/internal/check"
	"bluefire/internal/schema"
)

type entry struct {
	def  *CheckDef
	path string
	pool string
}

type semantic struct {
	file  string
	sc    *Scenario
	r     *Resolved
	root  *yaml.Node
	diags []Diag
}

func (v *semantic) err(line, col int, path, format string, a ...any) {
	v.diags = append(v.diags, Diag{File: v.file, Line: max(line, 1), Col: max(col, 1), Path: path, Msg: fmt.Sprintf(format, a...)})
}

func (v *semantic) warn(line, col int, path, format string, a ...any) {
	v.diags = append(v.diags, Diag{File: v.file, Line: max(line, 1), Col: max(col, 1), Path: path, Msg: fmt.Sprintf(format, a...), Warning: true})
}

func (v *semantic) at(path ...string) (int, int) {
	n := v.root
	for _, p := range path {
		if n == nil {
			break
		}
		if n.Kind == yaml.SequenceNode {
			i, _ := strconv.Atoi(p)
			if i < len(n.Content) {
				n = n.Content[i]
			} else {
				n = nil
			}
		} else {
			n = child(n, p)
		}
	}
	if n == nil {
		return 1, 1
	}
	return n.Line, n.Column
}

// facts validates the scenario-level statements against each other.
func (v *semantic) facts() {
	sc := v.sc
	if f := sc.Engine.TeamFormat; f != "" {
		l, c := v.at("engine", "team_format")
		if _, err := regexp.Compile(f); err != nil {
			v.err(l, c, "/engine/team_format", "not a valid regular expression: %v", err)
		} else if sc.Engine.TeamID != "required" {
			v.warn(l, c, "/engine/team_format", "team_format is only used when team_id is required")
		}
	}
	if sc.Engine.TeamID != "" && !slices.Contains([]string{"off", "optional", "required"}, sc.Engine.TeamID) {
		l, c := v.at("engine", "team_id")
		v.err(l, c, "/engine/team_id", "must be off, optional or required")
	}
	if sc.Engine.TeamID == "required" && !sc.Engine.StartButton {
		l, c := v.at("engine", "team_id")
		v.err(l, c, "/engine/team_id", "required asks for the team on the Start round page, so it needs start_button: true")
	}
	seen := map[string]string{strings.ToLower(sc.You.Name): "you"}
	for i, a := range sc.Users.Admins {
		l, c := v.at("users", "admins", strconv.Itoa(i))
		p := "/users/admins/" + strconv.Itoa(i)
		if where, dup := seen[strings.ToLower(a.Name)]; dup {
			if where == "you" {
				v.err(l, c, p, "%s is the (you) account; it is already an administrator and must not be listed again", a.Name)
			} else {
				v.err(l, c, p, "account %s is listed twice (also under %s)", a.Name, where)
			}
		}
		seen[strings.ToLower(a.Name)] = "users.admins"
		if a.Password == "" {
			v.warn(l, c, p, "administrator %s has no password; the README will not be able to list one", a.Name)
		}
	}
	for i, u := range sc.Users.Standard {
		l, c := v.at("users", "standard", strconv.Itoa(i))
		if where, dup := seen[strings.ToLower(u)]; dup {
			v.err(l, c, "/users/standard/"+strconv.Itoa(i), "account %s is listed twice (also under %s)", u, where)
		}
		seen[strings.ToLower(u)] = "users.standard"
	}
	fam := v.r.Facts.OS
	if l, c := v.at("firewall"); sc.Firewall != "" {
		if fam == "windows" && sc.Firewall != "windows" && sc.Firewall != "none" {
			v.err(l, c, "/firewall", "firewall %q is not available on a Windows target", sc.Firewall)
		}
		if fam == "freebsd" && sc.Firewall != "pf" && sc.Firewall != "ipfw" && sc.Firewall != "none" {
			v.err(l, c, "/firewall", "firewall %q is not available on a FreeBSD target (pf, ipfw or none)", sc.Firewall)
		}
		if fam == "freebsd" && sc.Firewall == "ipfw" {
			v.warn(l, c, "/firewall", "the README will name ipfw as the firewall; Bluefire only has scored checks for pf, so no firewall checks can be used in this scenario")
		}
		if fam == "linux" && (sc.Firewall == "windows" || sc.Firewall == "pf" || sc.Firewall == "ipfw") {
			v.err(l, c, "/firewall", "firewall %q is not available on a Linux target", sc.Firewall)
		}
		if fam == "linux" && sc.Firewall != "ufw" && sc.Firewall != "none" && sc.Firewall != "pf" && sc.Firewall != "ipfw" {
			v.warn(l, c, "/firewall", "the README will name %s as the firewall; Bluefire only has scored checks for UFW, so no firewall checks can be used in this scenario", sc.Firewall)
		}
	}
	if l, c := v.at("domain"); sc.Domain != "" {
		if sc.Target.OS != "windows-server" {
			v.err(l, c, "/domain", "only a Windows Server target can be a domain controller")
		}
		crit := map[string]bool{}
		for _, s := range sc.Services.Critical {
			crit[strings.ToLower(s)] = true
		}
		if !crit["ad"] || !crit["dns"] {
			v.err(l, c, "/domain", "a domain controller needs ad and dns in services.critical")
		}
	}
	cacheFor := map[string]string{"linux": "deb_cache", "windows": "msi_cache", "freebsd": "pkg_cache"}
	for key, val := range map[string]string{"deb_cache": sc.Packages.DebCache, "msi_cache": sc.Packages.MSICache, "pkg_cache": sc.Packages.PkgCache} {
		if val != "" && cacheFor[fam] != key {
			l, c := v.at("packages", key)
			v.err(l, c, "/packages/"+key, "%s does not apply to a %s target (use %s)", key, osWord[fam], cacheFor[fam])
		}
	}
	gseen := map[string]bool{}
	for i, g := range sc.Groups {
		if gseen[g.ID] {
			l, c := v.at("groups", strconv.Itoa(i))
			v.err(l, c, "/groups/"+strconv.Itoa(i), "duplicate group id %q", g.ID)
		}
		gseen[g.ID] = true
	}
}

var osWord = map[string]string{"linux": "Linux", "windows": "Windows", "freebsd": "FreeBSD"}

func (v *semantic) collect() []entry {
	var all []entry
	for i := range v.sc.Checks {
		all = append(all, entry{&v.sc.Checks[i], "/checks/" + strconv.Itoa(i), ""})
	}
	pseen := map[string]bool{}
	for pi := range v.sc.Pools {
		p := &v.sc.Pools[pi]
		l, c := v.at("pools", strconv.Itoa(pi))
		if pseen[p.ID] {
			v.err(l, c, "/pools/"+strconv.Itoa(pi), "duplicate pool id %q", p.ID)
		}
		pseen[p.ID] = true
		if p.Pick > len(p.From) {
			v.err(l, c, "/pools/"+strconv.Itoa(pi)+"/pick", "pick is %d but the pool only has %d check(s)", p.Pick, len(p.From))
		}
		for i := range p.From {
			all = append(all, entry{&p.From[i], fmt.Sprintf("/pools/%d/from/%d", pi, i), p.ID})
		}
	}
	return all
}

// Module builds the module for a check definition.
func Module(c *CheckDef, f *check.Facts) (check.Module, *check.Type) {
	t := check.Lookup(c.Type)
	if t == nil {
		return nil, nil
	}
	return t.New(t.WithDefaults(c.Params), f), t
}

func (v *semantic) checks(all []entry) {
	byID := map[string]entry{}
	groups := map[string]*Group{}
	for i := range v.sc.Groups {
		groups[v.sc.Groups[i].ID] = &v.sc.Groups[i]
	}
	groupUsed := map[string]int{}
	type dd struct {
		e       entry
		penalty bool
	}
	dedupe := map[string]dd{}
	scored := 0

	for _, e := range all {
		c := e.def
		if prev, dup := byID[c.ID]; dup {
			v.err(c.Line, c.Col, e.path+"/id", "duplicate check id %q (first used at line %d)", c.ID, prev.def.Line)
			continue
		}
		byID[c.ID] = e
		t := check.Lookup(c.Type)
		if t == nil {
			continue // the schema already reported it
		}
		if !t.Supports(v.r.Facts.OS) {
			v.err(c.Line, c.Col, e.path+"/type", "check type %s does not support %s targets (supports: %s)", c.Type, v.sc.Target.OS, strings.Join(t.OS, ", "))
			continue
		}
		// Parameters against the type's own schema.
		pn := child(c.node, "params")
		if pn == nil {
			pn = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: c.Line, Column: c.Col}
		}
		perrs := schema.Validate(pn, t.Schema(), nil)
		for _, pe := range perrs {
			v.err(pe.Line, pe.Col, e.path+"/params"+pe.Path, "%s", pe.Msg)
		}
		// Points and polarity.
		switch {
		case c.Group != "":
			g := groups[c.Group]
			if g == nil {
				v.err(c.Line, c.Col, e.path+"/group", "group %q is not defined under groups", c.Group)
			}
			groupUsed[c.Group]++
			if c.Points != 0 {
				v.err(c.Line, c.Col, e.path+"/points", "a check in a group takes its value from the group; remove points")
			}
			if t.Penalty {
				v.err(c.Line, c.Col, e.path+"/group", "penalty check type %s cannot be in a partial-credit group", c.Type)
			}
			if e.pool != "" {
				v.err(c.Line, c.Col, e.path+"/group", "a pool member cannot be in a group (the group's size would depend on the seed)")
			}
		case t.Penalty && c.Points >= 0:
			v.err(c.Line, c.Col, e.path+"/points", "%s is a penalty check; points must be negative (for example -5)", c.Type)
		case !t.Penalty && c.Points <= 0:
			v.err(c.Line, c.Col, e.path+"/points", "%s is a scored check; points must be positive (or put the check in a group)", c.Type)
		}
		if !t.Penalty {
			scored++
		}
		if t.Penalty && len(c.Requires) > 0 {
			v.err(c.Line, c.Col, e.path+"/requires", "a penalty check cannot have requires (penalties always apply)")
		}
		if c.EarlyPenalty > 0 && len(c.After) == 0 {
			v.err(c.Line, c.Col, e.path+"/early_penalty", "early_penalty needs an `after` list to be early relative to")
		}
		if len(perrs) > 0 {
			continue
		}
		params := t.WithDefaults(c.Params)
		if t.Validate != nil {
			for _, m := range t.Validate(params, &v.r.Facts) {
				v.err(c.Line, c.Col, e.path, "%s", m)
			}
		}
		d := t.New(params, &v.r.Facts).Describe()
		for ki, key := range d.Keys() {
			prev, dup := dedupe[key]
			if !dup {
				dedupe[key] = dd{e, t.Penalty}
				continue
			}
			if prev.e.def == c {
				continue
			}
			sameGroup := c.Group != "" && c.Group == prev.e.def.Group
			switch {
			case prev.penalty != t.Penalty && ki == 0:
				v.err(c.Line, c.Col, e.path, "contradicts check %q (line %d): one scores %s as a fix and the other penalizes it", prev.e.def.ID, prev.e.def.Line, key)
			case prev.penalty == t.Penalty && !sameGroup:
				what := "one fix would score twice"
				if t.Penalty {
					what = "one mistake would be penalized twice"
				}
				v.err(c.Line, c.Col, e.path, "overlaps check %q (line %d): both are about %s, so %s", prev.e.def.ID, prev.e.def.Line, key, what)
			}
			break
		}
	}

	// References.
	for _, e := range all {
		c := e.def
		for kind, ids := range map[string][]string{"requires": c.Requires, "after": c.After} {
			for _, id := range ids {
				switch {
				case id == c.ID:
					v.err(c.Line, c.Col, e.path+"/"+kind, "check %q refers to itself", id)
				case byID[id].def == nil:
					v.err(c.Line, c.Col, e.path+"/"+kind, "unknown check id %q", id)
				default:
					if rt := check.Lookup(byID[id].def.Type); rt != nil && rt.Penalty {
						v.err(c.Line, c.Col, e.path+"/"+kind, "%q is a penalty check; only scored checks can be listed under %s", id, kind)
					}
				}
			}
		}
	}
	// requires must be acyclic.
	state := map[string]int{}
	var visit func(id string, trail []string) bool
	visit = func(id string, trail []string) bool {
		switch state[id] {
		case 1:
			e := byID[id]
			v.err(e.def.Line, e.def.Col, e.path+"/requires", "requires forms a cycle: %s", strings.Join(append(trail, id), " → "))
			return true
		case 2:
			return false
		}
		state[id] = 1
		if e, ok := byID[id]; ok {
			for _, n := range e.def.Requires {
				if _, ok := byID[n]; ok && visit(n, append(trail, id)) {
					state[id] = 2
					return true
				}
			}
		}
		state[id] = 2
		return false
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		visit(id, nil)
	}
	for i, g := range v.sc.Groups {
		if groupUsed[g.ID] == 0 {
			l, c := v.at("groups", strconv.Itoa(i))
			v.warn(l, c, "/groups/"+strconv.Itoa(i), "group %q has no member checks", g.ID)
		}
	}
	if scored == 0 {
		v.warn(1, 1, "/checks", "the scenario has no scored checks; competitors can earn no points")
	}
}

var idClean = regexp.MustCompile(`[^a-z0-9_-]+`)

func (r *Resolved) addAutoPenalties() {
	sc := r.Scenario
	if sc.AutoPenalties != nil && !*sc.AutoPenalties {
		return
	}
	pts := sc.PenaltyPoints
	if pts == 0 {
		pts = 5
	}
	have := map[string]bool{}
	ids := map[string]bool{}
	for i := range r.Checks {
		ids[r.Checks[i].ID] = true
		if m, _ := Module(&r.Checks[i], &r.Facts); m != nil {
			for _, key := range m.Describe().Keys() {
				have[key] = true
			}
		}
	}
	add := func(typ, param, value string) {
		t := check.Lookup(typ)
		if t == nil || !t.Supports(r.Facts.OS) {
			return
		}
		c := CheckDef{ID: "auto-" + strings.ReplaceAll(typ, ".", "-") + "-" + idClean.ReplaceAllString(strings.ToLower(value), "-"),
			Type: typ, Points: -pts, Params: map[string]any{param: value}, Auto: true}
		m, _ := Module(&c, &r.Facts)
		keys := m.Describe().Keys()
		for _, key := range keys {
			if have[key] {
				return
			}
		}
		if ids[c.ID] {
			return
		}
		for _, key := range keys {
			have[key] = true
		}
		ids[c.ID] = true
		r.Checks = append(r.Checks, c)
	}
	add("user.you", "user", sc.You.Name)
	for _, a := range sc.Users.Admins {
		add("admin.authorized", "user", a.Name)
	}
	for _, u := range sc.Users.Standard {
		add("user.authorized", "user", u)
	}
	for _, s := range sc.Services.Critical {
		add("service.required", "service", s)
	}
	for _, p := range append(append([]string{}, sc.Software.Required...), sc.Software.AuthorizedTools...) {
		if r.Facts.OS == "windows" {
			add("program.required", "name", p)
		} else {
			add("package.required", "package", p)
		}
	}
}

// PlanLine is one entry of the dry-run plan.
type PlanLine struct {
	ID      string   `json:"id"`
	Type    string   `json:"type"`
	Points  int      `json:"points"`
	Group   string   `json:"group,omitempty"`
	Auto    bool     `json:"auto,omitempty"`
	Changes []string `json:"changes"`
}

// Plan lists every change a build would make, in order.
func (r *Resolved) Plan() []PlanLine {
	var out []PlanLine
	for i := range r.Checks {
		c := &r.Checks[i]
		m, _ := Module(c, &r.Facts)
		out = append(out, PlanLine{c.ID, c.Type, c.Points, c.Group, c.Auto, m.Describe().Changes})
	}
	return out
}

// MaxPoints is the best achievable score.
func (r *Resolved) MaxPoints() int {
	total := 0
	for _, c := range r.Checks {
		if c.Points > 0 && c.Group == "" {
			total += c.Points
		}
	}
	for _, g := range r.Groups {
		total += g.Points
	}
	return total
}
