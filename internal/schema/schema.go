// Package schema validates a YAML node tree against the subset of JSON Schema
// that Bluefire publishes. Working on yaml.Node (not decoded values) keeps the
// line and column of every problem, and every problem is collected.
package schema

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Error is one validation problem.
type Error struct {
	Line, Col int
	Path      string // JSON pointer
	Msg       string
}

func (e Error) Error() string {
	p := e.Path
	if p == "" {
		p = "/"
	}
	return fmt.Sprintf("%d:%d: %s: %s", e.Line, e.Col, p, e.Msg)
}

// S is a schema object as decoded from JSON.
type S = map[string]any

type validator struct {
	root S
	errs []Error
}

// Validate checks node against schema; root is used to resolve "$ref": "#/$defs/x".
func Validate(node *yaml.Node, schema, root S) []Error {
	v := &validator{root: root}
	if node != nil && node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		node = node.Content[0]
	}
	v.walk(node, schema, "")
	sort.SliceStable(v.errs, func(i, j int) bool {
		if v.errs[i].Line != v.errs[j].Line {
			return v.errs[i].Line < v.errs[j].Line
		}
		return v.errs[i].Col < v.errs[j].Col
	})
	return v.errs
}

func (v *validator) add(n *yaml.Node, path, format string, a ...any) {
	v.errs = append(v.errs, Error{n.Line, n.Column, path, fmt.Sprintf(format, a...)})
}

// TypeOf names the JSON type of a YAML node.
func TypeOf(n *yaml.Node) string {
	switch n.Kind {
	case yaml.MappingNode:
		return "object"
	case yaml.SequenceNode:
		return "array"
	case yaml.AliasNode:
		return TypeOf(n.Alias)
	case yaml.ScalarNode:
		switch n.ShortTag() {
		case "!!int":
			return "integer"
		case "!!float":
			return "number"
		case "!!bool":
			return "boolean"
		case "!!null":
			return "null"
		}
		return "string"
	}
	return "unknown"
}

func typeOK(have, want string) bool {
	return have == want || (want == "number" && have == "integer")
}

func (v *validator) resolve(s S) S {
	for i := 0; i < 16; i++ {
		ref, ok := s["$ref"].(string)
		if !ok {
			return s
		}
		name := strings.TrimPrefix(ref, "#/$defs/")
		defs, _ := v.root["$defs"].(S)
		t, ok := defs[name].(S)
		if !ok {
			return S{}
		}
		s = t
	}
	return s
}

func (v *validator) walk(n *yaml.Node, s S, path string) {
	if n == nil {
		return
	}
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	s = v.resolve(s)
	have := TypeOf(n)

	if alts, ok := s["oneOf"].([]any); ok {
		var best []Error
		matched := 0
		for _, a := range alts {
			sub := &validator{root: v.root}
			sub.walk(n, a.(S), path)
			if len(sub.errs) == 0 {
				matched++
			} else if best == nil || len(sub.errs) < len(best) {
				best = sub.errs
			}
		}
		if matched == 0 {
			v.add(n, path, "does not match any allowed form")
			v.errs = append(v.errs, best...)
		}
	}

	switch t := s["type"].(type) {
	case string:
		if !typeOK(have, t) {
			v.add(n, path, "expected %s, got %s", t, have)
			return
		}
	case []any:
		ok := false
		var names []string
		for _, x := range t {
			names = append(names, x.(string))
			ok = ok || typeOK(have, x.(string))
		}
		if !ok {
			v.add(n, path, "expected %s, got %s", strings.Join(names, " or "), have)
			return
		}
	}

	if enum, ok := s["enum"].([]any); ok && n.Kind == yaml.ScalarNode {
		found := false
		var names []string
		for _, e := range enum {
			es := fmt.Sprint(e)
			names = append(names, es)
			found = found || es == n.Value
		}
		if !found {
			msg := fmt.Sprintf("%q is not one of: %s", n.Value, strings.Join(names, ", "))
			if c := closest(n.Value, names); c != "" {
				if len(names) > 8 {
					msg = fmt.Sprintf("%q is not a known value", n.Value)
				}
				msg += fmt.Sprintf(" (did you mean %q?)", c)
			} else if len(names) > 12 {
				msg = fmt.Sprintf("%q is not a known value; run `bluefire types` for the list", n.Value)
			}
			v.add(n, path, "%s", msg)
		}
	}
	if c, ok := s["const"]; ok && n.Kind == yaml.ScalarNode && fmt.Sprint(c) != n.Value {
		v.add(n, path, "must be %v", c)
	}

	switch have {
	case "string":
		if p, ok := s["pattern"].(string); ok {
			if re, err := regexp.Compile(p); err == nil && !re.MatchString(n.Value) {
				v.add(n, path, "%q does not match pattern %s", n.Value, p)
			}
		}
		if m, ok := num(s["minLength"]); ok && float64(len(n.Value)) < m {
			v.add(n, path, "must be at least %v characters", m)
		}
		if m, ok := num(s["maxLength"]); ok && float64(len(n.Value)) > m {
			v.add(n, path, "must be at most %v characters", m)
		}
	case "integer", "number":
		f, err := strconv.ParseFloat(strings.ReplaceAll(n.Value, "_", ""), 64)
		if err != nil {
			if i, err2 := strconv.ParseInt(n.Value, 0, 64); err2 == nil {
				f = float64(i)
			}
		}
		if m, ok := num(s["minimum"]); ok && f < m {
			v.add(n, path, "must be >= %v", m)
		}
		if m, ok := num(s["maximum"]); ok && f > m {
			v.add(n, path, "must be <= %v", m)
		}
	case "array":
		if m, ok := num(s["minItems"]); ok && float64(len(n.Content)) < m {
			v.add(n, path, "must have at least %v item(s)", m)
		}
		if m, ok := num(s["maxItems"]); ok && float64(len(n.Content)) > m {
			v.add(n, path, "must have at most %v item(s)", m)
		}
		if u, _ := s["uniqueItems"].(bool); u {
			seen := map[string]bool{}
			for _, c := range n.Content {
				if c.Kind == yaml.ScalarNode {
					if seen[c.Value] {
						v.add(c, path, "duplicate item %q", c.Value)
					}
					seen[c.Value] = true
				}
			}
		}
		if items, ok := s["items"].(S); ok {
			for i, c := range n.Content {
				v.walk(c, items, path+"/"+strconv.Itoa(i))
			}
		}
	case "object":
		props, _ := s["properties"].(S)
		seen := map[string]bool{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, val := n.Content[i], n.Content[i+1]
			if seen[k.Value] {
				v.add(k, path+"/"+esc(k.Value), "duplicate key")
				continue
			}
			seen[k.Value] = true
			if ps, ok := props[k.Value].(S); ok {
				v.walk(val, ps, path+"/"+esc(k.Value))
				continue
			}
			switch ap := s["additionalProperties"].(type) {
			case bool:
				if !ap {
					msg := "unknown key"
					if c := closest(k.Value, keys(props)); c != "" {
						msg += fmt.Sprintf(" (did you mean %q?)", c)
					}
					v.add(k, path+"/"+esc(k.Value), "%s", msg)
				}
			case S:
				v.walk(val, ap, path+"/"+esc(k.Value))
			}
		}
		if req, ok := s["required"].([]any); ok {
			for _, r := range req {
				if !seen[r.(string)] {
					v.add(n, path, "missing required key %q", r)
				}
			}
		}
	}
}

func esc(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}

func num(x any) (float64, bool) {
	switch t := x.(type) {
	case float64:
		return t, true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	}
	return 0, false
}

func keys(m S) []string {
	var k []string
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

// closest returns the candidate within edit distance 2 of s, if any.
func closest(s string, cands []string) string {
	best, bd := "", 3
	for _, c := range cands {
		if d := lev(strings.ToLower(s), strings.ToLower(c)); d < bd {
			best, bd = c, d
		}
	}
	return best
}

func lev(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
