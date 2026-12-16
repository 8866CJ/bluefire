// Package ui serves the local, offline scenario builder. The page has no YAML
// parser or validator of its own: it calls back into this process, so the
// builder, the CLI and the published schema can never disagree.
package ui

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"bluefire/internal/check"
	"bluefire/internal/docs"
	"bluefire/internal/scenario"
	"bluefire/scenarios"
)

//go:embed static
var static embed.FS

// keyOrder gives exported YAML a stable, readable key order.
var keyOrder = []string{"bluefire", "id", "name", "target", "os", "versions", "difficulty", "seed", "story", "company", "text",
	"you", "users", "admins", "standard", "password", "services", "critical", "software", "required", "authorized_tools",
	"firewall", "routes_traffic", "business_dirs", "bind_addr", "packages", "deb_cache", "msi_cache", "pkg_cache", "auto_penalties", "penalty_points",
	"engine", "interval", "time_limit", "notifications", "sounds", "report_port", "stop_penalty", "scoreboard", "url", "round_key",
	"vars", "groups", "title", "mode", "checks", "pools", "pick", "from", "type", "points", "group", "requires", "after", "early_penalty", "params", "hint"}

func rank(k string) int {
	for i, x := range keyOrder {
		if x == k {
			return i
		}
	}
	return len(keyOrder)
}

// toNode converts decoded JSON into a YAML node tree with ordered keys.
func toNode(v any, depth int, parent string) *yaml.Node {
	switch t := v.(type) {
	case map[string]any:
		n := &yaml.Node{Kind: yaml.MappingNode}
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		ordered := parent != "params" && parent != "vars"
		sort.Slice(keys, func(i, j int) bool {
			if ri, rj := rank(keys[i]), rank(keys[j]); ordered && ri != rj {
				return ri < rj
			}
			return keys[i] < keys[j]
		})
		for _, k := range keys {
			if t[k] == nil {
				continue
			}
			n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: k}, toNode(t[k], depth+1, k))
		}
		// small leaf maps read better on one line
		if depth >= 2 && len(n.Content) <= 8 && parent != "story" {
			flat := true
			for _, c := range n.Content {
				flat = flat && c.Kind == yaml.ScalarNode && !strings.Contains(c.Value, "\n") && len(c.Value) < 60
			}
			if flat {
				n.Style = yaml.FlowStyle
			}
		}
		return n
	case []any:
		n := &yaml.Node{Kind: yaml.SequenceNode}
		scalars := true
		for _, x := range t {
			c := toNode(x, depth+1, parent)
			scalars = scalars && c.Kind == yaml.ScalarNode
			n.Content = append(n.Content, c)
		}
		if scalars && len(t) <= 12 {
			n.Style = yaml.FlowStyle
		}
		return n
	case float64:
		n := &yaml.Node{}
		if t == float64(int64(t)) {
			n.Encode(int64(t))
		} else {
			n.Encode(t)
		}
		return n
	case string:
		n := &yaml.Node{}
		n.Encode(t)
		if strings.Contains(t, "\n") {
			n.Style = yaml.LiteralStyle
		}
		return n
	default:
		n := &yaml.Node{}
		n.Encode(t)
		return n
	}
}

// Render turns a JSON document from the builder into scenario YAML.
func Render(doc map[string]any) (string, error) {
	var b strings.Builder
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(toNode(doc, 0, "")); err != nil {
		return "", err
	}
	enc.Close()
	return b.String(), nil
}

// Parse turns scenario YAML into the JSON document the builder edits.
func Parse(src string) (map[string]any, error) {
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
		return nil, err
	}
	if doc == nil {
		doc = map[string]any{}
	}
	return doc, nil
}

type typeInfo struct {
	Name     string        `json:"name"`
	Category string        `json:"category"`
	Summary  string        `json:"summary"`
	OS       []string      `json:"os"`
	Penalty  bool          `json:"penalty"`
	Params   []check.Param `json:"params"`
}

type request struct {
	YAML string         `json:"yaml"`
	Doc  map[string]any `json:"doc"`
	Seed *int64         `json:"seed"`
}

func draftPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "bluefire", "builder-draft.json")
}

// Handler returns the builder's HTTP handler.
func Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(static, "static")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	reply := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	read := func(w http.ResponseWriter, r *http.Request) (request, bool) {
		var q request
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return q, false
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&q); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return q, false
		}
		if q.Doc != nil {
			y, err := Render(q.Doc)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return q, false
			}
			q.YAML = y
		}
		return q, true
	}
	mux.HandleFunc("/api/types", func(w http.ResponseWriter, r *http.Request) {
		var out []typeInfo
		for _, t := range check.Types() {
			ps := t.Params
			if ps == nil {
				ps = []check.Param{} // JSON [] rather than null
			}
			out = append(out, typeInfo{t.Name, t.Category, t.Summary, t.OS, t.Penalty, ps})
		}
		reply(w, out)
	})
	mux.HandleFunc("/api/examples", func(w http.ResponseWriter, r *http.Request) {
		if name := r.URL.Query().Get("name"); name != "" {
			b, err := scenarios.FS.ReadFile(filepath.Base(name))
			if err != nil {
				http.NotFound(w, r)
				return
			}
			doc, _ := Parse(string(b))
			reply(w, map[string]any{"yaml": string(b), "doc": doc})
			return
		}
		es, _ := scenarios.FS.ReadDir(".")
		var names []string
		for _, e := range es {
			if strings.HasSuffix(e.Name(), ".yaml") {
				names = append(names, e.Name())
			}
		}
		reply(w, names)
	})
	mux.HandleFunc("/api/parse", func(w http.ResponseWriter, r *http.Request) {
		q, ok := read(w, r)
		if !ok {
			return
		}
		doc, err := Parse(q.YAML)
		if err != nil {
			reply(w, map[string]any{"error": strings.TrimPrefix(err.Error(), "yaml: ")})
			return
		}
		reply(w, map[string]any{"doc": doc})
	})
	// One call does everything the page needs after an edit: YAML, diagnostics,
	// plan summary and (when valid) the README and answer key.
	mux.HandleFunc("/api/validate", func(w http.ResponseWriter, r *http.Request) {
		q, ok := read(w, r)
		if !ok {
			return
		}
		res, diags := scenario.Load("scenario.yaml", []byte(q.YAML), q.Seed)
		if diags == nil {
			diags = []scenario.Diag{}
		}
		out := map[string]any{"yaml": q.YAML, "diags": diags, "ok": res != nil}
		if res != nil {
			out["seed"], out["checks"], out["max"] = res.Seed, len(res.Checks), res.MaxPoints()
			out["plan"], out["vars"] = res.Plan(), res.Vars
			out["readme"], out["key"] = docs.ReadmeHTML(res), docs.AnswerKeyHTML(res)
		}
		reply(w, out)
	})
	mux.HandleFunc("/api/draft", func(w http.ResponseWriter, r *http.Request) {
		p := draftPath()
		switch r.Method {
		case http.MethodGet:
			b, err := os.ReadFile(p)
			if err != nil {
				reply(w, map[string]any{})
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write(b)
		case http.MethodPut, http.MethodPost:
			b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
			if err != nil || !json.Valid(b) {
				http.Error(w, "draft must be JSON", http.StatusBadRequest)
				return
			}
			os.MkdirAll(filepath.Dir(p), 0o700)
			tmp := p + ".tmp"
			if os.WriteFile(tmp, b, 0o600) == nil {
				os.Rename(tmp, p)
			}
			reply(w, map[string]any{"saved": time.Now().Format(time.RFC3339)})
		default:
			http.Error(w, "GET or PUT", http.StatusMethodNotAllowed)
		}
	})
	return mux
}

// Serve runs the builder on the loopback interface only.
func Serve(port int) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	fmt.Printf("Bluefire builder: http://%s/  (local only; Ctrl+C to stop)\n", ln.Addr())
	return (&http.Server{Handler: Handler(), ReadHeaderTimeout: 5 * time.Second}).Serve(ln)
}
