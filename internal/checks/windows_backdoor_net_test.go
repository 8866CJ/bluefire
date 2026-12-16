package checks

import "testing"

// the asset must be a small PE with no company/version resource
func TestNoopEXE(t *testing.T) {
	if len(noopEXE) > 8192 || string(noopEXE[:2]) != "MZ" {
		t.Fatalf("unexpected asset: %d bytes", len(noopEXE))
	}
	for _, s := range []string{"Microsoft", "CompanyName", "VS_VERSION"} {
		if containsStr(noopEXE, s) {
			t.Fatalf("asset contains %q", s)
		}
	}
}

func containsStr(b []byte, s string) bool {
	return len(s) > 0 && string(b) != "" && indexOf(string(b), s) >= 0
}
func indexOf(h, n string) int {
	for i := 0; i+len(n) <= len(h); i++ {
		if h[i:i+len(n)] == n {
			return i
		}
	}
	return -1
}
