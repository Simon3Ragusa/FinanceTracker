package core

import (
	"fmt"
	"slices"
	"sort"
	"time"
)

// Previsione di spesa da stipendio a stipendio (vedi previsione.py): quanto posso spendere al giorno
// fino al prossimo stipendio, e con quanto ci arrivo al ritmo attuale.

const (
	AnticipoStipendio = 7 // uno stipendio fino a 7 giorni prima del previsto apre il nuovo periodo
	PochiGiorni       = 5 // sotto questa soglia la media giornaliera è poco affidabile
)

// giorni di calendario da d0 a d1 (in UTC per non risentire dell'ora legale).
func giorni(d0, d1 time.Time) int {
	a := time.Date(d0.Year(), d0.Month(), d0.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(d1.Year(), d1.Month(), d1.Day(), 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}

func amDi(t time.Time) AnnoMese { return AnnoMese{t.Year(), int(t.Month())} }

// StipendioNominale: (ultimo giorno di stipendio ≤ oggi, prossimo > oggi).
func StipendioNominale(oggi time.Time, giorno int) (time.Time, time.Time) {
	questo := GiornoNelMese(amDi(oggi), giorno)
	if !questo.After(oggi) {
		return questo, GiornoNelMese(amDi(oggi).Dopo(), giorno)
	}
	return GiornoNelMese(amDi(oggi).Precedente(), giorno), questo
}

// PeriodoStipendio: periodo [inizio, fine) da stipendio a stipendio che contiene oggi.
func PeriodoStipendio(oggi time.Time, giorno int, dateStipendi []time.Time) (time.Time, time.Time) {
	inizio, fine := StipendioNominale(oggi, giorno)
	var anticipati, arrivati []time.Time
	for _, d := range dateStipendi {
		if !d.Before(fine.AddDate(0, 0, -AnticipoStipendio)) && !d.After(oggi) {
			anticipati = append(anticipati, d)
		}
	}
	if len(anticipati) > 0 {
		return slices.MinFunc(anticipati, time.Time.Compare), GiornoNelMese(amDi(fine).Dopo(), giorno)
	}
	for _, d := range dateStipendi {
		if !d.Before(inizio.AddDate(0, 0, -AnticipoStipendio)) && !d.After(inizio) {
			arrivati = append(arrivati, d)
		}
	}
	if len(arrivati) > 0 {
		inizio = slices.MinFunc(arrivati, time.Time.Compare)
	}
	return inizio, fine
}

func tipiCategorie(categorie []Categoria) map[string]string {
	t := map[string]string{}
	for _, c := range categorie {
		t[c.Nome] = c.Tipo
	}
	return t
}

func tipoDi(tipi map[string]string, cat string) string {
	if t, ok := tipi[cat]; ok {
		return t
	}
	return Spesa
}

// FissiDaRegistrare: costi (ed entrate) fissi con data in [inizio, fine) non ancora registrati.
func FissiDaRegistrare(costi []CostoFisso, inizio, fine time.Time, rifEsistenti map[string]bool,
	categorie []Categoria) []Movimento {
	tipi := tipiCategorie(categorie)
	var out []Movimento
	for _, am := range MesiTra(inizio, fine) {
		for _, cf := range costi {
			if !cf.ValePer(am) {
				continue
			}
			d := GiornoNelMese(am, cf.Giorno)
			rif := fmt.Sprintf("FIX-%s-%04d%02d", cf.ID, am.Anno, am.Mese)
			if !d.Before(inizio) && d.Before(fine) && !rifEsistenti[rif] {
				out = append(out, Movimento{d, tipoDi(tipi, cf.Categoria), cf.Categoria, cf.Importo,
					cf.Descrizione, FonteFisso, rif})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Data.Before(out[j].Data) })
	return out
}

type Punto struct {
	Giorno time.Time
	Valore float64
}

type Previsione struct {
	Oggi, Inizio, Fine  time.Time
	AggiornatoAl        time.Time
	SaldoOggi           float64
	SaldoPrimaStipendio *float64
	ObiettivoRisparmio  float64
	FissiFuturi         []Movimento
	SpeseVariabili      float64
	Straordinarie       []Movimento
	SpeseTotali         float64
	Entrate             float64
	Serie               []Punto
}

func (p *Previsione) GiorniPeriodo() int   { return giorni(p.Inizio, p.Fine) }
func (p *Previsione) GiorniRimanenti() int { return max(giorni(p.Oggi, p.Fine), 1) }
func (p *Previsione) GiorniConDati() int   { return max(giorni(p.Inizio, p.AggiornatoAl)+1, 1) }
func (p *Previsione) DatiIndietro() int    { return max(giorni(p.AggiornatoAl, p.Oggi), 0) }

func (p *Previsione) Target() float64 {
	base := 0.0
	if p.SaldoPrimaStipendio != nil {
		base = *p.SaldoPrimaStipendio
	}
	return Arrotonda(base + p.ObiettivoRisparmio)
}

func (p *Previsione) FissiNetto() float64 {
	t := 0.0
	for _, m := range p.FissiFuturi {
		t += -m.Valore()
	}
	return Arrotonda(t)
}

func (p *Previsione) Disponibile() float64 {
	return Arrotonda(p.SaldoOggi - p.FissiNetto() - p.Target())
}
func (p *Previsione) AlGiorno() float64 {
	return Arrotonda(p.Disponibile() / float64(p.GiorniRimanenti()))
}
func (p *Previsione) AlGiornoLimite() float64 {
	return Arrotonda((p.SaldoOggi - p.FissiNetto()) / float64(p.GiorniRimanenti()))
}
func (p *Previsione) MediaGiornaliera() float64 {
	return Arrotonda(p.SpeseVariabili / float64(p.GiorniConDati()))
}
func (p *Previsione) GiorniDaProiettare() int { return max(giorni(p.AggiornatoAl, p.Fine)-1, 0) }
func (p *Previsione) SaldoPrevisto() float64 {
	return Arrotonda(p.SaldoOggi - p.FissiNetto() - p.MediaGiornaliera()*float64(p.GiorniDaProiettare()))
}
func (p *Previsione) RisparmioPrevisto() *float64 {
	if p.SaldoPrimaStipendio == nil {
		return nil
	}
	v := Arrotonda(p.SaldoPrevisto() - *p.SaldoPrimaStipendio)
	return &v
}
func (p *Previsione) Margine() float64 { return Arrotonda(p.SaldoPrevisto() - p.Target()) }
func (p *Previsione) PochiDati() bool  { return p.GiorniConDati() < PochiGiorni }

// Proiezione: saldo previsto a fine giornata da AggiornatoAl al giorno prima dello stipendio.
func (p *Previsione) Proiezione() []Punto {
	saldo := p.SaldoOggi
	agg := Giorno(p.AggiornatoAl)
	somma := 0.0
	for _, m := range p.FissiFuturi {
		if !Giorno(m.Data).After(agg) {
			somma += m.Valore()
		}
	}
	saldo += somma
	out := []Punto{{agg, Arrotonda(saldo)}}
	media := p.MediaGiornaliera()
	for d := agg.AddDate(0, 0, 1); d.Before(p.Fine); d = d.AddDate(0, 0, 1) {
		saldo -= media
		somma := 0.0
		for _, m := range p.FissiFuturi {
			if Giorno(m.Data).Equal(d) {
				somma += m.Valore()
			}
		}
		saldo += somma
		out = append(out, Punto{d, Arrotonda(saldo)})
	}
	return out
}

func (p *Previsione) GiornoInRosso() *time.Time {
	for _, pt := range p.Proiezione() {
		if pt.Valore < 0 {
			g := pt.Giorno
			return &g
		}
	}
	return nil
}

// Esito: "ok" (obiettivo raggiunto), "stretto" (niente rosso, risparmio sotto obiettivo), "rosso".
func (p *Previsione) Esito() string {
	if p.Margine() >= 0 {
		return "ok"
	}
	if p.SaldoPrevisto() < 0 {
		return "rosso"
	}
	return "stretto"
}

func (p *Previsione) FraseEsito() string {
	switch p.Esito() {
	case "ok":
		return fmt.Sprintf("Al ritmo attuale arrivi allo stipendio con %s: obiettivo raggiunto con %s di margine.",
			Euro(p.SaldoPrevisto(), true), Euro(p.Margine(), true))
	case "stretto":
		extra := ""
		if rp := p.RisparmioPrevisto(); rp != nil && *rp > 0 {
			extra = " e metti da parte solo " + Euro(*rp, true)
		} else if rp != nil {
			extra = ", ma senza mettere da parte nulla"
		}
		return fmt.Sprintf("Al ritmo attuale arrivi allo stipendio con %s%s: mancano %s all'obiettivo.",
			Euro(p.SaldoPrevisto(), true), extra, Euro(-p.Margine(), true))
	}
	quando := ""
	if gr := p.GiornoInRosso(); gr != nil {
		quando = " intorno al " + gr.Format("02/01")
	}
	return fmt.Sprintf("A questo ritmo vai in rosso%s: arriveresti allo stipendio con %s.", quando,
		Euro(p.SaldoPrevisto(), true))
}

// Calcola la previsione per [inizio, fine). `movimenti`: tutti i movimenti dei mesi da inizio a fine.
func Calcola(oggi, inizio, fine time.Time, movimenti []Movimento, saldoA func(time.Time) (float64, bool),
	saldoDal time.Time, costi []CostoFisso, categorie []Categoria, aggiornatoAl time.Time,
	obiettivo, soglia float64) *Previsione {
	if aggiornatoAl.Before(inizio) {
		aggiornatoAl = inizio
	}
	if aggiornatoAl.After(oggi) {
		aggiornatoAl = oggi
	}
	saldoOggi, okOggi := saldoA(FineGiornata(oggi))
	prima, okPrima := saldoA(Giorno(inizio).Add(-time.Second))
	esclusi := map[string]bool{}
	for _, c := range categorie {
		if c.EscludiGrafico {
			esclusi[c.Nome] = true
		}
	}

	var nelPeriodo, spese, variabili, straordinarie []Movimento
	for _, m := range movimenti {
		if g := Giorno(m.Data); !g.Before(inizio) && !g.After(oggi) {
			nelPeriodo = append(nelPeriodo, m)
		}
	}
	for _, m := range nelPeriodo {
		if m.Tipo == Spesa {
			spese = append(spese, m)
		}
	}
	for _, m := range spese {
		if m.Fonte != FonteFisso && !esclusi[m.Categoria] {
			variabili = append(variabili, m)
		}
	}
	straord := func(m Movimento) bool { return soglia != 0 && m.Importo >= soglia }
	for _, m := range variabili {
		if straord(m) {
			straordinarie = append(straordinarie, m)
		}
	}

	// saldo a fine giornata, all'indietro dal saldo di oggi
	var serie []Punto
	if okOggi {
		s, d := saldoOggi, oggi
		for !d.Before(inizio) && !d.Before(Giorno(saldoDal)) {
			if !d.After(aggiornatoAl) {
				serie = append(serie, Punto{d, Arrotonda(s)})
			}
			somma := 0.0
			for _, m := range movimenti {
				if Giorno(m.Data).Equal(d) && m.Data.After(saldoDal) {
					somma += m.Valore()
				}
			}
			s -= somma
			d = d.AddDate(0, 0, -1)
		}
		slices.Reverse(serie)
	}

	rif := map[string]bool{}
	for _, m := range movimenti {
		rif[m.Rif] = true
	}
	fissi := FissiDaRegistrare(costi, inizio, fine, rif, categorie)
	for _, m := range movimenti {
		if g := Giorno(m.Data); g.After(oggi) && g.Before(fine) {
			fissi = append(fissi, m)
		}
	}
	sort.SliceStable(fissi, func(i, j int) bool { return fissi[i].Data.Before(fissi[j].Data) })

	var sv, st, en float64
	for _, m := range variabili {
		if !straord(m) {
			sv += m.Importo
		}
	}
	for _, m := range spese {
		st += m.Importo
	}
	for _, m := range nelPeriodo {
		if m.Tipo == Guadagno {
			en += m.Importo
		}
	}
	sort.SliceStable(straordinarie, func(i, j int) bool { return straordinarie[i].Importo > straordinarie[j].Importo })

	p := &Previsione{Oggi: oggi, Inizio: inizio, Fine: fine, AggiornatoAl: aggiornatoAl,
		ObiettivoRisparmio: obiettivo, FissiFuturi: fissi, SpeseVariabili: Arrotonda(sv),
		Straordinarie: straordinarie, SpeseTotali: Arrotonda(st), Entrate: Arrotonda(en), Serie: serie}
	if okOggi {
		p.SaldoOggi = Arrotonda(saldoOggi)
	}
	if okPrima {
		v := Arrotonda(prima)
		p.SaldoPrimaStipendio = &v
	}
	return p
}

// GiornoStipendioAuto: giorno del mese dell'ultimo stipendio registrato (1 se non ce ne sono).
func GiornoStipendioAuto(date []time.Time) int {
	if len(date) == 0 {
		return 1
	}
	return slices.MaxFunc(date, time.Time.Compare).Day()
}
