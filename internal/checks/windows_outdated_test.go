package checks

import "testing"

func TestVersionAtLeast(t *testing.T) {
	for _, c := range []struct {
		have, want string
		ok         bool
	}{
		{"19.00", "23.01", false}, {"23.01", "23.01", true}, {"23.1", "23.01", true}, {"24.08", "23.01", true},
		{"124.0.6367.60", "124.0.6367.60", true}, {"124.0.6367.59", "124.0.6367.60", false}, {"124.0.6367", "124.0.6367.0", true},
		{"123.9.9.9", "124", false}, {"7-Zip 19.00 (x64)", "19.00", true}, {"7-Zip 19.00 (x64)", "23.01", false},
		{"2.10", "2.9", true}, {"", "1.0", false}, {"abc", "1.0", false}, {"1.0", "abc", false}, {"5", "4.9", true},
	} {
		if got := versionAtLeast(c.have, c.want); got != c.ok {
			t.Errorf("versionAtLeast(%q,%q)=%v want %v", c.have, c.want, got, c.ok)
		}
	}
}
