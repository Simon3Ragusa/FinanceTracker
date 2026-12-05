package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// HomeDir: dove stanno i dati dell'utente (%APPDATA%\FinanceTracker), spostabile con
// FINANCETRACKER_HOME (usata da sviluppo e test con i dati finti).
func HomeDir() string {
	if h := os.Getenv("FINANCETRACKER_HOME"); h != "" {
		return h
	}
	// Windows: %APPDATA%; Mac: ~/Library/Application Support; Linux: ~/.config
	base, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "FinanceTracker")
}

// Settings ha gli stessi campi (e nomi JSON) di config.Settings in Python.
type Settings struct {
	ApiID                     int64   `json:"api_id"`
	ApiHash                   string  `json:"api_hash"`
	Channel                   int64   `json:"channel"`
	SessionName               string  `json:"session_name"`
	BookmarkFile              string  `json:"bookmark_file"`
	OutputDir                 string  `json:"output_dir"`
	SegnaEsportati            bool    `json:"segna_esportati"`
	LogInChat                 bool    `json:"log_in_chat"`
	SaldoIniziale             float64 `json:"saldo_iniziale"`
	SaldoInizialeData         string  `json:"saldo_iniziale_data"`
	ComandiChat               bool    `json:"comandi_chat"`
	ReportMensile             bool    `json:"report_mensile"`
	PromemoriaRevisioneGiorni int     `json:"promemoria_revisione_giorni"`
	GiornoStipendio           int     `json:"giorno_stipendio"`
	CategoriaStipendio        string  `json:"categoria_stipendio"`
	ObiettivoRisparmio        float64 `json:"obiettivo_risparmio"`
	SogliaStraordinaria       float64 `json:"soglia_straordinaria"`
	BotToken                  string  `json:"bot_token,omitempty"` // bot del comando rapido per iPhone (BotFather)
	BotUsername               string  `json:"bot_username,omitempty"`
}

func SettingsPredefinite() Settings {
	return Settings{
		SessionName: "sessione_finanze", BookmarkFile: "data/segnalibro.json", OutputDir: "Estratti",
		SegnaEsportati: true, LogInChat: true, SaldoInizialeData: time.Now().Format("2006-01-02T15:04"),
		ComandiChat: true, ReportMensile: true, PromemoriaRevisioneGiorni: 14, CategoriaStipendio: "Stipendio",
		ObiettivoRisparmio: 100, SogliaStraordinaria: 100,
	}
}

type Categoria struct {
	Nome           string   `json:"nome"`
	Tipo           string   `json:"tipo"`
	Alias          []string `json:"alias"`
	EscludiGrafico bool     `json:"escludi_grafico"`
}

// Proposte alla prima configurazione (si possono togliere): quelle di Python più alcune comuni.
var CategoriePredefinite = []Categoria{
	{"Casa", Spesa, []string{"affitto", "mutuo"}, false},
	{"Bollette", Spesa, []string{"bolletta", "utenze"}, false},
	{"Spesa", Spesa, []string{"supermercato"}, false},
	{"Cibo fuori", Spesa, []string{"ristorante", "cibo"}, false},
	{"Trasporti/viaggi", Spesa, []string{"trasporti", "viaggi", "viaggio", "trasporto"}, false},
	{"Uscite/Svago", Spesa, []string{"uscite", "svago", "uscita"}, false},
	{"Sport", Spesa, []string{"palestra"}, false},
	{"Abbonamenti", Spesa, []string{"abbonamento"}, false},
	{"Salute", Spesa, []string{"farmacia", "medico"}, false},
	{"Regali", Spesa, []string{"regalo"}, false},
	{"Stipendio", Guadagno, []string{}, false},
	{"Bonifici", Guadagno, []string{"bonifico"}, false},
}

const (
	CatSpeseNonRegistrate   = "Spese non registrate"
	CatEntrateNonRegistrate = "Entrate non registrate"
)

type CostoFisso struct {
	Descrizione string  `json:"descrizione"`
	Categoria   string  `json:"categoria"`
	Importo     float64 `json:"importo"`
	Giorno      int     `json:"giorno"`
	Dal         string  `json:"dal"` // "YYYY-MM" (vuoto = sempre)
	Al          string  `json:"al"`  // "YYYY-MM" (vuoto = nessuna scadenza)
	Attivo      bool    `json:"attivo"`
	ID          string  `json:"id"`
}

// UnmarshalJSON applica i valori predefiniti di Python ai campi mancanti.
func (c *CostoFisso) UnmarshalJSON(b []byte) error {
	type grezzo CostoFisso
	g := grezzo{Giorno: 1, Attivo: true}
	if err := json.Unmarshal(b, &g); err != nil {
		return err
	}
	*c = CostoFisso(g)
	if c.ID == "" {
		c.ID = NuovoID()
	}
	return nil
}

func (c *Categoria) UnmarshalJSON(b []byte) error {
	type grezzo Categoria
	g := grezzo{Tipo: Spesa}
	if err := json.Unmarshal(b, &g); err != nil {
		return err
	}
	*c = Categoria(g)
	if c.Alias == nil {
		c.Alias = []string{}
	}
	return nil
}

func (c *Checkpoint) UnmarshalJSON(b []byte) error {
	type grezzo Checkpoint
	var g grezzo
	if err := json.Unmarshal(b, &g); err != nil {
		return err
	}
	*c = Checkpoint(g)
	if c.ID == "" {
		c.ID = NuovoID()
	}
	return nil
}

func (c CostoFisso) ValePer(am AnnoMese) bool {
	ym := am.Chiave()
	return c.Attivo && (c.Dal == "" || c.Dal <= ym) && (c.Al == "" || ym <= c.Al)
}

// Checkpoint: revisione validata (a Data il saldo reale era SaldoReale).
type Checkpoint struct {
	Data         string  `json:"data"` // "YYYY-MM-DDTHH:MM"
	SaldoReale   float64 `json:"saldo_reale"`
	SaldoStimato float64 `json:"saldo_stimato"`
	Rettifica    float64 `json:"rettifica"`
	RettificaRif string  `json:"rettifica_rif"`
	Spese        float64 `json:"spese"`
	Guadagni     float64 `json:"guadagni"`
	NMovimenti   int     `json:"n_movimenti"`
	Note         string  `json:"note"`
	CreatoIl     string  `json:"creato_il"`
	ID           string  `json:"id"`
}

func (c Checkpoint) SaldoValidato() float64 { return Arrotonda(c.SaldoStimato + c.Rettifica) }

// Budget: le categorie mantengono l'ordine del file (conta per l'ordine delle voci).
type Budget struct {
	Totale        float64     `json:"totale"`
	Categorie     MappaOrdine `json:"categorie"`
	RiportaAvanzo bool        `json:"riporta_avanzo"`
	SogliaAvviso  int         `json:"soglia_avviso"`
}

// MappaOrdine è un dizionario nome -> importo che ricorda l'ordine di inserimento (come i dict Python).
type MappaOrdine struct {
	Chiavi []string
	Valori map[string]float64
}

func (m *MappaOrdine) Imposta(k string, v float64) {
	if m.Valori == nil {
		m.Valori = map[string]float64{}
	}
	if _, ok := m.Valori[k]; !ok {
		m.Chiavi = append(m.Chiavi, k)
	}
	m.Valori[k] = v
}

func (m MappaOrdine) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range m.Chiavi {
		if i > 0 {
			b.WriteByte(',')
		}
		kj, _ := json.Marshal(k)
		vj, _ := json.Marshal(m.Valori[k])
		b.Write(kj)
		b.WriteByte(':')
		b.Write(vj)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func (m *MappaOrdine) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return fmt.Errorf("budget: attesa una mappa")
	}
	*m = MappaOrdine{}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		var v float64
		if err := dec.Decode(&v); err != nil {
			return err
		}
		m.Imposta(t.(string), v)
	}
	return nil
}

// Stato delle automazioni in chat (lo aggiorna l'app).
type Stato struct {
	ComandiUltimoID   int64                     `json:"comandi_ultimo_id"`
	ReportInviati     []string                  `json:"report_inviati"`
	PromemoriaInviato string                    `json:"promemoria_inviato"`
	AvvisiBudget      map[string]map[string]int `json:"avvisi_budget"`
}

// Segnalibro: ultimo messaggio Telegram già esportato.
type Segnalibro struct {
	MsgID         int64  `json:"msg_id"`
	DataMessaggio string `json:"data_messaggio"`
	EsportatoIl   string `json:"esportato_il"`
}

// ------------------------------------------------------------------ lettura/scrittura dei JSON

// Archivio dà accesso ai file di una cartella dati (HomeDir o quella dei test).
type Archivio struct {
	Home string
}

func NuovoArchivio(home string) *Archivio { return &Archivio{Home: home} }

func (a *Archivio) DataDir() string         { return filepath.Join(a.Home, "data") }
func (a *Archivio) file(nome string) string { return filepath.Join(a.DataDir(), nome) }
func (a *Archivio) Risolvi(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(a.Home, filepath.FromSlash(p))
}

func leggiJSON(path string, v any) (bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return false, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return true, nil
}

// scriviJSON scrive in modo atomico (file temporaneo + rinomina), indentato come Python.
func scriviJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	tmp := strings.TrimSuffix(path, filepath.Ext(path)) + ".tmp"
	if err := os.WriteFile(tmp, bytes.TrimRight(buf.Bytes(), "\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (a *Archivio) Settings() (Settings, error) {
	s := SettingsPredefinite()
	// se manca non si crea qui: è il primo avvio e lo salva la configurazione iniziale
	_, err := leggiJSON(a.file("settings.json"), &s)
	if s.BookmarkFile == "segnalibro.txt" {
		s.BookmarkFile = "data/segnalibro.json"
	}
	return s, err
}
func (a *Archivio) SalvaSettings(s Settings) error { return scriviJSON(a.file("settings.json"), s) }

// PrimoAvvio: non c'è ancora nessuna configurazione (né della versione Python né di questa).
func (a *Archivio) PrimoAvvio() bool {
	_, err := os.Stat(a.file("settings.json"))
	return errors.Is(err, os.ErrNotExist)
}

func (a *Archivio) Categorie() ([]Categoria, error) {
	var c []Categoria
	ok, err := leggiJSON(a.file("categorie.json"), &c)
	if err == nil && !ok {
		c = append([]Categoria(nil), CategoriePredefinite...)
	}
	for i := range c {
		if c[i].Alias == nil {
			c[i].Alias = []string{}
		}
		if c[i].Tipo == "" {
			c[i].Tipo = Spesa
		}
	}
	return c, err
}
func (a *Archivio) SalvaCategorie(c []Categoria) error {
	return scriviJSON(a.file("categorie.json"), c)
}

func (a *Archivio) CostiFissi() ([]CostoFisso, error) {
	var c []CostoFisso
	ok, err := leggiJSON(a.file("costi_fissi.json"), &c)
	if err == nil && !ok {
		c = []CostoFisso{}
	}
	return c, err
}
func (a *Archivio) SalvaCostiFissi(c []CostoFisso) error {
	return scriviJSON(a.file("costi_fissi.json"), c)
}

func (a *Archivio) Budget() (Budget, error) {
	b := Budget{SogliaAvviso: 80}
	_, err := leggiJSON(a.file("budget.json"), &b)
	return b, err
}
func (a *Archivio) SalvaBudget(b Budget) error { return scriviJSON(a.file("budget.json"), b) }

func (a *Archivio) Stato() (Stato, error) {
	s := Stato{ReportInviati: []string{}, AvvisiBudget: map[string]map[string]int{}}
	_, err := leggiJSON(a.file("stato.json"), &s)
	return s, err
}
func (a *Archivio) SalvaStato(s Stato) error { return scriviJSON(a.file("stato.json"), s) }

// Checkpoints restituisce le revisioni dalla più vecchia.
func (a *Archivio) Checkpoints() ([]Checkpoint, error) {
	var c []Checkpoint
	_, err := leggiJSON(a.file("revisioni.json"), &c)
	sort.SliceStable(c, func(i, j int) bool { return c[i].Data < c[j].Data })
	return c, err
}
func (a *Archivio) SalvaCheckpoints(c []Checkpoint) error {
	c = append([]Checkpoint{}, c...)
	sort.SliceStable(c, func(i, j int) bool { return c[i].Data < c[j].Data })
	return scriviJSON(a.file("revisioni.json"), c)
}

func (a *Archivio) Segnalibro(s Settings) (Segnalibro, error) {
	var sb Segnalibro
	_, err := leggiJSON(a.Risolvi(s.BookmarkFile), &sb)
	return sb, err
}
func (a *Archivio) SalvaSegnalibro(s Settings, sb Segnalibro) error {
	return scriviJSON(a.Risolvi(s.BookmarkFile), sb)
}

// NuovoID: 8 caratteri esadecimali, come uuid4().hex[:8] in Python.
func NuovoID() string {
	const hex = "0123456789abcdef"
	b := make([]byte, 8)
	for i := range b {
		b[i] = hex[rand.Intn(16)]
	}
	return string(b)
}
