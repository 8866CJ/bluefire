package ui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	_ "bluefire/internal/checks"
	"bluefire/internal/scenario"
	"bluefire/scenarios"
)

// Importing a shipped scenario into the builder and exporting it again must
// give a scenario that resolves to exactly the same plan.
func TestRoundTripKeepsMeaning(t *testing.T) {
	es, _ := scenarios.FS.ReadDir(".")
	for _, e := range es {
		if !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		src, _ := scenarios.FS.ReadFile(e.Name())
		doc, err := Parse(string(src))
		if err != nil {
			t.Fatal(err)
		}
		j, _ := json.Marshal(doc) // what the browser sends back
		var back map[string]any
		json.Unmarshal(j, &back)
		out, err := Render(back)
		if err != nil {
			t.Fatal(err)
		}
		a, da := scenario.Load("a", src, nil)
		b, db := scenario.Load("b", []byte(out), nil)
		if a == nil || b == nil {
			t.Fatalf("%s: %v / %v\n%s", e.Name(), da, db, out)
		}
		pa, _ := json.Marshal(a.Plan())
		pb, _ := json.Marshal(b.Plan())
		if string(pa) != string(pb) {
			t.Fatalf("%s: plan changed after a round trip through the builder", e.Name())
		}
	}
}

func TestAPI(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	srv := httptest.NewServer(Handler())
	defer srv.Close()
	post := func(path string, body any) map[string]any {
		j, _ := json.Marshal(body)
		resp, err := http.Post(srv.URL+path, "application/json", bytes.NewReader(j))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return out
	}
	// An incomplete document (what a user has mid-edit) yields diagnostics, not a crash.
	r := post("/api/validate", map[string]any{"doc": map[string]any{"bluefire": 1, "id": "x", "checks": []any{map[string]any{"id": "a", "type": "nope"}}}})
	if r["ok"] != false || len(r["diags"].([]any)) < 3 {
		t.Fatalf("validate: %v", r)
	}
	src, _ := scenarios.FS.ReadFile("ubuntu2204-easy.yaml")
	r = post("/api/validate", map[string]any{"yaml": string(src), "seed": 5})
	if r["ok"] != true || !strings.Contains(r["readme"].(string), "Pinecrest") || r["seed"].(float64) != 5 {
		t.Fatalf("validate ok: %v", r["diags"])
	}
	// Drafts survive a restart of the page (and of the browser).
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/draft", strings.NewReader(`{"doc":{"id":"kept"}}`))
	if resp, err := http.DefaultClient.Do(req); err != nil || resp.StatusCode != 200 {
		t.Fatal("draft put", err)
	}
	resp, _ := http.Get(srv.URL + "/api/draft")
	var d map[string]map[string]string
	json.NewDecoder(resp.Body).Decode(&d)
	if d["doc"]["id"] != "kept" {
		t.Fatalf("draft: %v", d)
	}
	resp, _ = http.Get(srv.URL + "/api/types")
	var types []map[string]any
	json.NewDecoder(resp.Body).Decode(&types)
	if len(types) < 80 {
		t.Fatalf("types: %d", len(types))
	}
	for _, ty := range types {
		if _, ok := ty["params"].([]any); !ok {
			t.Fatalf("type %v: params must be a JSON array, even when empty", ty["name"])
		}
	}
}
