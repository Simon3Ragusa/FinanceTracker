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

// Test "golden": sui dati FINTI (devdata/) il backend Go deve dare esattamente gli stessi dati che dava
// la vecchia versione Python (frontend/src/lib/mock/snapshot.json). Generatore e versione Python sono
// nella cronologia git (commit fffe821 e precedenti).

func TestFotografiaComePython(t *testing.T) {
	home, _ := filepath.Abs("../../devdata")
	if _, err := os.Stat(filepath.Join(home, "data", "settings.json")); err != nil {
		t.Skip("devdata mancante")
	}
	attesoRaw, err := os.ReadFile("../frontend/src/lib/mock/snapshot.json")
	if err != nil {
		t.Skip("snapshot.json mancante")
	}

	s, err := NuovoServizio(NuovoArchivio(home))
	if err != nil {
		t.Fatal(err)
	}
	s.Oggi = func() time.Time { return time.Date(2026, 12, 3, 12, 0, 0, 0, time.Local) }
	d, err := s.Fotografia()
	if err != nil {
		t.Fatal(err)
	}
	ottenutoRaw, _ := json.Marshal(d)

	var atteso, ottenuto any
	_ = json.Unmarshal(attesoRaw, &atteso)
	_ = json.Unmarshal(ottenutoRaw, &ottenuto)
	var diff []string
	confronta("", atteso, ottenuto, &diff)
	for i, x := range diff {
		if i == 40 {
			t.Errorf("... e altre %d differenze", len(diff)-40)
			break
		}
		t.Error(x)
	}
}

func confronta(path string, a, b any, diff *[]string) {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok {
			*diff = append(*diff, fmt.Sprintf("%s: atteso oggetto, ottenuto %v", path, b))
			return
		}
		for k := range av {
			if _, ok := bv[k]; !ok {
				*diff = append(*diff, fmt.Sprintf("%s.%s: manca", path, k))
				continue
			}
			confronta(path+"."+k, av[k], bv[k], diff)
		}
		for k := range bv {
			if _, ok := av[k]; !ok {
				*diff = append(*diff, fmt.Sprintf("%s.%s: in più", path, k))
			}
		}
	case []any:
		bv, ok := b.([]any)
		if !ok || len(av) != len(bv) {
			*diff = append(*diff, fmt.Sprintf("%s: lista diversa (attesi %d elementi, ottenuto %v)", path, len(av), lunghezza(b)))
			return
		}
		for i := range av {
			confronta(fmt.Sprintf("%s[%d]", path, i), av[i], bv[i], diff)
		}
	case float64:
		bv, ok := b.(float64)
		if !ok || math.Abs(av-bv) > 1e-6 {
			*diff = append(*diff, fmt.Sprintf("%s: atteso %v, ottenuto %v", path, av, b))
		}
	default:
		if a != b {
			*diff = append(*diff, fmt.Sprintf("%s: atteso %#v, ottenuto %#v", path, a, b))
		}
	}
}

func lunghezza(x any) any {
	if l, ok := x.([]any); ok {
		return len(l)
	}
	return x
}

func TestEuro(t *testing.T) {
	casi := map[float64]string{0: "0,00 €", 1234.5: "1.234,50 €", -12: "−12,00 €", 1234567.891: "1.234.567,89 €"}
	for v, atteso := range casi {
		if got := Euro(v, true); got != atteso {
			t.Errorf("Euro(%v) = %q, atteso %q", v, got, atteso)
		}
	}
}

func TestArrotonda(t *testing.T) {
	// come round(x, 2) di Python
	casi := map[float64]float64{2.675: 2.67, 0.125: 0.12, 1.005: 1.0, -1.235: -1.24, 29.645: 29.64}
	for v, atteso := range casi {
		if got := Arrotonda(v); got != atteso {
			t.Errorf("Arrotonda(%v) = %v, atteso %v", v, got, atteso)
		}
	}
}
