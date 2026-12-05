package chat

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/gotd/td/session"

	"FinanceTracker/core"
)

// A FAKE Telethon session (random key) created here: the conversion must keep DC, address and key.
func TestImportTelethonSession(t *testing.T) {
	home := t.TempDir()
	key := bytes.Repeat([]byte{7, 1, 9, 3}, 64)
	db, err := sql.Open("sqlite", filepath.Join(home, "sessione_finanze.session"))
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"CREATE TABLE sessions (dc_id integer primary key, server_address text, port integer, auth_key blob, takeout_id integer)",
		"CREATE TABLE entities (id integer primary key, hash integer not null, username text, phone integer, name text, date integer)",
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec("INSERT INTO sessions VALUES (4, '149.154.167.92', 443, ?, NULL)", key); err != nil {
		t.Fatal(err)
	}
	db.Close()

	c := New(home, core.Settings{SessionName: "sessione_finanze", ApiID: 1, ApiHash: "x"})
	if err := c.importTelethon(); err != nil {
		t.Fatal(err)
	}
	d, err := (&session.Loader{Storage: &session.FileStorage{Path: filepath.Join(home, "sessione_finanze.gotd.json")}}).Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if d.DC != 4 || d.Addr != "149.154.167.92:443" || !bytes.Equal(d.AuthKey, key) || len(d.AuthKeyID) != 8 {
		t.Fatalf("session converted wrongly: dc=%d addr=%s", d.DC, d.Addr)
	}
	// the second time it does not convert again (the new session wins)
	os.Remove(filepath.Join(home, "sessione_finanze.session"))
	if err := c.importTelethon(); err != nil {
		t.Fatal(err)
	}
}
