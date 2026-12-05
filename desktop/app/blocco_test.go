package app

import (
	"errors"
	"testing"
	"time"
)

func TestUnaSolaCopia(t *testing.T) {
	attesaBlocco = 200 * time.Millisecond
	home := t.TempDir()
	f, err := bloccaDati(home)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bloccaDati(home); !errors.Is(err, ErrGiaAperto) {
		t.Fatalf("seconda copia: %v", err)
	}
	f.Close()
	g, err := bloccaDati(home)
	if err != nil {
		t.Fatalf("dopo la chiusura: %v", err)
	}
	g.Close()
}
