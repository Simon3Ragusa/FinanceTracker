package app

import "testing"

func TestPiuNuova(t *testing.T) {
	for _, c := range []struct {
		a, b string
		ok   bool
	}{
		{"1.0.0", "v1.0.1", true}, {"1.9.0", "v1.10.0", true}, {"1.2.0", "v1.2", false},
		{"2.0.0", "v1.9.9", false}, {"dev", "v1.0.0", false}, {"1.0.0", "v1.0.0-beta", false},
	} {
		if piuNuova(c.a, c.b) != c.ok {
			t.Errorf("piuNuova(%q, %q) != %v", c.a, c.b, c.ok)
		}
	}
}
