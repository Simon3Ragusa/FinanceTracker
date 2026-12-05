package core

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Automazioni in chat (vedi automazioni.py), eseguite periodicamente mentre l'app è aperta:
// comandi (/saldo, /budget, ...), report mensile, promemoria di revisione, avvisi di budget.

var Comandi = [][2]string{
	{"/saldo", "saldo stimato e stato della revisione"},
	{"/budget", "budget del mese in corso"},
	{"/previsione", "quanto puoi spendere al giorno fino allo stipendio"},
	{"/mese", "riepilogo del mese in corso"},
	{"/report", "report completo del mese precedente"},
	{"/aiuto", "questo elenco"},
}

// euroLog: come _euro di service.py (segno "-" ASCII, separatori italiani).
func euroLog(v float64) string {
	if v < 0 && Arrotonda(v) != 0 {
		return "-" + Euro(v, false)
	}
	return Euro(v, false)
}

func percento(x float64) string { return strconv.FormatFloat(x*100, 'f', 0, 64) + "%" }

func variazione(ora, prima float64) string {
	if prima == 0 {
		return ""
	}
	d := (ora - prima) / prima
	freccia := "▲"
	if d < 0 {
		freccia = "▼"
	}
	return freccia + " " + percento(math.Abs(d))
}

// GiorniRimanentiMese: giorni rimanenti nel mese, oggi compreso.
func GiorniRimanentiMese(am AnnoMese, oggi time.Time) int {
	corrente := amDi(oggi)
	if am.Prima(corrente) {
		return 0
	}
	if corrente.Prima(am) {
		return am.Giorni()
	}
	return am.Giorni() - oggi.Day() + 1
}

type Automazioni struct{ S *Servizio }

func (a Automazioni) TestoSaldo(adesso time.Time) string {
	s := a.S
	saldo, _ := s.SaldoStimato(adesso)
	righe := []string{"💰 Saldo stimato ad oggi: " + euroLog(saldo)}
	if cp := s.UltimoCheckpoint(); cp != nil {
		d, _ := ParseISO(cp.Data)
		righe = append(righe, fmt.Sprintf("Ultima revisione: %s (saldo reale %s, %d giorni fa)", d.Format("02/01/2006"),
			euroLog(cp.SaldoReale), int(adesso.Sub(d).Hours()/24)))
	} else {
		righe = append(righe, "Nessuna revisione ancora fatta.")
	}
	righe = append(righe, fmt.Sprintf("Movimenti da revisionare: %d", len(s.MovimentiTra(s.InizioRevisione(), adesso))))
	return strings.Join(righe, "\n")
}

func (a Automazioni) RigheBudget(voci []VoceBudget) []string {
	b, _ := a.S.Archivio.Budget()
	soglia := float64(b.SogliaAvviso)
	if soglia == 0 {
		soglia = 80
	}
	var out []string
	for _, v := range voci {
		icona := "🟢"
		if v.Sforato() {
			icona = "🔴"
		} else if v.Perc() >= soglia/100 {
			icona = "🟡"
		}
		resto := "restano " + euroLog(v.Rimanente())
		if v.Sforato() {
			resto = "sforato di " + euroLog(-v.Rimanente())
		}
		riporto := ""
		if v.Riporto != 0 {
			riporto = " (incl. riporto " + euroLog(v.Riporto) + ")"
		}
		out = append(out, fmt.Sprintf("%s %s: %s / %s%s · %s · %s", icona, v.Nome, euroLog(v.Speso), euroLog(v.Budget()),
			riporto, percento(v.Perc()), resto))
	}
	return out
}

func (a Automazioni) TestoBudget(am AnnoMese, oggi time.Time) string {
	b, _ := a.S.Archivio.Budget()
	voci := a.S.StatoBudget(b, am)
	if len(voci) == 0 {
		return "🎯 Nessun budget impostato. Impostalo dall'app, sezione Budget."
	}
	righe := append([]string{"🎯 Budget di " + NomeMese(am)}, a.RigheBudget(voci)...)
	gg := GiorniRimanentiMese(am, oggi)
	for _, v := range voci {
		if v.Nome == TotaleSpese && gg > 0 && v.Rimanente() > 0 {
			righe = append(righe, fmt.Sprintf("Puoi spendere circa %s al giorno per %d giorni.", euroLog(v.Rimanente()/float64(gg)), gg))
		}
	}
	return strings.Join(righe, "\n")
}

func (a Automazioni) TestoPrevisione() string {
	p := a.S.Previsione()
	icona := map[string]string{"ok": "🟢", "stretto": "🟡", "rosso": "🔴"}[p.Esito()]
	ultimo := p.Fine.AddDate(0, 0, -1)
	righe := []string{fmt.Sprintf("🔮 Previsione fino allo stipendio del %s (%d giorni)", p.Fine.Format("02/01"), p.GiorniRimanenti())}
	switch {
	case p.AlGiorno() > 0:
		righe = append(righe, fmt.Sprintf("Puoi spendere %s al giorno fino al %s mettendo da parte %s.",
			euroLog(p.AlGiorno()), ultimo.Format("02/01"), euroLog(p.ObiettivoRisparmio)))
	case p.AlGiornoLimite() > 0:
		righe = append(righe, fmt.Sprintf("Obiettivo di %s non raggiungibile: per non andare in rosso puoi spendere al massimo %s al giorno.",
			euroLog(p.ObiettivoRisparmio), euroLog(p.AlGiornoLimite())))
	default:
		righe = append(righe, "Il saldo non basta ad arrivare allo stipendio: meglio non spendere.")
	}
	righe = append(righe, fmt.Sprintf("Saldo stimato: %s · ritmo attuale %s/giorno", euroLog(p.SaldoOggi), euroLog(p.MediaGiornaliera())))
	righe = append(righe, icona+" "+p.FraseEsito())
	if p.DatiIndietro() > 0 {
		righe = append(righe, fmt.Sprintf("⚠ Dati aggiornati al %s: esporta dall'app per una stima precisa.", p.AggiornatoAl.Format("02/01")))
	}
	return strings.Join(righe, "\n")
}

func (a Automazioni) TestoMese(am AnnoMese, completo bool, adesso time.Time) string {
	s := a.S
	movs := s.MovimentiMese(am)
	spese, guad := Totali(movs)
	varS, varG := "", ""
	if c := s.ConfrontoPrecedente(am); c != nil {
		if v := variazione(spese, c.Spese); v != "" {
			varS = fmt.Sprintf(" (%s vs %s)", v, c.Etichetta)
		}
		if v := variazione(guad, c.Guadagni); v != "" {
			varG = fmt.Sprintf(" (%s vs %s)", v, c.Etichetta)
		}
	}
	titolo := "📅 Riepilogo di"
	if completo {
		titolo = "📊 Report di"
	}
	righe := []string{titolo + " " + NomeMese(am), "Spese: " + euroLog(spese) + varS, "Guadagni: " + euroLog(guad) + varG,
		"Saldo del mese: " + euroLog(guad-spese)}
	if completo {
		perCat := map[string]float64{}
		var ordine []string
		for _, m := range movs {
			if m.Tipo == Spesa {
				if _, ok := perCat[m.Categoria]; !ok {
					ordine = append(ordine, m.Categoria)
				}
				perCat[m.Categoria] += m.Importo
			}
		}
		sort.SliceStable(ordine, func(i, j int) bool { return perCat[ordine[i]] > perCat[ordine[j]] })
		if len(ordine) > 3 {
			ordine = ordine[:3]
		}
		if len(ordine) > 0 {
			righe = append(righe, "", "Categorie principali:")
			for i, n := range ordine {
				righe = append(righe, fmt.Sprintf("%d. %s: %s (%s)", i+1, n, euroLog(perCat[n]), percento(perCat[n]/spese)))
			}
		}
		b, _ := s.Archivio.Budget()
		if voci := s.StatoBudget(b, am); len(voci) > 0 {
			ok := 0
			for _, v := range voci {
				if !v.Sforato() {
					ok++
				}
			}
			righe = append(righe, "", fmt.Sprintf("Budget rispettati: %d su %d", ok, len(voci)))
			righe = append(righe, a.RigheBudget(voci)...)
		}
		var rett []string
		for _, m := range movs {
			if m.Categoria == CatSpeseNonRegistrate || m.Categoria == CatEntrateNonRegistrate {
				rett = append(rett, fmt.Sprintf("• %s: %s (%s)", m.Categoria, euroLog(m.Importo), m.Data.Format("02/01")))
			}
		}
		if len(rett) > 0 {
			righe = append(append(righe, "", "Differenze rilevate in revisione:"), rett...)
		}
		fine := time.Date(am.Anno, time.Month(am.Mese), am.Giorni(), 23, 59, 0, 0, time.Local)
		if adesso.Before(fine) {
			fine = adesso
		}
		if saldo, ok := s.SaldoStimato(fine); ok {
			righe = append(righe, "", "Saldo conto a fine mese: "+euroLog(saldo))
		}
	}
	return strings.Join(righe, "\n")
}

func (a Automazioni) TestoAiuto() string {
	righe := []string{"🤖 Comandi disponibili (rispondo solo con l'app aperta):"}
	for _, c := range Comandi {
		righe = append(righe, c[0]+" — "+c[1])
	}
	return strings.Join(righe, "\n")
}

func (a Automazioni) Risposta(comando string, adesso time.Time) string {
	cmd := ""
	if f := strings.Fields(comando); len(f) > 0 {
		cmd = strings.Split(strings.ToLower(f[0]), "@")[0]
	}
	switch cmd {
	case "/saldo":
		return a.TestoSaldo(adesso)
	case "/budget":
		return a.TestoBudget(amDi(adesso), adesso)
	case "/previsione":
		return a.TestoPrevisione()
	case "/mese":
		return a.TestoMese(amDi(adesso), false, adesso)
	case "/report":
		return a.TestoMese(amDi(adesso).Precedente(), true, adesso)
	}
	return a.TestoAiuto()
}

// AvvisiBudget: testo degli avvisi da inviare (vuoto se nessuno); aggiorna `stato`.
func (a Automazioni) AvvisiBudget(stato *Stato, oggi time.Time) string {
	b, _ := a.S.Archivio.Budget()
	vuoto := b.Totale == 0
	for _, v := range b.Categorie.Valori {
		if v != 0 {
			vuoto = false
		}
	}
	if b.SogliaAvviso == 0 || vuoto {
		return ""
	}
	ym := oggi.Format("2006-01")
	if stato.AvvisiBudget == nil {
		stato.AvvisiBudget = map[string]map[string]int{}
	}
	gia := stato.AvvisiBudget[ym]
	if gia == nil {
		gia = map[string]int{}
		stato.AvvisiBudget[ym] = gia
	}
	var nuovi []VoceBudget
	for _, v := range a.S.StatoBudget(b, amDi(oggi)) {
		livello := 0
		if v.Perc() >= 1 {
			livello = 100
		} else if v.Perc()*100 >= float64(b.SogliaAvviso) {
			livello = b.SogliaAvviso
		}
		if livello > gia[v.Nome] {
			gia[v.Nome] = livello
			nuovi = append(nuovi, v)
		}
	}
	if len(nuovi) == 0 {
		return ""
	}
	return strings.Join(append([]string{"⚠️ Avviso budget"}, a.RigheBudget(nuovi)...), "\n")
}

// GiorniDallaRevisione: (giorni passati, inizio, true se c'è già una revisione).
func (s *Servizio) GiorniDallaRevisione(adesso time.Time) (int, time.Time, bool) {
	inizio := s.InizioRevisione()
	return int(adesso.Sub(inizio).Hours() / 24), inizio, s.UltimoCheckpoint() != nil
}

func (a Automazioni) Promemoria(stato *Stato, adesso time.Time) string {
	giorni := a.S.Settings.PromemoriaRevisioneGiorni
	if giorni <= 0 || stato.PromemoriaInviato == adesso.Format("2006-01-02") {
		return ""
	}
	passati, inizio, cp := a.S.GiorniDallaRevisione(adesso)
	if passati < giorni {
		return ""
	}
	stato.PromemoriaInviato = adesso.Format("2006-01-02")
	quando := "dal saldo iniziale"
	if cp {
		quando = "dall'ultima revisione"
	}
	return fmt.Sprintf("🔎 Sono passati %d giorni %s (%s).\nControlla il saldo reale e fai una revisione dall'app.",
		passati, quando, inizio.Format("02/01/2006"))
}

// Esegui fa tutti i controlli e invia i messaggi; ritorna i testi inviati. Bloccante (rete).
func (a Automazioni) Esegui(adesso time.Time) ([]string, error) {
	s := a.S
	if s.Telegram == nil {
		return nil, nil
	}
	stato, _ := s.Archivio.Stato()
	var inviati []string
	invia := func(testo string) error {
		if err := s.Telegram.Invia(PrefissoLog + " " + testo); err != nil {
			return err
		}
		inviati = append(inviati, testo)
		return s.Archivio.SalvaStato(stato) // dopo ogni invio: un errore non fa ripetere i precedenti
	}
	if s.Settings.ComandiChat {
		if stato.ComandiUltimoID == 0 { // prima volta: si parte da adesso, non dai vecchi messaggi
			id, err := s.Telegram.UltimoID()
			if err != nil {
				return inviati, err
			}
			stato.ComandiUltimoID = id
			s.Archivio.SalvaStato(stato)
		} else {
			msgs, err := s.Telegram.Scarica(stato.ComandiUltimoID)
			if err != nil {
				return inviati, err
			}
			for _, m := range msgs {
				stato.ComandiUltimoID = max(stato.ComandiUltimoID, m.ID)
				if strings.HasPrefix(strings.TrimSpace(m.Testo), PrefissoComando) {
					if err := invia(a.Risposta(m.Testo, adesso)); err != nil {
						return inviati, err
					}
				}
			}
			s.Archivio.SalvaStato(stato)
		}
	}
	if s.Settings.ReportMensile {
		prec := amDi(adesso).Precedente()
		if !slices.Contains(stato.ReportInviati, prec.Chiave()) && slices.Contains(s.MesiDisponibili(), prec) {
			stato.ReportInviati = append(stato.ReportInviati, prec.Chiave())
			if err := invia(a.TestoMese(prec, true, adesso)); err != nil {
				return inviati, err
			}
		}
	}
	if t := a.Promemoria(&stato, adesso); t != "" {
		if err := invia(t); err != nil {
			return inviati, err
		}
	}
	if t := a.AvvisiBudget(&stato, adesso); t != "" {
		if err := invia(t); err != nil {
			return inviati, err
		}
	}
	return inviati, s.Archivio.SalvaStato(stato)
}
