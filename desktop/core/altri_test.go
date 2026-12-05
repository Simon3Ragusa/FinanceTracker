package core

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Porting di tests/test_automazioni_archivio.py, più lettura di un CSV bancario.

func TestComandiChat(t *testing.T) {
	s := servizioVuoto(t)
	s.AggiungiMovimenti([]Movimento{mov("2026-10-10", "Spesa", 50), mov("2026-11-03", "Spesa", 20.5), mov("2026-11-13", "Stipendio", 900)})
	a := Automazioni{s}
	adesso := dt("2026-11-20T10:00")
	tm := a.TestoMese(AnnoMese{2026, 11}, false, adesso)
	rep := a.TestoMese(AnnoMese{2026, 11}, true, adesso)
	for _, x := range []struct{ testo, atteso string }{
		{tm, "Spese: 20,50 €"}, {tm, "Guadagni: 900,00 €"}, {rep, "Categorie principali:"}, {rep, "1. Spesa: 20,50 € (100%)"},
		{a.Risposta("/mese", adesso), "Riepilogo di Novembre 2026"},
		{a.Risposta("/report@miobot", adesso), "Report di Ottobre 2026"},
		{a.Risposta("/budget", adesso), "Nessun budget"},
		{a.Risposta("/previsione", adesso), "Previsione fino allo stipendio"},
		{a.Risposta("/saldo", adesso), "Saldo stimato"},
		{a.Risposta("/boh", adesso), "/previsione"},
	} {
		if !strings.Contains(x.testo, x.atteso) {
			t.Errorf("manca %q in:\n%s", x.atteso, x.testo)
		}
	}
}

func TestAutomazioniEsegui(t *testing.T) {
	s := servizioVuoto(t)
	s.AggiungiMovimenti([]Movimento{mov("2026-10-10", "Spesa", 50), mov("2026-11-03", "Spesa", 300)})
	b := Budget{Totale: 320, SogliaAvviso: 80}
	b.Categorie.Imposta("Spesa", 0)
	s.Archivio.SalvaBudget(b)
	chat := &chatFinta{msgs: []MessaggioGrezzo{{1, dt("2026-11-01"), "Spesa, 1"}}}
	s.Telegram = chat
	a := Automazioni{s}
	inviati, err := a.Esegui(dt("2026-11-20T10:00"))
	if err != nil {
		t.Fatal(err)
	}
	// report di ottobre, promemoria (50 giorni dal saldo iniziale), avviso budget (93%)
	if len(inviati) != 3 || !strings.Contains(inviati[0], "Report di Ottobre") || !strings.Contains(inviati[2], "Avviso budget") {
		t.Fatalf("inviati: %q", inviati)
	}
	chat.msgs = append(chat.msgs, MessaggioGrezzo{2, dt("2026-11-20T11:00"), "/saldo"})
	inviati, _ = a.Esegui(dt("2026-11-20T12:00"))
	if len(inviati) != 1 || !strings.Contains(inviati[0], "Saldo stimato") {
		t.Fatalf("secondo giro: %q", inviati)
	}
}

func TestAbbinamentoBanca(t *testing.T) {
	reg := []Movimento{mov("2026-11-03", "Spesa", 12.5), mov("2026-11-07", "Cibo fuori", 8, "contanti")}
	banca := []MovimentoBanca{{dt("2026-11-06"), -12.5, "POS ESSELUNGA"}, {dt("2026-11-07"), -30, "POS AMAZON"},
		{dt("2026-11-07"), -50, "PRELIEVO BANCOMAT"}}
	e, err := Confronta(banca, reg, TolleranzaGiorni)
	if err != nil {
		t.Fatal(err)
	}
	uguali(t, "abbinati", [][2]float64{{e.Abbinati[0].Banca.Importo, e.Abbinati[0].Registrato.Importo}}, [][2]float64{{-12.5, 12.5}})
	uguali(t, "solo banca", len(e.SoloBanca) == 1 && e.SoloBanca[0].Descrizione == "POS AMAZON", true)
	uguali(t, "ignorati", len(e.Ignorati) == 1 && e.Ignorati[0].Descrizione == "PRELIEVO BANCOMAT", true)
	uguali(t, "solo registrati", len(e.SoloRegistrati) == 1 && e.SoloRegistrati[0].Note == "contanti", true)
}

func TestCSVBanca(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "movimenti.csv")
	csv := "Banca Finta S.p.A.\nEstratto conto\n\nData operazione;Data valuta;Descrizione;Importo\n" +
		"05/11/2026;06/11/2026;POS ESSELUNGA MILANO;-12,50\n07/11/2026;07/11/2026;\"STIPENDIO; NOVEMBRE\";1.650,00\n" +
		"08/11/2026;08/11/2026;riga senza importo;\n"
	os.WriteFile(p, []byte(csv), 0o644)
	tab, err := LeggiTabella(p)
	if err != nil {
		t.Fatal(err)
	}
	a := NuovoArchivio(dir)
	m := a.IndovinaMappatura(tab.Header)
	if !m.Completa() || *m.Data != 0 || *m.Importo != 3 || m.Descrizione[0] != 2 {
		t.Fatalf("mappatura: %+v header %q", m, tab.Header)
	}
	movs, scartate := Converti(tab, m)
	uguali(t, "scartate", scartate, 1)
	uguali(t, "movimenti", []any{movs[0].Importo, movs[1].Importo, movs[1].Descrizione}, []any{-12.5, 1650, "STIPENDIO; NOVEMBRE"})
	uguali(t, "categoria", IndovinaCategoria(MovimentoBanca{Importo: 1650, Descrizione: "STIPENDIO NOV"}, catTest), "Stipendio")
}

func TestBackupGiornaliero(t *testing.T) {
	s := servizioVuoto(t)
	s.AggiungiMovimenti([]Movimento{mov("2026-11-03", "Spesa", 1)})
	os.WriteFile(filepath.Join(s.Archivio.Home, "sessione_finanze.session"), []byte("segreto"), 0o600)
	for g := 1; g <= 16; g++ {
		if _, err := s.Archivio.BackupGiornaliero(s.Settings, time.Date(2026, 11, g, 9, 0, 0, 0, time.Local)); err != nil {
			t.Fatal(err)
		}
	}
	if p, _ := s.Archivio.BackupGiornaliero(s.Settings, time.Date(2026, 11, 16, 20, 0, 0, 0, time.Local)); p != "" {
		t.Error("doppio backup nello stesso giorno")
	}
	zips, _ := filepath.Glob(filepath.Join(s.Archivio.BackupDir(), "*.zip"))
	uguali(t, "tenuti", len(zips), BackupDaTenere)
	uguali(t, "primo", filepath.Base(zips[0]), "backup_2026-11-03.zip")
	z, err := zip.OpenReader(zips[len(zips)-1])
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var nomi []string
	for _, f := range z.File {
		nomi = append(nomi, f.Name)
	}
	tutti := strings.Join(nomi, ",")
	if !strings.Contains(tutti, "Estratti/EstrattoConto_Novembre2026.xlsx") || !strings.Contains(tutti, "data/categorie.json") ||
		strings.Contains(tutti, "session") {
		t.Errorf("contenuto: %v", nomi)
	}
}
