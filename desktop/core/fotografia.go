package core

import (
	"encoding/json"
	"slices"
	"sort"
	"time"
)

// Dati è tutto ciò che l'interfaccia mostra: stessa forma del JSON di tests/snapshot.py
// (e di frontend/src/lib/tipi.ts).
type Dati struct {
	Oggi             string              `json:"oggi"`
	SaldoStimatoOggi float64             `json:"saldo_stimato_oggi"`
	Impostazioni     map[string]any      `json:"impostazioni"`
	Categorie        []Categoria         `json:"categorie"`
	CostiFissi       []CostoFisso        `json:"costi_fissi"`
	Budget           Budget              `json:"budget"`
	Mesi             map[string]DatiMese `json:"mesi"`
	Previsione       DatiPrevisione      `json:"previsione"`
	Revisione        DatiRevisione       `json:"revisione"`
}

type MovimentoJSON struct {
	Rif       string  `json:"rif"`
	Data      string  `json:"data"`
	Tipo      string  `json:"tipo"`
	Categoria string  `json:"categoria"`
	Importo   float64 `json:"importo"`
	Note      string  `json:"note"`
	Fonte     string  `json:"fonte"`
}

type VoceBudgetJSON struct {
	Nome      string  `json:"nome"`
	Base      float64 `json:"base"`
	Riporto   float64 `json:"riporto"`
	Speso     float64 `json:"speso"`
	Budget    float64 `json:"budget"`
	Rimanente float64 `json:"rimanente"`
	Perc      float64 `json:"perc"`
	Sforato   bool    `json:"sforato"`
}

type DatiMese struct {
	Anno      int              `json:"anno"`
	Mese      int              `json:"mese"`
	Nome      string           `json:"nome"`
	Spese     float64          `json:"spese"`
	Guadagni  float64          `json:"guadagni"`
	Confronto *Confronto       `json:"confronto"`
	Budget    []VoceBudgetJSON `json:"budget"`
	Movimenti []MovimentoJSON  `json:"movimenti"`
}

type DatiPrevisione struct {
	Oggi                string          `json:"oggi"`
	Inizio              string          `json:"inizio"`
	Fine                string          `json:"fine"`
	AggiornatoAl        string          `json:"aggiornato_al"`
	GiornoStipendio     int             `json:"giorno_stipendio"`
	GiornoAuto          bool            `json:"giorno_auto"`
	SaldoOggi           float64         `json:"saldo_oggi"`
	SaldoPrimaStipendio *float64        `json:"saldo_prima_stipendio"`
	ObiettivoRisparmio  float64         `json:"obiettivo_risparmio"`
	Target              float64         `json:"target"`
	FissiNetto          float64         `json:"fissi_netto"`
	Disponibile         float64         `json:"disponibile"`
	AlGiorno            float64         `json:"al_giorno"`
	AlGiornoLimite      float64         `json:"al_giorno_limite"`
	SpeseVariabili      float64         `json:"spese_variabili"`
	SpeseTotali         float64         `json:"spese_totali"`
	Entrate             float64         `json:"entrate"`
	MediaGiornaliera    float64         `json:"media_giornaliera"`
	GiorniPeriodo       int             `json:"giorni_periodo"`
	GiorniRimanenti     int             `json:"giorni_rimanenti"`
	GiorniConDati       int             `json:"giorni_con_dati"`
	DatiIndietro        int             `json:"dati_indietro"`
	GiorniDaProiettare  int             `json:"giorni_da_proiettare"`
	SaldoPrevisto       float64         `json:"saldo_previsto"`
	RisparmioPrevisto   *float64        `json:"risparmio_previsto"`
	Margine             float64         `json:"margine"`
	GiornoInRosso       *string         `json:"giorno_in_rosso"`
	Esito               string          `json:"esito"`
	PochiDati           bool            `json:"pochi_dati"`
	FraseEsito          string          `json:"frase_esito"`
	FissiFuturi         []MovimentoJSON `json:"fissi_futuri"`
	Straordinarie       []MovimentoJSON `json:"straordinarie"`
	Serie               [][2]any        `json:"serie"`
	Proiezione          [][2]any        `json:"proiezione"`
}

type CheckpointJSON struct {
	Data          string   `json:"data"`
	SaldoReale    float64  `json:"saldo_reale"`
	SaldoStimato  float64  `json:"saldo_stimato"`
	Rettifica     float64  `json:"rettifica"`
	RettificaRif  string   `json:"rettifica_rif"`
	Spese         float64  `json:"spese"`
	Guadagni      float64  `json:"guadagni"`
	NMovimenti    int      `json:"n_movimenti"`
	Note          string   `json:"note"`
	CreatoIl      string   `json:"creato_il"`
	ID            string   `json:"id"`
	SaldoValidato float64  `json:"saldo_validato"`
	Scostamento   *float64 `json:"scostamento"`
}

type DatiRevisione struct {
	Inizio     string           `json:"inizio"`
	Checkpoint []CheckpointJSON `json:"checkpoint"`
	Pendenti   []MovimentoJSON  `json:"pendenti"`
}

func movJSON(m Movimento) MovimentoJSON {
	return MovimentoJSON{m.Rif, ISOMinuti(m.Data), m.Tipo, m.Categoria, Arrotonda(m.Importo), m.Note, m.Fonte}
}

func movsJSON(movs []Movimento) []MovimentoJSON {
	out := make([]MovimentoJSON, 0, len(movs))
	for _, m := range movs {
		out = append(out, movJSON(m))
	}
	return out
}

func perData(movs []Movimento) []Movimento {
	sort.SliceStable(movs, func(i, j int) bool { return movs[i].Data.Before(movs[j].Data) })
	return movs
}

func data(t time.Time) string { return t.Format("2006-01-02") }

func serieJSON(punti []Punto) [][2]any {
	out := make([][2]any, 0, len(punti))
	for _, p := range punti {
		out = append(out, [2]any{data(p.Giorno), p.Valore})
	}
	return out
}

// Fotografia calcola tutti i dati per l'interfaccia.
func (s *Servizio) Fotografia() (*Dati, error) {
	oggi := Giorno(s.Oggi())
	adesso := FineGiornata(oggi)
	budget, err := s.Archivio.Budget()
	if err != nil {
		return nil, err
	}

	mesi := map[string]DatiMese{}
	elenco := s.MesiDisponibili()
	if corrente := amDi(oggi); !slices.Contains(elenco, corrente) {
		elenco = append(elenco, corrente) // il mese in corso c'è sempre, anche senza estratto
	}
	for _, am := range elenco {
		movs := perData(s.MovimentiMese(am))
		sp, gu := Totali(movs)
		var conf *Confronto
		if c := s.ConfrontoPrecedente(am); c != nil {
			conf = &Confronto{Arrotonda(c.Spese), Arrotonda(c.Guadagni), c.Etichetta}
		}
		voci := []VoceBudgetJSON{}
		for _, v := range s.StatoBudget(budget, am) {
			voci = append(voci, VoceBudgetJSON{v.Nome, v.Base, v.Riporto, Arrotonda(v.Speso), v.Budget(),
				v.Rimanente(), ArrotondaN(v.Perc(), 4), v.Sforato()})
		}
		mesi[am.Chiave()] = DatiMese{am.Anno, am.Mese, NomeMese(am), Arrotonda(sp), Arrotonda(gu), conf, voci,
			movsJSON(movs)}
	}

	p := s.Previsione()
	giorno, auto := s.GiornoStipendio(nil)
	var gr *string
	if g := p.GiornoInRosso(); g != nil {
		v := data(*g)
		gr = &v
	}
	prev := DatiPrevisione{
		Oggi: data(p.Oggi), Inizio: data(p.Inizio), Fine: data(p.Fine), AggiornatoAl: data(p.AggiornatoAl),
		GiornoStipendio: giorno, GiornoAuto: auto, SaldoOggi: p.SaldoOggi, SaldoPrimaStipendio: p.SaldoPrimaStipendio,
		ObiettivoRisparmio: p.ObiettivoRisparmio, Target: p.Target(), FissiNetto: p.FissiNetto(),
		Disponibile: p.Disponibile(), AlGiorno: p.AlGiorno(), AlGiornoLimite: p.AlGiornoLimite(),
		SpeseVariabili: p.SpeseVariabili, SpeseTotali: p.SpeseTotali, Entrate: p.Entrate,
		MediaGiornaliera: p.MediaGiornaliera(), GiorniPeriodo: p.GiorniPeriodo(),
		GiorniRimanenti: p.GiorniRimanenti(), GiorniConDati: p.GiorniConDati(), DatiIndietro: p.DatiIndietro(),
		GiorniDaProiettare: p.GiorniDaProiettare(), SaldoPrevisto: p.SaldoPrevisto(),
		RisparmioPrevisto: p.RisparmioPrevisto(), Margine: p.Margine(), GiornoInRosso: gr, Esito: p.Esito(),
		PochiDati: p.PochiDati(), FraseEsito: p.FraseEsito(),
		FissiFuturi: movsJSON(p.FissiFuturi), Straordinarie: movsJSON(p.Straordinarie),
		Serie: serieJSON(p.Serie), Proiezione: serieJSON(p.Proiezione()),
	}

	inizioRev := s.InizioRevisione()
	cps := []CheckpointJSON{}
	for _, c := range s.Checkpoints() {
		cps = append(cps, CheckpointJSON{c.Data, c.SaldoReale, c.SaldoStimato, c.Rettifica, c.RettificaRif, c.Spese,
			c.Guadagni, c.NMovimenti, c.Note, c.CreatoIl, c.ID, c.SaldoValidato(), s.Scostamento(c)})
	}

	// impostazioni senza le credenziali Telegram
	var imp map[string]any
	b, _ := json.Marshal(s.Settings)
	_ = json.Unmarshal(b, &imp)
	for _, k := range []string{"api_id", "api_hash", "channel"} {
		delete(imp, k)
	}

	saldo, _ := s.SaldoStimato(adesso)
	cats := s.Categorie
	if cats == nil {
		cats = []Categoria{}
	}
	costi := s.Costi
	if costi == nil {
		costi = []CostoFisso{}
	}
	return &Dati{
		Oggi: data(oggi), SaldoStimatoOggi: Arrotonda(saldo), Impostazioni: imp, Categorie: cats,
		CostiFissi: costi, Budget: budget, Mesi: mesi, Previsione: prev,
		Revisione: DatiRevisione{ISOMinuti(inizioRev), cps, movsJSON(perData(s.MovimentiTra(inizioRev, adesso)))},
	}, nil
}
