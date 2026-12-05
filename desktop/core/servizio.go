package core

import (
	"fmt"
	"math"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Servizio riunisce configurazione ed estratti e fa i calcoli (equivale a FinanceService in Python).
type Servizio struct {
	Archivio  *Archivio
	Settings  Settings
	Categorie []Categoria
	Costi     []CostoFisso
	Oggi      func() time.Time // sostituibile nei test
	Telegram  Telegram         // nil se non configurato

	mu      sync.Mutex
	cache   map[string]voceCache
	logOnce sync.Once
	logCoda chan string
}

type voceCache struct {
	mod  time.Time
	dim  int64
	movs []Movimento
}

// NuovoServizio carica la configurazione dalla cartella dati.
func NuovoServizio(a *Archivio) (*Servizio, error) {
	s := &Servizio{Archivio: a, Oggi: time.Now, cache: map[string]voceCache{}}
	return s, s.Ricarica()
}

// Ricarica rilegge i file di configurazione (dopo una modifica fatta da fuori).
func (s *Servizio) Ricarica() error {
	var err error
	if s.Settings, err = s.Archivio.Settings(); err != nil {
		return err
	}
	if s.Categorie, err = s.Archivio.Categorie(); err != nil {
		return err
	}
	if s.Costi, err = s.Archivio.CostiFissi(); err != nil {
		return err
	}
	return nil
}

func (s *Servizio) OutputDir() string { return s.Archivio.Risolvi(s.Settings.OutputDir) }

// ------------------------------------------------------------------ lettura

func (s *Servizio) MesiDisponibili() []AnnoMese { return ElencoMesi(s.OutputDir()) }

// MovimentiMese: i movimenti del mese nell'ordine del file (riletto solo se è cambiato).
func (s *Servizio) MovimentiMese(am AnnoMese) []Movimento {
	path := FileMese(s.OutputDir(), am)
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	s.mu.Lock()
	c, ok := s.cache[path]
	s.mu.Unlock()
	if !ok || !c.mod.Equal(st.ModTime()) || c.dim != st.Size() {
		movs, err := LeggiMovimenti(path, s.Categorie)
		if err != nil {
			return nil
		}
		c = voceCache{st.ModTime(), st.Size(), movs}
		s.mu.Lock()
		s.cache[path] = c
		s.mu.Unlock()
	}
	return slices.Clone(c.movs)
}

func (s *Servizio) MovimentiPeriodo(d0, d1 time.Time) []Movimento {
	g0, g1 := Giorno(d0), Giorno(d1)
	var out []Movimento
	for _, am := range MesiTra(d0, d1) {
		for _, m := range s.MovimentiMese(am) {
			if g := Giorno(m.Data); !g.Before(g0) && !g.After(g1) {
				out = append(out, m)
			}
		}
	}
	return out
}

// ------------------------------------------------------------------ saldo

var formatiISO = []string{"2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02 15:04:05", "2006-01-02"}

// ParseISO legge le date ISO salvate nei JSON (come datetime.fromisoformat).
func ParseISO(v string) (time.Time, error) {
	for _, f := range formatiISO {
		if t, err := time.ParseInLocation(f, strings.TrimSpace(v), time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("data non valida: %q", v)
}

func ISOMinuti(t time.Time) string { return t.Format("2006-01-02T15:04") }

func (s *Servizio) DataSaldoIniziale() time.Time {
	t, err := ParseISO(s.Settings.SaldoInizialeData)
	if err != nil {
		return time.Date(1970, 1, 1, 0, 0, 0, 0, time.Local)
	}
	return t
}

// SaldoStimato: saldo iniziale + movimenti dopo la sua data fino a `finoA`; ok=false se finoA la precede.
func (s *Servizio) SaldoStimato(finoA time.Time) (float64, bool) {
	d0 := s.DataSaldoIniziale()
	if finoA.Before(d0) {
		return 0, false
	}
	saldo := s.Settings.SaldoIniziale
	for _, am := range MesiTra(d0, finoA) {
		for _, m := range s.MovimentiMese(am) {
			if m.Data.After(d0) && !m.Data.After(finoA) {
				saldo += m.Valore()
			}
		}
	}
	return saldo, true
}

// ------------------------------------------------------------------ confronti

func Totali(movs []Movimento) (spese, guadagni float64) {
	for _, m := range movs {
		if m.Tipo == Spesa {
			spese += m.Importo
		}
	}
	for _, m := range movs {
		if m.Tipo == Guadagno {
			guadagni += m.Importo
		}
	}
	return
}

type Confronto struct {
	Spese     float64 `json:"spese"`
	Guadagni  float64 `json:"guadagni"`
	Etichetta string  `json:"etichetta"`
}

// ConfrontoPrecedente: totali del mese prima (per il mese in corso, solo fino allo stesso giorno).
func (s *Servizio) ConfrontoPrecedente(am AnnoMese) *Confronto {
	oggi := s.Oggi()
	prec := am.Precedente()
	if !slices.Contains(s.MesiDisponibili(), prec) {
		return nil
	}
	movs := s.MovimentiMese(prec)
	nome := strings.ToLower(MESI[prec.Mese-1])
	etichetta := nome
	if am == (AnnoMese{oggi.Year(), int(oggi.Month())}) {
		movs = slices.DeleteFunc(movs, func(m Movimento) bool { return m.Data.Day() > oggi.Day() })
		etichetta = "stesso periodo di " + nome
	}
	sp, gu := Totali(movs)
	return &Confronto{sp, gu, etichetta}
}

// ------------------------------------------------------------------ budget

const TotaleSpese = "Totale spese"

type VoceBudget struct {
	Nome    string
	Base    float64
	Riporto float64
	Speso   float64
}

func (v VoceBudget) Budget() float64    { return Arrotonda(v.Base + v.Riporto) }
func (v VoceBudget) Rimanente() float64 { return Arrotonda(v.Budget() - v.Speso) }
func (v VoceBudget) Sforato() bool      { return v.Speso > v.Budget()+0.005 }
func (v VoceBudget) Perc() float64 {
	if b := v.Budget(); b > 0 {
		return v.Speso / b
	}
	if v.Speso > 0 {
		return 1
	}
	return 0
}

func spesePerVoce(movs []Movimento) map[string]float64 {
	out := map[string]float64{TotaleSpese: 0}
	for _, m := range movs {
		if m.Tipo == Spesa {
			out[m.Categoria] += m.Importo
			out[TotaleSpese] += m.Importo
		}
	}
	return out
}

func vociBudget(b Budget) MappaOrdine {
	var out MappaOrdine
	if b.Totale != 0 {
		out.Imposta(TotaleSpese, b.Totale)
	}
	for _, k := range b.Categorie.Chiavi {
		if v := b.Categorie.Valori[k]; v != 0 {
			out.Imposta(k, v)
		}
	}
	return out
}

func (s *Servizio) StatoBudget(b Budget, am AnnoMese) []VoceBudget {
	voci := vociBudget(b)
	speso := spesePerVoce(s.MovimentiMese(am))
	riporto := map[string]float64{}
	if b.RiportaAvanzo {
		mesi := slices.DeleteFunc(s.MesiDisponibili(), func(m AnnoMese) bool { return !m.Prima(am) })
		slices.Reverse(mesi) // dal più vecchio
		for _, m := range mesi {
			sp := spesePerVoce(s.MovimentiMese(m))
			for _, k := range voci.Chiavi {
				riporto[k] += voci.Valori[k] - sp[k]
			}
		}
	}
	var out []VoceBudget
	for _, k := range voci.Chiavi {
		out = append(out, VoceBudget{k, voci.Valori[k], Arrotonda(riporto[k]), Arrotonda(speso[k])})
	}
	return out
}

// ------------------------------------------------------------------ previsione

// DateStipendi: date degli stipendi negli ultimi `mesi` estratti fino a oggi, in ordine.
func (s *Servizio) DateStipendi(mesi int) []time.Time {
	oggi := Giorno(s.Oggi())
	corrente := AnnoMese{oggi.Year(), int(oggi.Month())}
	var out []time.Time
	n := 0
	for _, am := range s.MesiDisponibili() {
		if corrente.Prima(am) {
			continue
		}
		if n++; n > mesi {
			break
		}
		for _, m := range s.MovimentiMese(am) {
			if m.Tipo == Guadagno && m.Categoria == s.Settings.CategoriaStipendio && !Giorno(m.Data).After(oggi) {
				out = append(out, Giorno(m.Data))
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

// GiornoStipendio: (giorno, true se ricavato dall'ultimo stipendio registrato).
func (s *Servizio) GiornoStipendio(date []time.Time) (int, bool) {
	if s.Settings.GiornoStipendio != 0 {
		return s.Settings.GiornoStipendio, false
	}
	if date == nil {
		date = s.DateStipendi(3)
	}
	return GiornoStipendioAuto(date), true
}

// AggiornatoAl: giorno dell'ultimo export da Telegram (oggi se non noto).
func (s *Servizio) AggiornatoAl() time.Time {
	if sb, err := s.Archivio.Segnalibro(s.Settings); err == nil && sb.EsportatoIl != "" {
		if t, err := ParseISO(sb.EsportatoIl); err == nil {
			return Giorno(t)
		}
	}
	return Giorno(s.Oggi())
}

func (s *Servizio) Previsione() *Previsione {
	oggi := Giorno(s.Oggi())
	ds := s.DateStipendi(3)
	giorno, _ := s.GiornoStipendio(ds)
	inizio, fine := PeriodoStipendio(oggi, giorno, ds)
	var movs []Movimento
	for _, am := range MesiTra(inizio, fine) {
		movs = append(movs, s.MovimentiMese(am)...)
	}
	return Calcola(oggi, inizio, fine, movs, s.SaldoStimato, s.DataSaldoIniziale(), s.Costi, s.Categorie,
		s.AggiornatoAl(), s.Settings.ObiettivoRisparmio, s.Settings.SogliaStraordinaria)
}

// ------------------------------------------------------------------ revisione

func (s *Servizio) Checkpoints() []Checkpoint {
	c, _ := s.Archivio.Checkpoints()
	return c
}

// InizioRevisione: ultimo checkpoint, o la data del saldo iniziale.
func (s *Servizio) InizioRevisione() time.Time {
	if cps := s.Checkpoints(); len(cps) > 0 {
		if t, err := ParseISO(cps[len(cps)-1].Data); err == nil {
			return t
		}
	}
	return s.DataSaldoIniziale()
}

// MovimentiTra: movimenti con data in (dopo, finoA].
func (s *Servizio) MovimentiTra(dopo, finoA time.Time) []Movimento {
	return slices.DeleteFunc(s.MovimentiPeriodo(dopo, finoA), func(m Movimento) bool {
		return !m.Data.After(dopo) || m.Data.After(finoA)
	})
}

// Scostamento: quanto è cambiato il saldo al checkpoint da quando è stato validato.
func (s *Servizio) Scostamento(cp Checkpoint) *float64 {
	t, err := ParseISO(cp.Data)
	if err != nil {
		return nil
	}
	ora, ok := s.SaldoStimato(t)
	if !ok {
		return nil
	}
	v := Arrotonda(ora - cp.SaldoValidato())
	return &v
}

// ------------------------------------------------------------------ numeri

// Arrotonda a 2 decimali come round(x, 2) di Python (sul valore binario esatto, pari sui pareggi).
func Arrotonda(x float64) float64 { return ArrotondaN(x, 2) }

func ArrotondaN(x float64, n int) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', n, 64), 64)
	if v == 0 {
		return 0 // niente -0
	}
	return v
}

// Euro formatta in italiano: 1.234,56 € (con − per i negativi se `segno`).
func Euro(v float64, segno bool) string {
	s := strconv.FormatFloat(math.Abs(v), 'f', 2, 64)
	intera, dec := s[:len(s)-3], s[len(s)-2:]
	var b strings.Builder
	for i, c := range intera {
		if i > 0 && (len(intera)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	out := b.String() + "," + dec + " €"
	if segno && v < 0 {
		return "−" + out
	}
	return out
}
