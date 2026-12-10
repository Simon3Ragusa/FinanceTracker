package app

import "testing"

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		ok   bool
	}{
		{"1.0.0", "v1.0.1", true}, {"1.9.0", "v1.10.0", true}, {"1.2.0", "v1.2", false},
		{"2.0.0", "v1.9.9", false}, {"dev", "v1.0.0", false}, {"1.0.0", "v1.0.0-beta", false},
	} {
		if newer(c.a, c.b) != c.ok {
			t.Errorf("piuNuova(%q, %q) != %v", c.a, c.b, c.ok)
		}
	}
}

// Pre-releases (beta channel): 1.3.0-rc.1 is a valid version, before 1.3.0-rc.2 and before 1.3.0.
func TestNewerPreRelease(t *testing.T) {
	for _, c := range []struct {
		a, b string
		ok   bool
	}{
		{"1.2.1", "v1.3.0-rc.1", true}, {"1.3.0-rc.1", "v1.3.0-rc.2", true}, {"1.3.0-rc.2", "v1.3.0", true},
		{"1.3.0", "v1.3.0-rc.9", false}, {"1.3.0-rc.10", "v1.3.0-rc.9", false}, {"1.3.0-rc.1", "v1.3.0-rc.1", false},
		{"1.3.0-beta", "v1.3.0-rc.1", true}, {"1.3.0-rc", "v1.3.0-rc.1", true}, {"1.3.0-1", "v1.3.0-rc", true},
		{"1.3.0-rc.1", "v1.2.9", false}, {"1.3.0-rc.1+build.5", "v1.3.0", true}, {"1.3.0-rc.1", "v-rc.2", false},
	} {
		if newer(c.a, c.b) != c.ok {
			t.Errorf("newer(%q, %q) != %v", c.a, c.b, c.ok)
		}
	}
	if numbers("1.3.0-rc.1") == nil {
		t.Error("an rc build must be able to update itself")
	}
}

func TestPickRelease(t *testing.T) {
	rels := []release{
		{Tag: "v1.4.0-rc.1", PreRelease: true}, {Tag: "v1.3.0"}, {Tag: "v1.5.0", Draft: true},
		{Tag: "v1.3.0-rc.2", PreRelease: true}, {Tag: "nightly", PreRelease: true}, {Tag: "v1.2.1"},
	}
	if r, ok := pickRelease(rels, false); !ok || r.Tag != "v1.3.0" {
		t.Errorf("stable: %q %v", r.Tag, ok)
	}
	if r, ok := pickRelease(rels, true); !ok || r.Tag != "v1.4.0-rc.1" {
		t.Errorf("beta: %q %v", r.Tag, ok)
	}
	// beta on, but the final version came out after the rc: it wins
	if r, _ := pickRelease(append(rels, release{Tag: "v1.4.0"}), true); r.Tag != "v1.4.0" {
		t.Errorf("rc then final: %q", r.Tag)
	}
	if _, ok := pickRelease([]release{{Tag: "v2.0.0-rc.1", PreRelease: true}}, false); ok {
		t.Error("a pre-release offered without the beta channel")
	}
}
