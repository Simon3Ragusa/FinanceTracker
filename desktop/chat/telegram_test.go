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

// Una sessione Telethon FINTA (chiave casuale) creata qui: la conversione deve conservare DC, indirizzo e chiave.
func TestImportaSessioneTelethon(t *testing.T) {
	home := t.TempDir()
	chiave := bytes.Repeat([]byte{7, 1, 9, 3}, 64)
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
	if _, err := db.Exec("INSERT INTO sessions VALUES (4, '149.154.167.92', 443, ?, NULL)", chiave); err != nil {
		t.Fatal(err)
	}
	db.Close()

	c := Nuovo(home, core.Settings{SessionName: "sessione_finanze", ApiID: 1, ApiHash: "x"})
	if err := c.importaTelethon(); err != nil {
		t.Fatal(err)
	}
	d, err := (&session.Loader{Storage: &session.FileStorage{Path: filepath.Join(home, "sessione_finanze.gotd.json")}}).Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if d.DC != 4 || d.Addr != "149.154.167.92:443" || !bytes.Equal(d.AuthKey, chiave) || len(d.AuthKeyID) != 8 {
		t.Fatalf("sessione convertita male: dc=%d addr=%s", d.DC, d.Addr)
	}
	// la seconda volta non riconverte (la sessione nuova ha la precedenza)
	os.Remove(filepath.Join(home, "sessione_finanze.session"))
	if err := c.importaTelethon(); err != nil {
		t.Fatal(err)
	}
}
