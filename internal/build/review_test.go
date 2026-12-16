package build

import (
	"strings"
	"testing"

	"bluefire/internal/docs"
)

// The build seals the answer key into the bundle, and the engine opens it only after the round
// has ended on the review page.
func TestBuildSealsAnswerKeyForReview(t *testing.T) {
	res, _, e, _ := builtImage(t, "ubuntu2204-easy.yaml", 1)
	if !e.HasAnswerKey() {
		t.Fatal("bundle has no sealed answer key")
	}
	if strings.Contains(string(e.Bundle.Review), "Answer key") {
		t.Fatal("answer key is stored in the bundle in plain text")
	}
	e.Tick()
	if _, err := e.AnswerKeyHTML(); err == nil {
		t.Fatal("answer key opened while the round runs")
	}
	if r := e.EndRound(); !r.Ended {
		t.Fatal("round did not end")
	}
	key, err := e.AnswerKeyHTML()
	if err != nil || key != docs.AnswerKeyHTML(res) {
		t.Fatalf("answer key after the end: err=%v, matches=%v", err, key == docs.AnswerKeyHTML(res))
	}
}
