package app

import (
	"errors"
	"testing"
	"time"
)

func TestSingleCopy(t *testing.T) {
	lockWait = 200 * time.Millisecond
	home := t.TempDir()
	f, err := lockData(home)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lockData(home); !errors.Is(err, ErrAlreadyOpen) {
		t.Fatalf("second copy: %v", err)
	}
	f.Close()
	g, err := lockData(home)
	if err != nil {
		t.Fatalf("after closing: %v", err)
	}
	g.Close()
}
