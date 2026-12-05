package core

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Porting di tests/test_parser.py e tests/test_service.py, più l'export con una chat finta.

var catTest = []Categoria{
	{"Spesa", Spesa, []string{"supermercato"}, false},
	{"Cibo fuori", Spesa, []string{"ristorante", "cibo"}, false},
	{"Abbonamenti", Spesa, []string{}, false},
	{"Regali", Spesa, []string{}, true},
	{"Stipendio", Guadagno, []string{}, false},
	{"Bonifici", Guadagno, []string{"bonifico"}, false},
}

func mov(quando, categoria string, importo float64, extra ...string) Movimento {
	tipo := tipiCategorie(catTest)[categoria]
	if !strings.Contains(quando, "T") {
		quando += "T12:00"
	}
	d, _ := ParseISO(quando)
	m := Movimento{d, tipo, categoria, importo, "", FonteTelegram, ""}
	if len(extra) > 0 {
		m.Note = extra[0]
	}
	if len(extra) > 1 {
		m.Fonte = extra[1]
	}
	if len(extra) > 2 {
		m.Rif = extra[2]
	}
	if m.Rif == "" {
		m.Rif = "T-" + quando + "-" + categoria
	}
	return m
}

func dt(s string) time.Time { t, _ := ParseISO(s); return t }

// servizioVuoto: cartella dati vuota, saldo iniziale 1000 € al 1/10/2026.
func servizioVuoto(t *testing.T) *Servizio {
	t.Helper()
	home := t.TempDir()
	a := NuovoArchivio(home)
	st := SettingsPredefinite()
	st.SaldoIniziale, st.SaldoInizialeData, st.LogInChat = 1000, "2026-10-01T00:00", false
	if err := a.SalvaSettings(st); err != nil {
		t.Fatal(err)
	}
	if err := a.SalvaCategorie(catTest); err != nil {
		t.Fatal(err)
	}
	s, err := NuovoServizio(a)
	if err != nil {
		t.Fatal(err)
	}
	s.Oggi = func() time.Time { return dt("2026-11-12T10:00") }
	return s
}

func uguali(t *testing.T, cosa string, ottenuto, atteso any) {
	t.Helper()
	a, _ := json.Marshal(ottenuto)
	b, _ := json.Marshal(atteso)
	if string(a) != string(b) {
		t.Errorf("%s: ottenuto %s, atteso %s", cosa, a, b)
	}
}

// ------------------------------------------------------------------ parser

func TestParser(t *testing.T) {
	p := func(testo string) MessaggioParsato { return ParseMessaggio(1, dt("2026-11-05T10:00"), testo, catTest) }
	m := p("Spesa, 12.5, Esselunga")
	uguali(t, "base", []any{m.Categoria.Nome, m.Importo, m.Note, m.Errore}, []any{"Spesa", 12.5, "Esselunga", ""})
	uguali(t, "alias", p("SUPERMERCATO, 3").Categoria.Nome, "Spesa")
	uguali(t, "alias2", p("ristorante, 20, pizza").Categoria.Nome, "Cibo fuori")
	uguali(t, "virgola", []any{p("Spesa, 12,50, pane").Importo, p("Spesa, 12,50, pane").Note}, []any{12.5, "pane"})
	uguali(t, "punto e virgola", []any{p("Spesa; 12,50; pane, latte").Importo, p("Spesa; 12,50; pane, latte").Note},
		[]any{12.5, "pane, latte"})
	uguali(t, "segno", []any{p("Spesa, -7").Importo, p("Spesa, 7 €").Importo}, []any{7, 7})
	uguali(t, "note", []any{p("Spesa, 4").Note, p("Spesa, 4, pane, latte").Note}, []any{"", "pane, latte"})
	uguali(t, "segni app", []any{p("Spesa, 4, pane ✅").Note, p("Spesa, 4, pane ✅").Errore}, []any{"pane", ""})
	if !strings.Contains(p("solo testo").Errore, "formato") || !strings.Contains(p("Spesa, tanti").Errore, "importo non valido") ||
		p("Spesa, 0").Errore != "importo zero" {
		t.Error("errori non riconosciuti")
	}
	g := p("Gelato, 3")
	if g.Errore != "" || g.Categoria != nil || g.CategoriaScritta != "Gelato" {
		t.Error("categoria sconosciuta")
	}
}

// ------------------------------------------------------------------ excel

func TestScritturaERiletturaIdentiche(t *testing.T) {
	dir := t.TempDir()
	movs := []Movimento{mov("2026-11-03T08:15", "Spesa", 12.34, "pane, latte"),
		mov("2026-11-13", "Stipendio", 1500, "", "Manuale", "MAN-1"),
		mov("2026-11-30T23:59", "Abbonamenti", 0.99, "iCloud", "Costo fisso", "FIX-a-202611")}
	path := FileMese(dir, AnnoMese{2026, 11})
	if err := ScriviMese(path, AnnoMese{2026, 11}, movs, catTest, time.Now()); err != nil {
		t.Fatal(err)
	}
	letti, err := LeggiMovimenti(path, catTest)
	if err != nil {
		t.Fatal(err)
	}
	uguali(t, "rilettura", letti, movs)
	uguali(t, "nome", filepath.Base(path), "EstrattoConto_Novembre2026.xlsx")
	uguali(t, "elenco", ElencoMesi(dir), []AnnoMese{{2026, 11}})
}

func TestSettimaneLunDom(t *testing.T) {
	s := SettimaneDelMese(AnnoMese{2026, 11}) // 1/11/2026 è domenica
	uguali(t, "prima", []string{data(s[0].Inizio), data(s[0].Fine)}, []string{"2026-11-01", "2026-11-01"})
	uguali(t, "seconda", []string{data(s[1].Inizio), data(s[1].Fine)}, []string{"2026-11-02", "2026-11-08"})
	uguali(t, "ultima", data(s[len(s)-1].Fine), "2026-11-30")
}

// I dati finti riscritti da Go devono dare esattamente la stessa fotografia di Python.
func TestRiscritturaDatiFinti(t *testing.T) {
	src, _ := filepath.Abs("../../devdata")
	if _, err := os.Stat(filepath.Join(src, "data", "settings.json")); err != nil {
		t.Skip("devdata mancante")
	}
	home := t.TempDir()
	filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(home, rel), 0o755)
		}
		b, _ := os.ReadFile(p)
		return os.WriteFile(filepath.Join(home, rel), b, 0o644)
	})
	s, err := NuovoServizio(NuovoArchivio(home))
	if err != nil {
		t.Fatal(err)
	}
	s.Oggi = func() time.Time { return time.Date(2026, 12, 3, 12, 0, 0, 0, time.Local) }
	if err := s.RigeneraTutto(nil); err != nil {
		t.Fatal(err)
	}
	d, _ := s.Fotografia()
	ottenutoRaw, _ := json.Marshal(d)
	attesoRaw, _ := os.ReadFile("../frontend/src/lib/mock/snapshot.json")
	var atteso, ottenuto any
	json.Unmarshal(attesoRaw, &atteso)
	json.Unmarshal(ottenutoRaw, &ottenuto)
	var diff []string
	confronta("", atteso, ottenuto, &diff)
	for i, x := range diff {
		if i == 20 {
			break
		}
		t.Error(x)
	}
	if v := os.Getenv("FT_CONSERVA"); v != "" { // per il controllo incrociato con Python
		os.CopyFS(v, os.DirFS(home))
	}
}

// ------------------------------------------------------------------ saldo e modifiche

func TestSaldoStimato(t *testing.T) {
	s := servizioVuoto(t)
	s.AggiungiMovimenti([]Movimento{mov("2026-10-05", "Spesa", 100), mov("2026-11-13", "Stipendio", 500),
		mov("2026-11-20", "Cibo fuori", 30)})
	a, _ := s.SaldoStimato(dt("2026-10-31"))
	b, _ := s.SaldoStimato(dt("2026-11-30"))
	_, ok := s.SaldoStimato(dt("2026-09-30"))
	uguali(t, "saldi", []any{a, b, ok}, []any{900, 1370, false})
}

func TestRifDuplicatiNonReimportati(t *testing.T) {
	s := servizioVuoto(t)
	m := mov("2026-11-05", "Spesa", 10, "", FonteTelegram, "TG-1")
	_, n1, _ := s.AggiungiMovimenti([]Movimento{m})
	_, n2, _ := s.AggiungiMovimenti([]Movimento{m})
	uguali(t, "aggiunti", []int{n1, n2}, []int{1, 0})
}

func TestModificaSpostaDiMese(t *testing.T) {
	s := servizioVuoto(t)
	m := mov("2026-11-05", "Spesa", 10, "", FonteTelegram, "TG-1")
	s.AggiungiMovimenti([]Movimento{m})
	if err := s.ModificaMovimento(m, mov("2026-10-28", "Cibo fuori", 15, "", FonteTelegram, "ignorato")); err != nil {
		t.Fatal(err)
	}
	uguali(t, "novembre", len(s.MovimentiMese(AnnoMese{2026, 11})), 0)
	ott := s.MovimentiMese(AnnoMese{2026, 10})
	uguali(t, "ottobre", []any{ott[0].Rif, ott[0].Categoria, ott[0].Importo}, []any{"TG-1", "Cibo fuori", 15})
}

func TestCostoFissoEliminatoRestaAnnullato(t *testing.T) {
	s := servizioVuoto(t)
	f := mov("2026-11-25", "Abbonamenti", 13.97, "Internet", FonteFisso, "FIX-x-202611")
	s.AggiungiMovimenti([]Movimento{f})
	s.EliminaMovimento(AnnoMese{2026, 11}, f.Rif)
	l := s.MovimentiMese(AnnoMese{2026, 11})
	if len(l) != 1 || l[0].Importo != 0 || !strings.Contains(l[0].Note, "annullato") {
		t.Fatalf("costo fisso: %+v", l)
	}
	if s.ModificaMovimento(l[0], mov("2026-12-25", "Abbonamenti", 1)) == nil {
		t.Error("un costo fisso non deve cambiare mese")
	}
	m := mov("2026-11-05", "Spesa", 10, "", FonteTelegram, "TG-9")
	s.AggiungiMovimenti([]Movimento{m})
	s.EliminaMovimento(AnnoMese{2026, 11}, "TG-9")
	uguali(t, "eliminato", len(s.MovimentiMese(AnnoMese{2026, 11})), 1)
}

func TestConfrontoStessoPeriodo(t *testing.T) {
	s := servizioVuoto(t)
	s.AggiungiMovimenti([]Movimento{mov("2026-10-05", "Spesa", 40), mov("2026-10-20", "Spesa", 60),
		mov("2026-11-03", "Spesa", 10)})
	uguali(t, "stesso periodo", s.ConfrontoPrecedente(AnnoMese{2026, 11}), Confronto{40, 0, "stesso periodo di ottobre"})
	s.Oggi = func() time.Time { return dt("2026-12-02") }
	uguali(t, "mese intero", s.ConfrontoPrecedente(AnnoMese{2026, 11}).Spese, 100)
	if s.ConfrontoPrecedente(AnnoMese{2026, 10}) != nil {
		t.Error("senza mese precedente deve essere nil")
	}
}

func TestCostiFissiDovuti(t *testing.T) {
	cf := []CostoFisso{{Descrizione: "Internet", Categoria: "Abbonamenti", Importo: 13.97, Giorno: 25, Attivo: true, ID: "net"},
		{Descrizione: "Paga", Categoria: "Stipendio", Importo: 1500, Giorno: 31, Attivo: true, ID: "paga"},
		{Descrizione: "Vecchio", Categoria: "Abbonamenti", Importo: 5, Giorno: 1, Al: "2026-10", Attivo: true, ID: "old"}}
	d := CostiFissiDovuti(cf, []AnnoMese{{2026, 11}}, nil, catTest, dt("2026-11-30"))
	var got [][3]any
	for _, m := range d {
		got = append(got, [3]any{m.Rif, m.Data.Day(), m.Tipo})
	}
	uguali(t, "dovuti", got, [][3]any{{"FIX-net-202611", 25, "Spesa"}, {"FIX-paga-202611", 30, "Guadagno"}})
	es := map[AnnoMese]map[string]bool{{2026, 11}: {"FIX-net-202611": true}}
	uguali(t, "già registrati", len(CostiFissiDovuti(cf, []AnnoMese{{2026, 11}}, es, catTest, dt("2026-11-26"))), 0)
}

func TestCheckpointConRettifica(t *testing.T) {
	s := servizioVuoto(t)
	s.AggiungiMovimenti([]Movimento{mov("2026-11-05", "Spesa", 100)})
	cp, err := s.CreaCheckpoint(dt("2026-11-10T12:00"), 850, true, "")
	if err != nil {
		t.Fatal(err)
	}
	uguali(t, "cp", []any{cp.SaldoStimato, cp.Rettifica, cp.Spese, cp.NMovimenti}, []any{900, -50, 100, 1})
	haRettifica := func() bool {
		for _, m := range s.MovimentiMese(AnnoMese{2026, 11}) {
			if m.Categoria == CatSpeseNonRegistrate {
				return true
			}
		}
		return false
	}
	if !haRettifica() {
		t.Error("manca la rettifica")
	}
	saldo, _ := s.SaldoStimato(dt("2026-11-30"))
	uguali(t, "saldo", saldo, 850)
	uguali(t, "scostamento", *s.Scostamento(cp), 0)
	s.AggiungiMovimenti([]Movimento{mov("2026-11-06", "Spesa", 7)})
	uguali(t, "scostamento dopo", *s.Scostamento(cp), -7)
	if _, err := s.CreaCheckpoint(dt("2026-11-09T00:00"), 800, false, ""); err == nil {
		t.Error("le revisioni devono andare avanti nel tempo")
	}
	s.EliminaCheckpoint(cp.ID, true)
	uguali(t, "checkpoint", len(s.Checkpoints()), 0)
	if haRettifica() {
		t.Error("la rettifica doveva sparire")
	}
}

// ------------------------------------------------------------------ export

type chatFinta struct {
	msgs    []MessaggioGrezzo
	segnati map[int64][2]string
	inviati []string
}

func (c *chatFinta) Scarica(min int64) ([]MessaggioGrezzo, error) {
	var out []MessaggioGrezzo
	for _, m := range c.msgs {
		if m.ID > min {
			out = append(out, m)
		}
	}
	return out, nil
}
func (c *chatFinta) Segna(s map[int64][2]string) (int, error) { c.segnati = s; return len(s), nil }
func (c *chatFinta) Invia(t string) error                     { c.inviati = append(c.inviati, t); return nil }
func (c *chatFinta) UltimoID() (int64, error)                 { return int64(len(c.msgs)), nil }

func TestExport(t *testing.T) {
	s := servizioVuoto(t)
	chat := &chatFinta{msgs: []MessaggioGrezzo{
		{1, dt("2026-11-10T09:00"), "Spesa, 12,50, pane"},
		{2, dt("2026-11-10T13:00"), "Gelato, 3"},
		{3, dt("2026-11-11T08:00"), "boh"},
		{4, dt("2026-11-11T09:00"), "📒 log dell'app"},
		{5, dt("2026-11-11T20:00"), "ristorante, 30"},
	}}
	s.Telegram = chat
	s.Costi = []CostoFisso{{Descrizione: "Affitto", Categoria: "Abbonamenti", Importo: 500, Giorno: 3, Attivo: true, ID: "aff"}}
	ant, err := s.PreparaExport(false)
	if err != nil {
		t.Fatal(err)
	}
	uguali(t, "anteprima", []int{len(ant.Validi), len(ant.DaMappare), len(ant.Invalidi), len(ant.CostiFissi)}, []int{2, 1, 1, 1})
	es, err := s.ConfermaExport(ant, map[int64]string{2: "Cibo fuori"})
	if err != nil {
		t.Fatal(err)
	}
	uguali(t, "aggiunti", es.Aggiunti, 4)
	uguali(t, "segni", []string{chat.segnati[1][1], chat.segnati[2][1], chat.segnati[3][1]},
		[]string{SegnoEsportato, SegnoEsportato, SegnoScartato})
	sb, _ := s.Archivio.Segnalibro(s.Settings)
	uguali(t, "segnalibro", sb.MsgID, 5)
	// un secondo export non trova nulla di nuovo
	ant2, _ := s.PreparaExport(false)
	if !ant2.Vuota() || len(ant2.Invalidi) > 0 {
		t.Error("il secondo export doveva essere vuoto")
	}
	// il reimport da capo salta i già presenti e i già scartati
	ant3, _ := s.PreparaExport(true)
	uguali(t, "reimport", []int{len(ant3.Validi), len(ant3.DaMappare), len(ant3.Invalidi), ant3.GiaPresenti}, []int{0, 0, 0, 4})
}

func TestRinominaCategoria(t *testing.T) {
	s := servizioVuoto(t)
	s.SalvaCostiFissi([]CostoFisso{{Descrizione: "Netflix", Categoria: "Abbonamenti", Importo: 13.99, Giorno: 5, Attivo: true}})
	b := Budget{Totale: 1000, SogliaAvviso: 80}
	b.Categorie.Imposta("Spesa", 300)
	b.Categorie.Imposta("Abbonamenti", 20)
	s.Archivio.SalvaBudget(b)
	s.AggiungiMovimenti([]Movimento{mov("2026-11-05", "Abbonamenti", 9.99, "x", FonteTelegram, "TG-1")})

	cats := slices.Clone(s.Categorie)
	for i := range cats {
		if cats[i].Nome == "Abbonamenti" {
			cats[i].Nome = "Servizi"
		}
	}
	if err := s.SalvaCategorie(cats, map[string]string{"Abbonamenti": "Servizi"}); err != nil {
		t.Fatal(err)
	}
	uguali(t, "costo fisso", s.Costi[0].Categoria, "Servizi")
	b2, _ := s.Archivio.Budget()
	uguali(t, "budget", b2.Categorie.Chiavi, []string{"Spesa", "Servizi"})
	uguali(t, "movimento", s.MovimentiMese(AnnoMese{2026, 11})[0].Categoria, "Servizi")
}
