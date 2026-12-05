package core

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// "Golden" test: on the FAKE data (devdata/) the backend must give exactly the data of
// frontend/src/lib/mock/snapshot.json (first produced by the old Python version, see the git history).

func TestSnapshotGolden(t *testing.T) {
	home, _ := filepath.Abs("../../devdata")
	if _, err := os.Stat(filepath.Join(home, "data", "settings.json")); err != nil {
		t.Skip("devdata missing")
	}
	wantRaw, err := os.ReadFile("../frontend/src/lib/mock/snapshot.json")
	if err != nil {
		t.Skip("snapshot.json missing")
	}

	s, err := NewService(NewStore(home))
	if err != nil {
		t.Fatal(err)
	}
	s.Today = func() time.Time { return time.Date(2026, 12, 3, 12, 0, 0, 0, time.Local) }
	d, err := s.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	gotRaw, _ := json.Marshal(d)

	var want, got any
	_ = json.Unmarshal(wantRaw, &want)
	_ = json.Unmarshal(gotRaw, &got)
	var diff []string
	compare("", want, got, &diff)
	for i, x := range diff {
		if i == 40 {
			t.Errorf("... and %d more differences", len(diff)-40)
			break
		}
		t.Error(x)
	}
}

func compare(path string, a, b any, diff *[]string) {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok {
			*diff = append(*diff, fmt.Sprintf("%s: want object, got %v", path, b))
			return
		}
		for k := range av {
			if _, ok := bv[k]; !ok {
				*diff = append(*diff, fmt.Sprintf("%s.%s: missing", path, k))
				continue
			}
			compare(path+"."+k, av[k], bv[k], diff)
		}
		for k := range bv {
			if _, ok := av[k]; !ok {
				*diff = append(*diff, fmt.Sprintf("%s.%s: extra", path, k))
			}
		}
	case []any:
		bv, ok := b.([]any)
		if !ok || len(av) != len(bv) {
			*diff = append(*diff, fmt.Sprintf("%s: different list (want %d items, got %v)", path, len(av), length(b)))
			return
		}
		for i := range av {
			compare(fmt.Sprintf("%s[%d]", path, i), av[i], bv[i], diff)
		}
	case float64:
		bv, ok := b.(float64)
		if !ok || math.Abs(av-bv) > 1e-6 {
			*diff = append(*diff, fmt.Sprintf("%s: want %v, got %v", path, av, b))
		}
	default:
		if a != b {
			*diff = append(*diff, fmt.Sprintf("%s: want %#v, got %#v", path, a, b))
		}
	}
}

func length(x any) any {
	if l, ok := x.([]any); ok {
		return len(l)
	}
	return x
}

func TestEuro(t *testing.T) {
	cases := map[float64]string{0: "0,00 €", 1234.5: "1.234,50 €", -12: "−12,00 €", 1234567.891: "1.234.567,89 €"}
	for v, want := range cases {
		if got := Euro(v, true); got != want {
			t.Errorf("Euro(%v) = %q, want %q", v, got, want)
		}
	}
}

func TestRound2(t *testing.T) {
	// like Python's round(x, 2)
	cases := map[float64]float64{2.675: 2.67, 0.125: 0.12, 1.005: 1.0, -1.235: -1.24, 29.645: 29.64}
	for v, want := range cases {
		if got := Round2(v); got != want {
			t.Errorf("Round2(%v) = %v, want %v", v, got, want)
		}
	}
}
