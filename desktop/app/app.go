// Package app espone all'interfaccia (finestra Wails o server web locale) dati e azioni di core.
package app

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"FinanceTracker/chat"
	"FinanceTracker/core"
)

// Interfaccia: ciò che dipende da come l'app è mostrata (finestra nativa o browser).
type Interfaccia interface {
	// ScegliCartella apre la finestra di sistema per scegliere una cartella ("" se annullato).
	ScegliCartella(titolo, iniziale string) (string, error)
	// Emetti manda un evento al frontend (es. esito delle automazioni in chat).
	Emetti(evento string, dati any)
	// Esci chiude il programma (dopo un aggiornamento, per riaprire la versione nuova).
	Esci()
}

// ErrNonDisponibile: azione che richiede la finestra nativa (nel browser non c'è).
var ErrNonDisponibile = errors.New("non disponibile nella versione web")

// App: ogni metodo esportato è chiamabile dal frontend.
// Ogni metodo che modifica i file tiene il lock: le scritture non si sovrappongono mai.
type App struct {
	ui     Interfaccia
	blocco *os.File

	mu     sync.Mutex
	svc    *core.Servizio
	tg     *chat.Client
	err    error
	primo  bool
	ant    *core.AnteprimaExport
	banca  *core.Tabella
	conf   *core.EsitoConfronto
	autoMu sync.Mutex
}

func Nuova(ui Interfaccia) *App { return &App{ui: ui} }

// Avvia legge i dati e fa partire backup e automazioni (funzione, non metodo: non va esposta al frontend).
func Avvia(a *App) {
	pulisciVecchio()
	// finestra e versione browser usano gli stessi dati: una sola copia aperta alla volta
	if a.blocco, a.err = bloccaDati(core.HomeDir()); a.err != nil {
		return
	}
	arch := core.NuovoArchivio(core.HomeDir())
	a.primo = arch.PrimoAvvio()
	a.svc, a.err = core.NuovoServizio(arch)
	if a.err != nil {
		return
	}
	a.tg = chat.Nuovo(arch.Home, a.svc.Settings)
	if a.tg.Configurato() {
		a.svc.Telegram = a.tg
	}
	if !a.primo {
		go arch.BackupGiornaliero(a.svc.Settings, time.Now())
	}
	go a.cicloAutomazioni()
}

// Errore: il problema all'avvio, se c'è (es. ErrGiaAperto).
func Errore(a *App) error { return a.err }

// Chiudi chiude il collegamento con Telegram e libera i dati.
func Chiudi(a *App) {
	if a.blocco != nil {
		defer a.blocco.Close()
		a.blocco = nil
	}
	if a.tg != nil {
		a.tg.Chiudi()
	}
}

// blocca: lock + controllo dell'errore di avvio.
func (a *App) blocca() (func(), error) {
	a.mu.Lock()
	if a.err != nil {
		a.mu.Unlock()
		return func() {}, a.err
	}
	return a.mu.Unlock, nil
}

// ------------------------------------------------------------------ lettura

type Info struct {
	Cartella   string `json:"cartella"`
	Estratti   string `json:"estratti"`
	PrimoAvvio bool   `json:"primo_avvio"`
	Versione   string `json:"versione"`
}

func (a *App) Info() Info {
	i := Info{Cartella: core.HomeDir(), PrimoAvvio: a.primo, Versione: Versione}
	if a.svc != nil {
		i.Estratti = a.svc.OutputDir()
	}
	return i
}

// Dati: tutto ciò che l'interfaccia mostra, ricalcolato dai file (Excel e JSON).
func (a *App) Dati() (*core.Dati, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return nil, err
	}
	if err := a.svc.Ricarica(); err != nil {
		return nil, err
	}
	return a.svc.Fotografia()
}

// SaldoAl: saldo stimato a un istante ("YYYY-MM-DDTHH:MM"), per la finestra di revisione.
func (a *App) SaldoAl(quando string) (*float64, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return nil, err
	}
	t, err := core.ParseISO(quando)
	if err != nil {
		return nil, err
	}
	v, ok := a.svc.SaldoStimato(t)
	if !ok {
		return nil, nil
	}
	v = core.Arrotonda(v)
	return &v, nil
}

// MedieBudget: spesa media per voce negli ultimi 3 mesi chiusi (riferimento per impostare il budget).
func (a *App) MedieBudget() (map[string]any, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return nil, err
	}
	oggi := time.Now()
	corrente := core.AnnoMese{Anno: oggi.Year(), Mese: int(oggi.Month())}
	var chiusi []core.AnnoMese
	for _, am := range a.svc.MesiDisponibili() {
		if am.Prima(corrente) && len(chiusi) < 3 {
			chiusi = append(chiusi, am)
		}
	}
	medie := map[string]float64{}
	for _, am := range chiusi {
		for _, m := range a.svc.MovimentiMese(am) {
			if m.Tipo == core.Spesa {
				medie[m.Categoria] += m.Importo / float64(len(chiusi))
				medie[core.TotaleSpese] += m.Importo / float64(len(chiusi))
			}
		}
	}
	for k, v := range medie {
		medie[k] = core.Arrotonda(v)
	}
	return map[string]any{"medie": medie, "mesi": len(chiusi)}, nil
}

// ------------------------------------------------------------------ movimenti

type MovimentoIn struct {
	Data      string  `json:"data"` // "YYYY-MM-DDTHH:MM"
	Categoria string  `json:"categoria"`
	Importo   float64 `json:"importo"`
	Note      string  `json:"note"`
}

func (a *App) movimento(m MovimentoIn) (core.Movimento, error) {
	t, err := core.ParseISO(m.Data)
	if err != nil {
		return core.Movimento{}, err
	}
	if m.Categoria == "" {
		return core.Movimento{}, errors.New("scegli una categoria")
	}
	if !(m.Importo > 0) || math.IsInf(m.Importo, 0) {
		return core.Movimento{}, errors.New("l'importo deve essere maggiore di zero")
	}
	tipo := core.Spesa
	for _, c := range a.svc.Categorie {
		if c.Nome == m.Categoria {
			tipo = c.Tipo
		}
	}
	return core.Movimento{Data: t, Tipo: tipo, Categoria: m.Categoria, Importo: core.Arrotonda(m.Importo),
		Note: strings.TrimSpace(m.Note), Fonte: core.FonteManuale}, nil
}

func meseDa(chiave string) (core.AnnoMese, error) {
	var am core.AnnoMese
	if _, err := fmt.Sscanf(chiave, "%d-%d", &am.Anno, &am.Mese); err != nil || am.Mese < 1 || am.Mese > 12 {
		return am, fmt.Errorf("mese non valido: %q", chiave)
	}
	return am, nil
}

func (a *App) AggiungiMovimento(in MovimentoIn) (string, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return "", err
	}
	m, err := a.movimento(in)
	if err != nil {
		return "", err
	}
	if _, err := a.svc.AggiungiManuale(m); err != nil {
		return "", err
	}
	a.dopoModifica()
	return m.Mese().Chiave(), nil
}

func (a *App) ModificaMovimento(mese, rif string, in MovimentoIn) (string, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return "", err
	}
	am, err := meseDa(mese)
	if err != nil {
		return "", err
	}
	nuovo, err := a.movimento(in)
	if err != nil {
		return "", err
	}
	vecchio := core.Movimento{Rif: rif, Data: core.GiornoNelMese(am, 1)}
	for _, m := range a.svc.MovimentiMese(am) {
		if m.Rif == rif {
			vecchio = m
		}
	}
	nuovo.Fonte = vecchio.Fonte
	if err := a.svc.ModificaMovimento(vecchio, nuovo); err != nil {
		return "", err
	}
	a.dopoModifica()
	return nuovo.Mese().Chiave(), nil
}

func (a *App) EliminaMovimento(mese, rif string) error {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return err
	}
	am, err := meseDa(mese)
	if err != nil {
		return err
	}
	if err := a.svc.EliminaMovimento(am, rif); err != nil {
		return err
	}
	a.dopoModifica()
	return nil
}

func (a *App) ApplicaCostiFissi(mese string) (int, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return 0, err
	}
	am, err := meseDa(mese)
	if err != nil {
		return 0, err
	}
	n, err := a.svc.ApplicaCostiFissiMese(am)
	if err == nil && n > 0 {
		a.dopoModifica()
	}
	return n, err
}

// ------------------------------------------------------------------ revisione

func (a *App) CreaCheckpoint(quando string, saldoReale float64, contabilizza bool, note string) (core.Checkpoint, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return core.Checkpoint{}, err
	}
	t, err := core.ParseISO(quando)
	if err != nil {
		return core.Checkpoint{}, err
	}
	if t.After(time.Now()) {
		return core.Checkpoint{}, errors.New("la revisione non può essere nel futuro")
	}
	cp, err := a.svc.CreaCheckpoint(t, saldoReale, contabilizza, note)
	if err == nil {
		a.dopoModifica()
	}
	return cp, err
}

func (a *App) EliminaCheckpoint(id string, eliminaRettifica bool) error {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return err
	}
	if err := a.svc.EliminaCheckpoint(id, eliminaRettifica); err != nil {
		return err
	}
	a.dopoModifica()
	return nil
}

// ------------------------------------------------------------------ configurazione

func (a *App) SalvaBudget(b core.Budget) error {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return err
	}
	if err := a.svc.Archivio.SalvaBudget(b); err != nil {
		return err
	}
	a.dopoModifica()
	return nil
}

func (a *App) SalvaCategorie(c []core.Categoria, rinomina map[string]string) error {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return err
	}
	visti := map[string]bool{}
	for i := range c {
		c[i].Nome = strings.TrimSpace(c[i].Nome)
		if c[i].Nome == "" {
			return errors.New("ogni categoria deve avere un nome")
		}
		if visti[strings.ToLower(c[i].Nome)] {
			return fmt.Errorf("la categoria «%s» compare due volte", c[i].Nome)
		}
		visti[strings.ToLower(c[i].Nome)] = true
		if c[i].Tipo != core.Guadagno {
			c[i].Tipo = core.Spesa
		}
		if c[i].Alias == nil {
			c[i].Alias = []string{}
		}
	}
	for k, v := range rinomina {
		if k == v {
			delete(rinomina, k)
		}
	}
	return a.svc.SalvaCategorie(c, rinomina)
}

func (a *App) SalvaCostiFissi(c []core.CostoFisso) error {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return err
	}
	for _, x := range c {
		if strings.TrimSpace(x.Descrizione) == "" || x.Categoria == "" || x.Importo <= 0 || x.Giorno < 1 || x.Giorno > 31 {
			return fmt.Errorf("controlla il costo fisso «%s»: servono descrizione, categoria, importo e giorno (1-31)", x.Descrizione)
		}
	}
	if c == nil {
		c = []core.CostoFisso{}
	}
	return a.svc.SalvaCostiFissi(c)
}

// Impostazioni modificabili dall'interfaccia (le credenziali Telegram hanno metodi a parte).
type ImpostazioniIn struct {
	SaldoIniziale             float64 `json:"saldo_iniziale"`
	SaldoInizialeData         string  `json:"saldo_iniziale_data"`
	OutputDir                 string  `json:"output_dir"`
	SegnaEsportati            bool    `json:"segna_esportati"`
	LogInChat                 bool    `json:"log_in_chat"`
	ComandiChat               bool    `json:"comandi_chat"`
	ReportMensile             bool    `json:"report_mensile"`
	PromemoriaRevisioneGiorni int     `json:"promemoria_revisione_giorni"`
	GiornoStipendio           int     `json:"giorno_stipendio"`
	CategoriaStipendio        string  `json:"categoria_stipendio"`
	ObiettivoRisparmio        float64 `json:"obiettivo_risparmio"`
	SogliaStraordinaria       float64 `json:"soglia_straordinaria"`
}

func (a *App) applica(in ImpostazioniIn) error {
	s := a.svc.Settings
	if _, err := core.ParseISO(in.SaldoInizialeData); err != nil {
		return errors.New("data del saldo iniziale non valida")
	}
	if in.GiornoStipendio < 0 || in.GiornoStipendio > 31 {
		return errors.New("il giorno dello stipendio va da 1 a 31 (0 = automatico)")
	}
	s.SaldoIniziale, s.SaldoInizialeData = core.Arrotonda(in.SaldoIniziale), in.SaldoInizialeData
	if strings.TrimSpace(in.OutputDir) != "" {
		s.OutputDir = strings.TrimSpace(in.OutputDir)
	}
	s.SegnaEsportati, s.LogInChat, s.ComandiChat, s.ReportMensile = in.SegnaEsportati, in.LogInChat, in.ComandiChat, in.ReportMensile
	s.PromemoriaRevisioneGiorni, s.GiornoStipendio = max(in.PromemoriaRevisioneGiorni, 0), in.GiornoStipendio
	s.CategoriaStipendio, s.ObiettivoRisparmio, s.SogliaStraordinaria = in.CategoriaStipendio, max(in.ObiettivoRisparmio, 0), max(in.SogliaStraordinaria, 0)
	if err := a.svc.SalvaSettings(s); err != nil {
		return err
	}
	a.tg.Aggiorna(s)
	return nil
}

func (a *App) SalvaImpostazioni(in ImpostazioniIn) error {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return err
	}
	if err := a.applica(in); err != nil {
		return err
	}
	a.dopoModifica()
	return nil
}

// ScegliCartellaEstratti apre la finestra di sistema per scegliere dove salvare gli estratti.
func (a *App) ScegliCartellaEstratti() (string, error) {
	return a.ui.ScegliCartella("Cartella degli estratti conto", a.svc.OutputDir())
}

// ConfigurazioneIniziale: salva le scelte del primo avvio.
type ConfigurazioneIniziale struct {
	Impostazioni ImpostazioniIn    `json:"impostazioni"`
	Categorie    []core.Categoria  `json:"categorie"`
	CostiFissi   []core.CostoFisso `json:"costi_fissi"`
	Budget       core.Budget       `json:"budget"`
}

func (a *App) CompletaConfigurazione(c ConfigurazioneIniziale) error {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return err
	}
	if len(c.Categorie) > 0 {
		if err := a.svc.SalvaCategorie(c.Categorie, nil); err != nil {
			return err
		}
	} else if err := a.svc.Archivio.SalvaCategorie(a.svc.Categorie); err != nil {
		return err
	}
	if c.CostiFissi == nil {
		c.CostiFissi = []core.CostoFisso{}
	}
	if err := a.svc.SalvaCostiFissi(c.CostiFissi); err != nil {
		return err
	}
	if err := a.svc.Archivio.SalvaBudget(c.Budget); err != nil {
		return err
	}
	if err := a.applica(c.Impostazioni); err != nil {
		return err
	}
	a.primo = false
	return nil
}

// ------------------------------------------------------------------ Telegram

func (a *App) TelegramStato() chat.Stato {
	if a.tg == nil {
		return chat.Stato{}
	}
	return a.tg.Stato()
}

// SalvaCredenzialiTelegram: api_id e api_hash dell'app creata su my.telegram.org.
func (a *App) SalvaCredenzialiTelegram(apiID string, apiHash string) error {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return err
	}
	id, err := strconv.ParseInt(strings.TrimSpace(apiID), 10, 64)
	apiHash = strings.TrimSpace(apiHash)
	if err != nil || id <= 0 || len(apiHash) < 16 {
		return errors.New("api_id deve essere un numero e api_hash una sequenza di 32 caratteri (li trovi su my.telegram.org)")
	}
	s := a.svc.Settings
	s.ApiID, s.ApiHash = id, apiHash
	if err := a.svc.SalvaSettings(s); err != nil {
		return err
	}
	a.tg.Aggiorna(s)
	a.svc.Telegram = a.tg
	return nil
}

func (a *App) TelegramInviaCodice(telefono string) error {
	return a.tg.InviaCodice(strings.ReplaceAll(telefono, " ", ""))
}
func (a *App) TelegramAccedi(codice string) (bool, error) { return a.tg.Accedi(codice) }
func (a *App) TelegramPassword(pw string) error           { return a.tg.Password(pw) }
func (a *App) TelegramElencoChat() ([]chat.Chat, error)   { return a.tg.ElencoChat() }

func (a *App) TelegramScegliChat(id int64) error {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return err
	}
	s := a.svc.Settings
	if s.Channel != id {
		s.Channel = id
		// nuova chat: il segnalibro e i comandi ripartono da zero
		if err := a.svc.Archivio.SalvaSegnalibro(s, core.Segnalibro{}); err != nil {
			return err
		}
		st, _ := a.svc.Archivio.Stato()
		st.ComandiUltimoID = 0
		a.svc.Archivio.SalvaStato(st)
	}
	if err := a.svc.SalvaSettings(s); err != nil {
		return err
	}
	a.tg.Aggiorna(s)
	return nil
}

func (a *App) TelegramEsci() error { return a.tg.Esci() }

// ------------------------------------------------------------------ export

type MessaggioJSON struct {
	ID               int64   `json:"id"`
	Data             string  `json:"data"`
	Testo            string  `json:"testo"`
	CategoriaScritta string  `json:"categoria_scritta"`
	Importo          float64 `json:"importo"`
	Note             string  `json:"note"`
	Categoria        string  `json:"categoria"`
	Errore           string  `json:"errore"`
}

type AnteprimaJSON struct {
	DaCapo      bool                 `json:"da_capo"`
	Validi      []MessaggioJSON      `json:"validi"`
	DaMappare   []MessaggioJSON      `json:"da_mappare"`
	Invalidi    []MessaggioJSON      `json:"invalidi"`
	GiaPresenti int                  `json:"gia_presenti"`
	CostiFissi  []core.MovimentoJSON `json:"costi_fissi"`
}

func msgJSON(ps []core.MessaggioParsato) []MessaggioJSON {
	out := []MessaggioJSON{}
	for _, p := range ps {
		m := MessaggioJSON{p.MsgID, core.ISOMinuti(p.Data), p.Testo, p.CategoriaScritta, p.Importo, p.Note, "", p.Errore}
		if p.Categoria != nil {
			m.Categoria = p.Categoria.Nome
		}
		out = append(out, m)
	}
	return out
}

// PreparaExport legge i messaggi nuovi (o tutta la chat se daCapo) senza salvare nulla.
func (a *App) PreparaExport(daCapo bool) (*AnteprimaJSON, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return nil, err
	}
	ant, err := a.svc.PreparaExport(daCapo)
	if err != nil {
		return nil, err
	}
	a.ant = ant
	costi := []core.MovimentoJSON{}
	for _, m := range ant.CostiFissi {
		costi = append(costi, core.MovimentoJSON{Rif: m.Rif, Data: core.ISOMinuti(m.Data), Tipo: m.Tipo,
			Categoria: m.Categoria, Importo: m.Importo, Note: m.Note, Fonte: m.Fonte})
	}
	return &AnteprimaJSON{ant.DaCapo, msgJSON(ant.Validi), msgJSON(ant.DaMappare), msgJSON(ant.Invalidi), ant.GiaPresenti, costi}, nil
}

type EsitoExportJSON struct {
	Mesi     []string `json:"mesi"`
	Aggiunti int      `json:"aggiunti"`
	Segnati  int      `json:"segnati"`
	Avviso   string   `json:"avviso"`
}

// ConfermaExport salva l'anteprima; `mappatura`: id messaggio (come testo) -> categoria.
func (a *App) ConfermaExport(mappatura map[string]string) (*EsitoExportJSON, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return nil, err
	}
	if a.ant == nil {
		return nil, errors.New("nessun export in corso")
	}
	m := map[int64]string{}
	for k, v := range mappatura {
		if id, err := strconv.ParseInt(k, 10, 64); err == nil && v != "" {
			m[id] = v
		}
	}
	es, err := a.svc.ConfermaExport(a.ant, m)
	a.ant = nil
	out := &EsitoExportJSON{Aggiunti: es.Aggiunti, Segnati: es.Segnati, Avviso: es.Avviso, Mesi: []string{}}
	for _, am := range es.Mesi {
		out.Mesi = append(out.Mesi, am.Chiave())
	}
	if err == nil {
		a.dopoModifica()
	}
	return out, err
}

// ------------------------------------------------------------------ banca

type FileBanca struct {
	Nome      string         `json:"nome"`
	Header    []string       `json:"header"`
	Anteprima [][]string     `json:"anteprima"`
	Righe     int            `json:"righe"`
	Mappatura core.Mappatura `json:"mappatura"`
}

// CaricaFileBanca legge il file dell'estratto conto della banca (contenuto mandato dall'interfaccia)
// e propone la lettura delle colonne.
func (a *App) CaricaFileBanca(nome string, contenuto []byte) (*FileBanca, error) {
	if len(contenuto) == 0 {
		return nil, errors.New("il file è vuoto")
	}
	if len(contenuto) > 20<<20 {
		return nil, errors.New("il file è troppo grande (più di 20 MB): è davvero l'estratto della banca?")
	}
	// LeggiTabella riconosce il formato dall'estensione: copia temporanea con lo stesso nome
	dir, err := os.MkdirTemp("", "financetracker-banca")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	// del nome conta solo l'estensione (il formato): il resto arriva dall'interfaccia e non si usa
	ext := strings.ToLower(filepath.Ext(nome))
	if len(ext) < 2 || len(ext) > 6 || strings.ContainsAny(ext, `/\:`) {
		ext = ".csv"
	}
	path := filepath.Join(dir, "estratto"+ext)
	if err := os.WriteFile(path, contenuto, 0o600); err != nil {
		return nil, err
	}
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return nil, err
	}
	t, err := core.LeggiTabella(path)
	if err != nil {
		return nil, err
	}
	a.banca = t
	fb := &FileBanca{Nome: filepath.Base(nome), Header: t.Header, Righe: len(t.Righe), Mappatura: a.svc.Archivio.IndovinaMappatura(t.Header)}
	for i, r := range t.Righe {
		if i == 8 {
			break
		}
		var riga []string
		for _, c := range r {
			if c.Numero != nil && c.Testo == "" {
				riga = append(riga, strconv.FormatFloat(*c.Numero, 'f', -1, 64))
			} else {
				riga = append(riga, c.Testo)
			}
		}
		fb.Anteprima = append(fb.Anteprima, riga)
	}
	return fb, nil
}

type BancaJSON struct {
	Rif         string  `json:"rif"`
	Data        string  `json:"data"`
	Importo     float64 `json:"importo"`
	Descrizione string  `json:"descrizione"`
	Categoria   string  `json:"categoria"` // proposta
}

type AbbinatoJSON struct {
	Banca      BancaJSON          `json:"banca"`
	Registrato core.MovimentoJSON `json:"registrato"`
}

type ConfrontoJSON struct {
	Inizio         string               `json:"inizio"`
	Fine           string               `json:"fine"`
	Scartate       int                  `json:"scartate"`
	Tolleranza     int                  `json:"tolleranza"`
	Abbinati       []AbbinatoJSON       `json:"abbinati"`
	SoloBanca      []BancaJSON          `json:"solo_banca"`
	SoloRegistrati []core.MovimentoJSON `json:"solo_registrati"`
	Ignorati       []BancaJSON          `json:"ignorati"`
}

func (a *App) bancaJSON(m core.MovimentoBanca) BancaJSON {
	return BancaJSON{m.Rif(), m.Data.Format("2006-01-02"), m.Importo, m.Descrizione, core.IndovinaCategoria(m, a.svc.Categorie)}
}

func movJSON(m core.Movimento) core.MovimentoJSON {
	return core.MovimentoJSON{Rif: m.Rif, Data: core.ISOMinuti(m.Data), Tipo: m.Tipo, Categoria: m.Categoria,
		Importo: m.Importo, Note: m.Note, Fonte: m.Fonte}
}

// ConfrontaBanca converte il file con la mappatura scelta (e la ricorda) e lo confronta con i registrati.
func (a *App) ConfrontaBanca(m core.Mappatura) (*ConfrontoJSON, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return nil, err
	}
	if a.banca == nil {
		return nil, errors.New("apri prima il file della banca")
	}
	if !m.Completa() {
		return nil, errors.New("indica almeno la colonna della data e quella dell'importo (o entrate e uscite)")
	}
	movs, scartate := core.Converti(a.banca, m)
	if len(movs) == 0 {
		return nil, errors.New("nessun movimento valido con queste colonne: controlla data e importo")
	}
	a.svc.Archivio.RicordaMappatura(a.banca.Header, m)
	d0, d1 := movs[0].Data, movs[0].Data
	for _, x := range movs {
		if x.Data.Before(d0) {
			d0 = x.Data
		}
		if x.Data.After(d1) {
			d1 = x.Data
		}
	}
	reg := a.svc.MovimentiPeriodo(d0.AddDate(0, 0, -core.TolleranzaGiorni), d1)
	es, err := core.Confronta(movs, reg, core.TolleranzaGiorni)
	if err != nil {
		return nil, err
	}
	a.conf = es
	out := &ConfrontoJSON{Inizio: es.Inizio.Format("2006-01-02"), Fine: es.Fine.Format("2006-01-02"), Scartate: scartate,
		Tolleranza: core.TolleranzaGiorni, Abbinati: []AbbinatoJSON{}, SoloBanca: []BancaJSON{},
		SoloRegistrati: []core.MovimentoJSON{}, Ignorati: []BancaJSON{}}
	for _, x := range es.Abbinati {
		out.Abbinati = append(out.Abbinati, AbbinatoJSON{a.bancaJSON(x.Banca), movJSON(x.Registrato)})
	}
	for _, x := range es.SoloBanca {
		out.SoloBanca = append(out.SoloBanca, a.bancaJSON(x))
	}
	for _, x := range es.SoloRegistrati {
		out.SoloRegistrati = append(out.SoloRegistrati, movJSON(x))
	}
	for _, x := range es.Ignorati {
		out.Ignorati = append(out.Ignorati, a.bancaJSON(x))
	}
	return out, nil
}

type DaBanca struct {
	Rif       string `json:"rif"`
	Categoria string `json:"categoria"`
	Note      string `json:"note"`
}

// AggiungiDaBanca registra i movimenti bancari scelti (alle 12:00 del giorno, fonte "Banca").
func (a *App) AggiungiDaBanca(scelti []DaBanca) (int, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return 0, err
	}
	if a.conf == nil {
		return 0, errors.New("nessun confronto in corso")
	}
	cats := map[string]core.Categoria{}
	for _, c := range a.svc.Categorie {
		cats[c.Nome] = c
	}
	per := map[string]core.MovimentoBanca{}
	for _, m := range a.conf.SoloBanca {
		per[m.Rif()] = m
	}
	var nuovi []core.Movimento
	for _, s := range scelti {
		mb, ok := per[s.Rif]
		c, okC := cats[s.Categoria]
		if !ok || !okC {
			return 0, fmt.Errorf("scegli una categoria valida per ogni movimento da aggiungere")
		}
		d := mb.Data
		nuovi = append(nuovi, core.Movimento{Data: time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, time.Local),
			Tipo: c.Tipo, Categoria: c.Nome, Importo: math.Abs(mb.Importo), Note: strings.TrimSpace(s.Note), Fonte: "Banca", Rif: mb.Rif()})
	}
	if len(nuovi) == 0 {
		return 0, nil
	}
	_, n, err := a.svc.AggiungiDaBanca(nuovi)
	if err == nil {
		a.conf = nil
		a.dopoModifica()
	}
	return n, err
}

// ------------------------------------------------------------------ automazioni in chat

type EsitoAutomazioni struct {
	Quando  string   `json:"quando"`
	Inviati []string `json:"inviati"`
	Errore  string   `json:"errore"`
}

// dopoModifica: le automazioni (es. avvisi di budget) girano poco dopo ogni modifica.
func (a *App) dopoModifica() {
	go func() {
		time.Sleep(1500 * time.Millisecond)
		a.EseguiAutomazioni()
	}()
}

func (a *App) cicloAutomazioni() {
	time.Sleep(5 * time.Second)
	for {
		a.EseguiAutomazioni()
		time.Sleep(5 * time.Minute)
	}
}

// EseguiAutomazioni: comandi in chat, report, promemoria, avvisi (in background: si salta se è già in corso).
func (a *App) EseguiAutomazioni() *EsitoAutomazioni {
	if a.svc == nil || a.primo || !a.autoMu.TryLock() {
		return nil
	}
	defer a.autoMu.Unlock()
	a.mu.Lock()
	tg := a.svc.Telegram
	a.mu.Unlock()
	if tg == nil || a.svc.Settings.Channel == 0 {
		return nil
	}
	// senza il lock principale: la rete può essere lenta e l'interfaccia non deve aspettare
	// (le automazioni leggono i dati e scrivono solo stato.json)
	inviati, err := core.Automazioni{S: a.svc}.Esegui(time.Now())
	es := &EsitoAutomazioni{Quando: core.ISOMinuti(time.Now()), Inviati: inviati}
	if es.Inviati == nil {
		es.Inviati = []string{}
	}
	if err != nil {
		es.Errore = err.Error()
	}
	if a.ui != nil {
		a.ui.Emetti("automazioni", es)
	}
	return es
}

// InviaReport manda subito in chat il report completo del mese.
func (a *App) InviaReport(mese string) error {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return err
	}
	am, err := meseDa(mese)
	if err != nil {
		return err
	}
	if a.svc.Telegram == nil {
		return core.ErrTelegramNonConfigurato
	}
	return a.svc.Telegram.Invia(core.PrefissoLog + " " + core.Automazioni{S: a.svc}.TestoMese(am, true, time.Now()))
}

// ------------------------------------------------------------------ file

// apri mostra un file o una cartella con il programma predefinito del sistema.
func apri(path string) error {
	switch goruntime.GOOS {
	case "windows":
		return exec.Command("explorer", path).Start()
	case "darwin":
		return exec.Command("open", path).Start()
	default:
		return exec.Command("xdg-open", path).Start()
	}
}

func (a *App) ApriExcel(mese string) error {
	am, err := meseDa(mese)
	if err != nil {
		return err
	}
	p := core.FileMese(a.svc.OutputDir(), am)
	if _, err := os.Stat(p); err != nil {
		return errors.New("l'estratto di questo mese non esiste ancora")
	}
	return apri(p)
}

func (a *App) ApriCartellaEstratti() error {
	os.MkdirAll(a.svc.OutputDir(), 0o700)
	return apri(a.svc.OutputDir())
}

func (a *App) ApriCartellaDati() error { return apri(core.HomeDir()) }
