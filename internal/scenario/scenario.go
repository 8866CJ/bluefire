// Package scenario loads, validates and resolves scenario files.
package scenario

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"bluefire/internal/check"
	"bluefire/internal/rng"
	"bluefire/internal/schema"
)

type Target struct {
	OS       string   `yaml:"os" json:"os"`
	Versions []string `yaml:"versions" json:"versions,omitempty"`
}

type Story struct {
	Company string `yaml:"company" json:"company,omitempty"`
	Text    string `yaml:"text" json:"text,omitempty"`
}

type Scoreboard struct {
	URL      string `yaml:"url" json:"url"`
	RoundKey string `yaml:"round_key" json:"round_key"`
}

type Engine struct {
	Interval      int         `yaml:"interval" json:"interval"`
	Notifications *bool       `yaml:"notifications" json:"notifications,omitempty"`
	Sounds        bool        `yaml:"sounds" json:"sounds"`
	ReportPort    int         `yaml:"report_port" json:"report_port"`
	TimeLimit     int         `yaml:"time_limit" json:"time_limit"`
	StopPenalty   int         `yaml:"stop_penalty" json:"stop_penalty"`
	StartButton   bool        `yaml:"start_button" json:"start_button,omitempty"`
	Scoreboard    *Scoreboard `yaml:"scoreboard" json:"scoreboard,omitempty"`
	TeamID        string      `yaml:"team_id" json:"team_id,omitempty"`         // off | optional | required ("" = off, or optional with a scoreboard)
	TeamFormat    string      `yaml:"team_format" json:"team_format,omitempty"` // regex for required team IDs
}

// DefaultTeamFormat is the team ID pattern used in required mode when team_format is not set.
const DefaultTeamFormat = `^[0-9]{2}-[0-9]{4}$`

// TeamMode returns "off", "optional" or "required". Unset means off, except that a scoreboard
// needs a team to report under, so it implies optional.
func (e *Engine) TeamMode() string {
	switch {
	case e.TeamID != "":
		return e.TeamID
	case e.Scoreboard != nil && e.Scoreboard.URL != "":
		return "optional"
	}
	return "off"
}

// TeamPattern is the regex a required team ID must match.
func (e *Engine) TeamPattern() string {
	if e.TeamFormat != "" {
		return e.TeamFormat
	}
	return DefaultTeamFormat
}

type CheckDef struct {
	ID           string         `yaml:"id" json:"id"`
	Type         string         `yaml:"type" json:"type"`
	Points       int            `yaml:"points" json:"points"`
	Params       map[string]any `yaml:"params" json:"params,omitempty"`
	Requires     []string       `yaml:"requires" json:"requires,omitempty"`
	After        []string       `yaml:"after" json:"after,omitempty"`
	EarlyPenalty int            `yaml:"early_penalty" json:"early_penalty,omitempty"`
	Group        string         `yaml:"group" json:"group,omitempty"`
	Hint         string         `yaml:"hint" json:"hint,omitempty"`
	Auto         bool           `yaml:"-" json:"auto,omitempty"` // generated from the scenario facts
	Line         int            `yaml:"-" json:"-"`
	Col          int            `yaml:"-" json:"-"`
	node         *yaml.Node
}

func (c *CheckDef) UnmarshalYAML(n *yaml.Node) error {
	type raw CheckDef
	if err := n.Decode((*raw)(c)); err != nil {
		return err
	}
	c.Line, c.Col, c.node = n.Line, n.Column, n
	return nil
}

type Pool struct {
	ID   string     `yaml:"id"`
	Pick int        `yaml:"pick"`
	From []CheckDef `yaml:"from"`
}

type Group struct {
	ID     string `yaml:"id" json:"id"`
	Title  string `yaml:"title" json:"title,omitempty"`
	Points int    `yaml:"points" json:"points"`
	Mode   string `yaml:"mode" json:"mode"`
}

type Scenario struct {
	Version    int    `yaml:"bluefire"`
	ID         string `yaml:"id"`
	Name       string `yaml:"name"`
	Target     Target `yaml:"target"`
	Difficulty string `yaml:"difficulty"`
	Seed       *int64 `yaml:"seed"`
	Story      Story  `yaml:"story"`
	You        struct {
		Name     string `yaml:"name"`
		Password string `yaml:"password"`
	} `yaml:"you"`
	Users struct {
		Admins   []check.Account `yaml:"admins"`
		Standard []string        `yaml:"standard"`
	} `yaml:"users"`
	Services struct {
		Critical []string `yaml:"critical"`
	} `yaml:"services"`
	Software struct {
		Required        []string `yaml:"required"`
		AuthorizedTools []string `yaml:"authorized_tools"`
	} `yaml:"software"`
	Firewall      string   `yaml:"firewall"`
	RoutesTraffic bool     `yaml:"routes_traffic"`
	BusinessDirs  []string `yaml:"business_dirs"`
	BindAddr      string   `yaml:"bind_addr"`
	Domain        string   `yaml:"domain"`
	Packages      struct {
		DebCache string `yaml:"deb_cache"`
		MSICache string `yaml:"msi_cache"`
		PkgCache string `yaml:"pkg_cache"`
	} `yaml:"packages"`
	Engine        Engine     `yaml:"engine"`
	AutoPenalties *bool      `yaml:"auto_penalties"`
	PenaltyPoints int        `yaml:"penalty_points"`
	Checks        []CheckDef `yaml:"checks"`
	Pools         []Pool     `yaml:"pools"`
	Groups        []Group    `yaml:"groups"`
}

// Diag is one problem found in a scenario file.
type Diag struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Path    string `json:"path"`
	Msg     string `json:"msg"`
	Warning bool   `json:"warning,omitempty"`
}

func (d Diag) String() string {
	kind := "error"
	if d.Warning {
		kind = "warning"
	}
	p := d.Path
	if p == "" {
		p = "/"
	}
	return fmt.Sprintf("%s:%d:%d: %s: %s: %s", d.File, d.Line, d.Col, kind, p, d.Msg)
}

// HasErrors reports whether any diagnostic is an error.
func HasErrors(ds []Diag) bool {
	for _, d := range ds {
		if !d.Warning {
			return true
		}
	}
	return false
}

// Resolved is a scenario with its seed applied: a flat list of concrete checks.
type Resolved struct {
	Scenario *Scenario
	Seed     int64
	Facts    check.Facts
	Checks   []CheckDef
	Groups   []Group
	Vars     map[string]string
	Source   *rng.Source
}

// OSFamily maps a target OS to "linux", "windows" or "freebsd" (the GOOS of
// the machine that builds it).
func OSFamily(target string) string {
	if strings.HasPrefix(target, "windows") {
		return "windows"
	}
	if target == "freebsd" {
		return "freebsd"
	}
	return "linux"
}

var yamlLine = regexp.MustCompile(`line (\d+)`)

// Load parses, validates and resolves a scenario. seed overrides the file's
// seed when not nil. Diagnostics list every problem; if any is an error the
// returned *Resolved is nil.
func Load(file string, data []byte, seed *int64) (res *Resolved, diags []Diag) {
	defer func() {
		// A scenario file must never crash the tool, whatever it contains.
		if r := recover(); r != nil {
			res = nil
			diags = append(diags, Diag{File: file, Line: 1, Col: 1, Msg: fmt.Sprintf("internal error while loading (please report): %v", r)})
		}
	}()
	add := func(n *yaml.Node, path, format string, a ...any) {
		d := Diag{File: file, Line: 1, Col: 1, Path: path, Msg: fmt.Sprintf(format, a...)}
		if n != nil {
			d.Line, d.Col = n.Line, n.Column
		}
		diags = append(diags, d)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		d := Diag{File: file, Line: 1, Col: 1, Msg: strings.TrimPrefix(err.Error(), "yaml: ")}
		if m := yamlLine.FindStringSubmatch(err.Error()); m != nil {
			d.Line, _ = strconv.Atoi(m[1])
		}
		return nil, []Diag{d}
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return nil, []Diag{{File: file, Line: 1, Col: 1, Msg: "file is empty"}}
	}
	root := doc.Content[0]
	if hasAlias(root, 0) {
		return nil, []Diag{{File: file, Line: root.Line, Col: root.Column, Msg: "YAML anchors and aliases are not supported in scenario files"}}
	}

	// Seed and variables come first: ${var} references are substituted in the
	// node tree, so the schema sees real values and errors keep their lines.
	useSeed := int64(1)
	if n := child(root, "seed"); n != nil {
		if v, err := strconv.ParseInt(n.Value, 0, 64); err == nil {
			useSeed = v
		}
	}
	if seed != nil {
		useSeed = *seed
	}
	src := rng.New(useSeed)
	vars := resolveVars(root, src, add)
	substitute(root, vars, "", add)

	sch := Schema()
	for _, e := range schema.Validate(root, sch, sch) {
		diags = append(diags, Diag{File: file, Line: e.Line, Col: e.Col, Path: e.Path, Msg: e.Msg})
	}
	schemaFailed := len(diags) > 0
	var sc Scenario
	if err := root.Decode(&sc); err != nil {
		if !schemaFailed {
			diags = append(diags, Diag{File: file, Line: 1, Col: 1, Msg: err.Error()})
		}
		return nil, sortDiags(diags)
	}

	r := &Resolved{Scenario: &sc, Seed: useSeed, Vars: vars, Source: src, Groups: sc.Groups}
	r.Facts = check.Facts{OS: OSFamily(sc.Target.OS), Distro: sc.Target.OS, You: sc.You.Name, Admins: sc.Users.Admins,
		Users: sc.Users.Standard, CriticalServices: sc.Services.Critical, Required: sc.Software.Required,
		AuthorizedTools: sc.Software.AuthorizedTools, Firewall: sc.Firewall, RoutesTraffic: sc.RoutesTraffic,
		BusinessDirs: sc.BusinessDirs, BindAddr: sc.BindAddr, Domain: strings.ToLower(sc.Domain)}
	if r.Facts.BindAddr == "" {
		r.Facts.BindAddr = "127.0.0.1"
	}
	if r.Facts.Firewall == "" {
		r.Facts.Firewall = map[string]string{"linux": "ufw", "windows": "windows", "freebsd": "pf"}[r.Facts.OS]
	}
	for i := range r.Groups {
		if r.Groups[i].Mode == "" {
			r.Groups[i].Mode = "proportional"
		}
	}

	v := &semantic{file: file, sc: &sc, r: r, root: root}
	v.facts()
	all := v.collect()
	v.checks(all)
	diags = sortDiags(append(diags, v.diags...))
	if schemaFailed || HasErrors(diags) {
		return nil, diags
	}

	// Pools: the seed picks `pick` members; file order is kept.
	r.Checks = append(r.Checks, sc.Checks...)
	for _, p := range sc.Pools {
		perm := src.Stream("pool/" + p.ID).Perm(len(p.From))
		n := min(p.Pick, len(p.From))
		idx := append([]int(nil), perm[:n]...)
		sort.Ints(idx)
		for _, i := range idx {
			r.Checks = append(r.Checks, p.From[i])
		}
	}
	r.addAutoPenalties()
	// Forensics questions are numbered in file order unless numbered explicitly.
	used, next := map[int]bool{}, 1
	for _, c := range r.Checks {
		if n, ok := c.Params["number"].(int); ok && strings.HasPrefix(c.Type, "forensics.") {
			if used[n] {
				diags = append(diags, Diag{File: file, Line: max(c.Line, 1), Col: max(c.Col, 1), Path: "/checks", Msg: fmt.Sprintf("two forensics questions use number %d; they would overwrite each other's file", n)})
			}
			used[n] = true
		}
	}
	if HasErrors(diags) {
		return nil, sortDiags(diags)
	}
	for i := range r.Checks {
		c := &r.Checks[i]
		if !strings.HasPrefix(c.Type, "forensics.") {
			continue
		}
		if _, ok := c.Params["number"]; !ok {
			for used[next] {
				next++
			}
			if c.Params == nil {
				c.Params = map[string]any{}
			}
			c.Params["number"], used[next] = next, true
		}
	}
	// References to pool members that were not picked are dropped.
	have := map[string]bool{}
	for _, c := range r.Checks {
		have[c.ID] = true
	}
	for i := range r.Checks {
		r.Checks[i].Requires = keep(r.Checks[i].Requires, have)
		r.Checks[i].After = keep(r.Checks[i].After, have)
		if r.Checks[i].Params == nil {
			r.Checks[i].Params = map[string]any{}
		}
	}
	return r, diags
}

func sortDiags(ds []Diag) []Diag {
	sort.SliceStable(ds, func(i, j int) bool {
		if ds[i].Line != ds[j].Line {
			return ds[i].Line < ds[j].Line
		}
		return ds[i].Col < ds[j].Col
	})
	return ds
}

func keep(ids []string, have map[string]bool) []string {
	var out []string
	for _, id := range ids {
		if have[id] {
			out = append(out, id)
		}
	}
	return out
}

func hasAlias(n *yaml.Node, depth int) bool {
	if n == nil || depth > 200 {
		return depth > 200
	}
	if n.Kind == yaml.AliasNode || n.Anchor != "" {
		return true
	}
	for _, c := range n.Content {
		if hasAlias(c, depth+1) {
			return true
		}
	}
	return false
}

func child(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

func scalars(n *yaml.Node) []string {
	var out []string
	if n != nil && n.Kind == yaml.SequenceNode {
		for _, c := range n.Content {
			if c.Kind == yaml.ScalarNode {
				out = append(out, c.Value)
			}
		}
	}
	return out
}

var namePool = []string{"mallory", "drago", "vex", "silas", "rook", "nyx", "corvin", "hale", "brisk", "wren",
	"tarn", "odessa", "pike", "lux", "merrin", "zed", "quillon", "ember", "sable", "garrick", "ione", "flint"}

var wordPool = []string{"stormsend", "password", "sunshine", "dragon", "letmein", "football", "monkey", "shadow",
	"winter", "harbor", "cobalt", "summer", "welcome", "bluebird", "qwerty", "starlight"}

type addFn func(n *yaml.Node, path, format string, a ...any)

func resolveVars(root *yaml.Node, src *rng.Source, add addFn) map[string]string {
	vars := map[string]string{}
	if you := child(child(root, "you"), "name"); you != nil {
		vars["you"] = you.Value
	}
	vn := child(root, "vars")
	if vn == nil || vn.Kind != yaml.MappingNode {
		return vars
	}
	taken := map[string]bool{vars["you"]: true}
	for _, s := range scalars(child(child(root, "users"), "standard")) {
		taken[s] = true
	}
	if a := child(child(root, "users"), "admins"); a != nil && a.Kind == yaml.SequenceNode {
		for _, c := range a.Content {
			if n := child(c, "name"); n != nil {
				taken[n.Value] = true
			}
		}
	}
	for i := 0; i+1 < len(vn.Content); i += 2 {
		name, def := vn.Content[i].Value, vn.Content[i+1]
		path := "/vars/" + name
		if name == "you" {
			add(vn.Content[i], path, "\"you\" is a built-in variable and cannot be redefined")
			continue
		}
		if def.Kind != yaml.MappingNode || len(def.Content) != 2 {
			add(def, path, "a variable needs exactly one of: pick_from, int_range, username, word, hex")
			continue
		}
		r := src.Stream("vars/" + name)
		kind, arg := def.Content[0].Value, def.Content[1]
		switch kind {
		case "pick_from":
			if opts := scalars(arg); len(opts) > 0 {
				vars[name] = rng.Pick(r, opts)
			}
		case "int_range":
			if b := scalars(arg); len(b) == 2 {
				lo, e1 := strconv.Atoi(b[0])
				hi, e2 := strconv.Atoi(b[1])
				if e1 != nil || e2 != nil || hi < lo {
					add(arg, path+"/int_range", "must be [low, high] with low <= high")
					continue
				}
				vars[name] = strconv.Itoa(r.Range(lo, hi))
			}
		case "username":
			for tries := 0; tries < 200; tries++ {
				if c := rng.Pick(r, namePool); !taken[c] {
					vars[name], taken[c] = c, true
					break
				}
			}
		case "word":
			vars[name] = rng.Pick(r, wordPool)
		case "hex":
			if n, err := strconv.Atoi(arg.Value); err == nil && n >= 1 && n <= 32 {
				vars[name] = r.Hex(n)
			}
		}
	}
	return vars
}

var varRef = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

func substitute(n *yaml.Node, vars map[string]string, path string, add addFn) {
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i].Value
			if path == "" && k == "vars" {
				continue
			}
			substitute(n.Content[i+1], vars, path+"/"+k, add)
		}
	case yaml.SequenceNode:
		for i, c := range n.Content {
			substitute(c, vars, path+"/"+strconv.Itoa(i), add)
		}
	case yaml.ScalarNode:
		if !strings.Contains(n.Value, "${") {
			return
		}
		whole := varRef.FindString(n.Value) == n.Value
		ok := true
		out := varRef.ReplaceAllStringFunc(n.Value, func(m string) string {
			name := m[2 : len(m)-1]
			v, found := vars[name]
			if !found {
				add(n, path, "unknown variable ${%s}; define it under vars", name)
				ok = false
				return m
			}
			return v
		})
		if !ok {
			return
		}
		n.Value = out
		if whole {
			// Let "${port}" become an integer when its value is one.
			n.Tag = ""
			// only canonical integers: "0777" or "0123" must stay text
			if v, err := strconv.Atoi(out); err == nil && strconv.Itoa(v) == out {
				n.Tag = "!!int"
			} else {
				n.Tag = "!!str"
			}
		}
	}
}
