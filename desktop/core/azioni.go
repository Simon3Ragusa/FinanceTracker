package core

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"time"
)

// Azioni che modificano i dati (equivalenti ai metodi di FinanceService in Python).

// Telegram è la chat usata come "database" (implementata in telegram.go, finta nei test).
type Telegram interface {
	Scarica(minID int64) ([]MessaggioGrezzo, error)
	Segna(segni map[int64][2]string) (int, error) // msg_id -> (testo attuale, segno)
	Invia(testo string) error
	UltimoID() (int64, error)
}

func (s *Servizio) dimentica(am AnnoMese) {
	s.mu.Lock()
	delete(s.cache, FileMese(s.OutputDir(), am))
	s.mu.Unlock()
}

func (s *Servizio) scrivi(am AnnoMese, movs []Movimento) error {
	defer s.dimentica(am)
	return ScriviMese(FileMese(s.OutputDir(), am), am, movs, s.Categorie, time.Now())
}

// Log scrive in chat (in background, in ordine) se attivo: un errore di rete non blocca nulla.
func (s *Servizio) Log(testo string) {
	if !s.Settings.LogInChat || s.Telegram == nil {
		return
	}
	s.logOnce.Do(func() {
		s.logCoda = make(chan string, 64)
		go func() {
			for t := range s.logCoda {
				if tg := s.Telegram; tg != nil {
					_ = tg.Invia(PrefissoLog + " " + t)
				}
			}
		}()
	})
	select {
	case s.logCoda <- testo:
	default: // coda piena: si perde un log, non i dati
	}
}

func descrivi(m Movimento) string {
	v := m.Valore()
	segno := "+"
	if v < 0 {
		segno = "−"
	}
	imp := segno + strings.Replace(fmt.Sprintf("%.2f", math.Abs(v)), ".", ",", 1) + " €"
	out := fmt.Sprintf("%s · %s del %s", m.Categoria, imp, m.Data.Format("02/01/2006"))
	if m.Note != "" {
		out += " (" + m.Note + ")"
	}
	return out
}

// ------------------------------------------------------------------ costi fissi

// CostiFissiDovuti: costi fissi da registrare nei mesi indicati (data arrivata e non già presenti).
func CostiFissiDovuti(costi []CostoFisso, mesi []AnnoMese, esistenti map[AnnoMese]map[string]bool,
	categorie []Categoria, oggi time.Time) []Movimento {
	tipi := tipiCategorie(categorie)
	mesi = slices.Clone(mesi)
	sort.Slice(mesi, func(i, j int) bool { return mesi[i].Prima(mesi[j]) })
	mesi = slices.Compact(mesi)
	var out []Movimento
	for _, am := range mesi {
		for _, cf := range costi {
			if !cf.ValePer(am) {
				continue
			}
			d := GiornoNelMese(am, cf.Giorno)
			rif := fmt.Sprintf("FIX-%s-%04d%02d", cf.ID, am.Anno, am.Mese)
			if d.After(Giorno(oggi)) || esistenti[am][rif] {
				continue
			}
			out = append(out, Movimento{d, tipoDi(tipi, cf.Categoria), cf.Categoria, cf.Importo, cf.Descrizione,
				FonteFisso, rif})
		}
	}
	return out
}

func (s *Servizio) rifEsistenti(mesi []AnnoMese) map[AnnoMese]map[string]bool {
	out := map[AnnoMese]map[string]bool{}
	for _, am := range mesi {
		r := map[string]bool{}
		for _, m := range s.MovimentiMese(am) {
			r[m.Rif] = true
		}
		out[am] = r
	}
	return out
}

// ------------------------------------------------------------------ aggiunte

// AggiungiMovimenti aggiunge agli estratti dei rispettivi mesi, saltando i rif già presenti.
func (s *Servizio) AggiungiMovimenti(nuovi []Movimento) ([]AnnoMese, int, error) {
	perMese := map[AnnoMese][]Movimento{}
	var mesi []AnnoMese
	for _, m := range nuovi {
		if _, ok := perMese[m.Mese()]; !ok {
			mesi = append(mesi, m.Mese())
		}
		perMese[m.Mese()] = append(perMese[m.Mese()], m)
	}
	sort.Slice(mesi, func(i, j int) bool { return mesi[i].Prima(mesi[j]) })
	aggiunti := 0
	for _, am := range mesi {
		n, err := s.aggiungi(am, perMese[am])
		if err != nil {
			return mesi, aggiunti, err
		}
		aggiunti += n
	}
	return mesi, aggiunti, nil
}

func (s *Servizio) aggiungi(am AnnoMese, nuovi []Movimento) (int, error) {
	esistenti := s.MovimentiMese(am)
	rif := map[string]bool{}
	for _, m := range esistenti {
		if m.Rif != "" {
			rif[m.Rif] = true
		}
	}
	var da []Movimento
	for _, m := range nuovi {
		if m.Rif == "" || !rif[m.Rif] {
			da = append(da, m)
		}
	}
	return len(da), s.scrivi(am, append(esistenti, da...))
}

func (s *Servizio) AggiungiManuale(m Movimento) (Movimento, error) {
	if m.Rif == "" {
		m.Rif = "MAN-" + time.Now().Format("20060102150405.000000")
		m.Rif = strings.Replace(m.Rif, ".", "", 1)
	}
	if m.Fonte == "" {
		m.Fonte = FonteManuale
	}
	if _, err := s.aggiungi(m.Mese(), []Movimento{m}); err != nil {
		return m, err
	}
	s.Log("Aggiunto a mano: " + descrivi(m))
	return m, nil
}

func (s *Servizio) AggiungiDaBanca(nuovi []Movimento) ([]AnnoMese, int, error) {
	mesi, n, err := s.AggiungiMovimenti(nuovi)
	if err == nil {
		righe := []string{"Aggiunti dal confronto con la banca:"}
		for _, m := range nuovi {
			righe = append(righe, "• "+descrivi(m))
		}
		s.Log(strings.Join(righe, "\n"))
	}
	return mesi, n, err
}

// ------------------------------------------------------------------ modifiche

// EliminaMovimento elimina un movimento; un costo fisso viene azzerato e marcato «annullato»
// (la riga deve restare, altrimenti il prossimo export lo registrerebbe di nuovo).
func (s *Servizio) EliminaMovimento(am AnnoMese, rif string) error {
	movs := s.MovimentiMese(am)
	i := slices.IndexFunc(movs, func(m Movimento) bool { return m.Rif == rif })
	if i < 0 {
		return nil
	}
	log := "Eliminato: " + descrivi(movs[i])
	if strings.HasPrefix(rif, "FIX-") {
		movs[i].Importo = 0
		movs[i].Note = strings.TrimSpace(movs[i].Note + " (annullato)")
	} else {
		movs = slices.Delete(movs, i, i+1)
	}
	if err := s.scrivi(am, movs); err != nil {
		return err
	}
	s.Log(log)
	return nil
}

// ModificaMovimento sostituisce `vecchio` (mese + rif) con `nuovo`, anche spostandolo di mese.
func (s *Servizio) ModificaMovimento(vecchio, nuovo Movimento) error {
	if strings.HasPrefix(vecchio.Rif, "FIX-") && nuovo.Mese() != vecchio.Mese() {
		return errors.New("un costo fisso non può essere spostato in un altro mese: eliminalo e registralo a mano nel mese giusto")
	}
	nuovo.Rif = vecchio.Rif
	if nuovo.Fonte == "" {
		nuovo.Fonte = vecchio.Fonte
	}
	movs := s.MovimentiMese(vecchio.Mese())
	i := slices.IndexFunc(movs, func(m Movimento) bool { return m.Rif == vecchio.Rif })
	if i < 0 {
		return errors.New("movimento non trovato nell'estratto conto (è stato modificato in Excel?)")
	}
	vecchio = movs[i]
	if nuovo.Mese() == vecchio.Mese() {
		movs[i] = nuovo
		if err := s.scrivi(vecchio.Mese(), movs); err != nil {
			return err
		}
	} else {
		// prima il mese di destinazione: se fallisce, il movimento resta dov'era
		if err := s.scrivi(nuovo.Mese(), append(s.MovimentiMese(nuovo.Mese()), nuovo)); err != nil {
			return err
		}
		if err := s.scrivi(vecchio.Mese(), slices.Delete(movs, i, i+1)); err != nil {
			return err
		}
	}
	s.Log("Modificato: " + descrivi(vecchio) + "\n→ " + descrivi(nuovo))
	return nil
}

// ApplicaCostiFissiMese registra subito tutti i costi fissi del mese (anche con data futura).
func (s *Servizio) ApplicaCostiFissiMese(am AnnoMese) (int, error) {
	dovuti := CostiFissiDovuti(s.Costi, []AnnoMese{am}, s.rifEsistenti([]AnnoMese{am}), s.Categorie,
		time.Date(9999, 12, 31, 0, 0, 0, 0, time.Local))
	if len(dovuti) == 0 {
		return 0, nil
	}
	return s.aggiungi(am, dovuti)
}

// RigeneraTutto riscrive tutti gli estratti (dopo modifiche alle categorie); `rinomina`: vecchio -> nuovo.
func (s *Servizio) RigeneraTutto(rinomina map[string]string) error {
	tipi := tipiCategorie(s.Categorie)
	for _, am := range s.MesiDisponibili() {
		movs := s.MovimentiMese(am)
		for i := range movs {
			if n, ok := rinomina[movs[i].Categoria]; ok {
				movs[i].Categoria = n
				if t, ok := tipi[n]; ok {
					movs[i].Tipo = t
				}
			}
		}
		if err := s.scrivi(am, movs); err != nil {
			return err
		}
	}
	return nil
}

// ------------------------------------------------------------------ configurazione

func (s *Servizio) SalvaSettings(n Settings) error {
	if err := s.Archivio.SalvaSettings(n); err != nil {
		return err
	}
	s.Settings = n
	return nil
}

func (s *Servizio) SalvaCostiFissi(c []CostoFisso) error {
	for i := range c {
		if c[i].ID == "" {
			c[i].ID = NuovoID()
		}
	}
	if err := s.Archivio.SalvaCostiFissi(c); err != nil {
		return err
	}
	s.Costi = c
	return nil
}

// applicaRinomine porta i nuovi nomi delle categorie in costi fissi, budget e categoria dello stipendio.
func (s *Servizio) applicaRinomine(rinomina map[string]string) error {
	if len(rinomina) == 0 {
		return nil
	}
	costi := slices.Clone(s.Costi)
	cambiati := false
	for i := range costi {
		if n, ok := rinomina[costi[i].Categoria]; ok {
			costi[i].Categoria, cambiati = n, true
		}
	}
	if cambiati {
		if err := s.SalvaCostiFissi(costi); err != nil {
			return err
		}
	}
	if b, err := s.Archivio.Budget(); err == nil {
		nuovo, cambiato := MappaOrdine{}, false
		for _, k := range b.Categorie.Chiavi {
			nome := k
			if n, ok := rinomina[k]; ok {
				nome, cambiato = n, true
			}
			nuovo.Imposta(nome, b.Categorie.Valori[k])
		}
		if cambiato {
			b.Categorie = nuovo
			if err := s.Archivio.SalvaBudget(b); err != nil {
				return err
			}
		}
	}
	if n, ok := rinomina[s.Settings.CategoriaStipendio]; ok {
		st := s.Settings
		st.CategoriaStipendio = n
		return s.SalvaSettings(st)
	}
	return nil
}

// SalvaCategorie salva e, se servono (rinomine o cambi di tipo), riscrive gli estratti.
func (s *Servizio) SalvaCategorie(c []Categoria, rinomina map[string]string) error {
	vecchie := tipiCategorie(s.Categorie)
	if err := s.Archivio.SalvaCategorie(c); err != nil {
		return err
	}
	s.Categorie = c
	if err := s.applicaRinomine(rinomina); err != nil {
		return err
	}
	cambiate := len(rinomina) > 0 || len(vecchie) != len(c)
	for _, x := range c {
		if t, ok := vecchie[x.Nome]; !ok || t != x.Tipo {
			cambiate = true
		}
	}
	if cambiate {
		return s.RigeneraTutto(rinomina)
	}
	return nil
}

// ------------------------------------------------------------------ revisione

func (s *Servizio) UltimoCheckpoint() *Checkpoint {
	if cps := s.Checkpoints(); len(cps) > 0 {
		return &cps[len(cps)-1]
	}
	return nil
}

func (s *Servizio) categoriaRettifica(tipo string) (Categoria, error) {
	nome := CatEntrateNonRegistrate
	if tipo == Spesa {
		nome = CatSpeseNonRegistrate
	}
	for _, c := range s.Categorie {
		if c.Nome == nome {
			return c, nil
		}
	}
	c := Categoria{Nome: nome, Tipo: tipo, Alias: []string{}}
	s.Categorie = append(s.Categorie, c)
	return c, s.Archivio.SalvaCategorie(s.Categorie)
}

// CreaCheckpoint valida la situazione a `quando`; con `contabilizza` registra la differenza tra
// saldo reale e stimato come spesa (o entrata) non registrata.
func (s *Servizio) CreaCheckpoint(quando time.Time, saldoReale float64, contabilizza bool, note string) (Checkpoint, error) {
	quando = quando.Truncate(time.Minute)
	inizio := s.InizioRevisione()
	if !quando.After(inizio) {
		return Checkpoint{}, fmt.Errorf("la data deve essere successiva all'ultima revisione o al saldo iniziale (%s)",
			inizio.Format("02/01/2006 15:04"))
	}
	stimato, _ := s.SaldoStimato(quando)
	movs := s.MovimentiTra(inizio, quando)
	sp, gu := Totali(movs)
	cp := Checkpoint{Data: ISOMinuti(quando), SaldoReale: Arrotonda(saldoReale), SaldoStimato: Arrotonda(stimato),
		Spese: Arrotonda(sp), Guadagni: Arrotonda(gu), NMovimenti: len(movs), Note: strings.TrimSpace(note),
		CreatoIl: ISOMinuti(time.Now()), ID: NuovoID()}
	diff := Arrotonda(cp.SaldoReale - cp.SaldoStimato)
	var cat Categoria
	if contabilizza && diff != 0 {
		tipo := Guadagno
		if diff < 0 {
			tipo = Spesa
		}
		var err error
		if cat, err = s.categoriaRettifica(tipo); err != nil {
			return cp, err
		}
		mov := Movimento{quando, cat.Tipo, cat.Nome, math.Abs(diff), "Rettifica revisione del " + quando.Format("02/01/2006"),
			"Rettifica", "ADJ-" + cp.ID}
		if _, err := s.aggiungi(mov.Mese(), []Movimento{mov}); err != nil {
			return cp, err
		}
		cp.Rettifica, cp.RettificaRif = diff, mov.Rif
	}
	if err := s.Archivio.SalvaCheckpoints(append(s.Checkpoints(), cp)); err != nil {
		return cp, err
	}
	righe := []string{"✔ Revisione al " + quando.Format("02/01/2006 15:04"),
		fmt.Sprintf("Saldo reale: %s · stimato: %s", euroLog(cp.SaldoReale), euroLog(cp.SaldoStimato))}
	if cp.Rettifica != 0 {
		righe = append(righe, fmt.Sprintf("Registrata rettifica: %s %s", cat.Nome, euroLog(math.Abs(cp.Rettifica))))
	}
	s.Log(strings.Join(righe, "\n"))
	return cp, nil
}

func (s *Servizio) EliminaCheckpoint(id string, eliminaRettifica bool) error {
	cps := s.Checkpoints()
	i := slices.IndexFunc(cps, func(c Checkpoint) bool { return c.ID == id })
	if i < 0 {
		return nil
	}
	if cp := cps[i]; eliminaRettifica && cp.RettificaRif != "" {
		if d, err := ParseISO(cp.Data); err == nil {
			if err := s.EliminaMovimento(amDi(d), cp.RettificaRif); err != nil {
				return err
			}
		}
	}
	return s.Archivio.SalvaCheckpoints(slices.Delete(cps, i, i+1))
}

// ------------------------------------------------------------------ export da Telegram

type AnteprimaExport struct {
	Segnalibro  Segnalibro
	Ultimo      Segnalibro // diventa il nuovo segnalibro
	DaCapo      bool
	Validi      []MessaggioParsato
	DaMappare   []MessaggioParsato // categoria sconosciuta
	Invalidi    []MessaggioParsato
	GiaPresenti int
	CostiFissi  []Movimento
}

func (a *AnteprimaExport) Vuota() bool {
	return len(a.Validi) == 0 && len(a.DaMappare) == 0 && len(a.CostiFissi) == 0
}

type EsitoExport struct {
	Mesi     []AnnoMese
	Aggiunti int
	Segnati  int
	Avviso   string // problema non bloccante
}

func rifTG(id int64) string { return fmt.Sprintf("TG-%d", id) }

var ErrTelegramNonConfigurato = errors.New("Telegram non è configurato: completa la configurazione nelle impostazioni")

// PreparaExport scarica i messaggi (nuovi, o tutti se daCapo) e prepara l'anteprima, senza scrivere nulla.
func (s *Servizio) PreparaExport(daCapo bool) (*AnteprimaExport, error) {
	if s.Telegram == nil {
		return nil, ErrTelegramNonConfigurato
	}
	sb, _ := s.Archivio.Segnalibro(s.Settings)
	min := sb.MsgID
	if daCapo {
		min = 0
	}
	grezzi, err := s.Telegram.Scarica(min)
	if err != nil {
		return nil, err
	}
	ant := &AnteprimaExport{Segnalibro: sb, Ultimo: sb, DaCapo: daCapo}
	for _, m := range grezzi {
		if m.ID > ant.Ultimo.MsgID {
			ant.Ultimo = Segnalibro{MsgID: m.ID, DataMessaggio: ISOMinuti(m.Data)}
		}
	}
	oggi := s.Oggi()
	mesi := []AnnoMese{amDi(oggi)}
	var parsati []MessaggioParsato
	for _, m := range grezzi {
		if strings.TrimSpace(m.Testo) == "" || strings.HasPrefix(m.Testo, PrefissoLog) || strings.HasPrefix(m.Testo, PrefissoComando) {
			continue
		}
		p := ParseMessaggio(m.ID, m.Data, m.Testo, s.Categorie)
		parsati = append(parsati, p)
		if !slices.Contains(mesi, amDi(p.Data)) {
			mesi = append(mesi, amDi(p.Data))
		}
	}
	esistenti := s.rifEsistenti(mesi)
	noti := map[string]bool{}
	for _, r := range esistenti {
		for k := range r {
			noti[k] = true
		}
	}
	if daCapo { // un movimento modificato può essere stato spostato in un altro mese
		for _, r := range s.rifEsistenti(s.MesiDisponibili()) {
			for k := range r {
				noti[k] = true
			}
		}
	}
	for _, p := range parsati {
		switch {
		case noti[rifTG(p.MsgID)]:
			ant.GiaPresenti++
		case daCapo && p.MsgID <= sb.MsgID && (p.Errore != "" || p.Categoria == nil):
			ant.GiaPresenti++ // già revisionato e scartato: non va riproposto
		case p.Errore != "":
			ant.Invalidi = append(ant.Invalidi, p)
		case p.Categoria == nil:
			ant.DaMappare = append(ant.DaMappare, p)
		default:
			ant.Validi = append(ant.Validi, p)
		}
	}
	ant.CostiFissi = CostiFissiDovuti(s.Costi, mesi, esistenti, s.Categorie, oggi)
	return ant, nil
}

// ConfermaExport salva i movimenti, poi avanza il segnalibro e (se attivo) segna i messaggi in chat.
// `mappatura`: msg_id -> categoria per i messaggi da mappare (i non mappati sono scartati).
func (s *Servizio) ConfermaExport(ant *AnteprimaExport, mappatura map[int64]string) (EsitoExport, error) {
	perNome := map[string]Categoria{}
	for _, c := range s.Categorie {
		perNome[c.Nome] = c
	}
	var nuovi []Movimento
	segni := map[int64][2]string{}
	for _, p := range append(append([]MessaggioParsato(nil), ant.Validi...), ant.DaMappare...) {
		var cat *Categoria
		if p.Categoria != nil {
			cat = p.Categoria
		} else if c, ok := perNome[mappatura[p.MsgID]]; ok {
			cat = &c
		}
		if cat != nil {
			nuovi = append(nuovi, Movimento{p.Data, cat.Tipo, cat.Nome, p.Importo, p.Note, FonteTelegram, rifTG(p.MsgID)})
			segni[p.MsgID] = [2]string{p.Testo, SegnoEsportato}
		} else {
			segni[p.MsgID] = [2]string{p.Testo, SegnoScartato}
		}
	}
	for _, p := range ant.Invalidi {
		segni[p.MsgID] = [2]string{p.Testo, SegnoScartato}
	}
	nuovi = append(nuovi, ant.CostiFissi...)

	mesi, aggiunti, err := s.AggiungiMovimenti(nuovi)
	if err != nil {
		return EsitoExport{Mesi: mesi, Aggiunti: aggiunti}, err
	}
	// il segnalibro avanza solo dopo che tutti i file sono stati scritti
	if ant.Ultimo.MsgID > ant.Segnalibro.MsgID {
		ant.Ultimo.EsportatoIl = ISOMinuti(time.Now())
		if err := s.Archivio.SalvaSegnalibro(s.Settings, ant.Ultimo); err != nil {
			return EsitoExport{Mesi: mesi, Aggiunti: aggiunti}, err
		}
	}
	esito := EsitoExport{Mesi: mesi, Aggiunti: aggiunti}
	if s.Settings.SegnaEsportati && len(segni) > 0 && s.Telegram != nil {
		n, err := s.Telegram.Segna(segni)
		esito.Segnati = n
		if err != nil {
			esito.Avviso = "Dati salvati, ma non sono riuscito a segnare i messaggi in chat: " + err.Error()
		}
	}
	scartati := 0
	for _, sg := range segni {
		if sg[1] == SegnoScartato {
			scartati++
		}
	}
	tipo := "Export"
	if ant.DaCapo {
		tipo = "Reimport"
	}
	righe := []string{fmt.Sprintf("%s del %s", tipo, time.Now().Format("02/01/2006 15:04")),
		fmt.Sprintf("Messaggi letti: %d", len(segni)),
		fmt.Sprintf("Salvati: %d · Scartati: %d", len(segni)-scartati, scartati)}
	if len(ant.CostiFissi) > 0 {
		righe = append(righe, fmt.Sprintf("Costi fissi registrati: %d", len(ant.CostiFissi)))
	}
	s.Log(strings.Join(righe, "\n"))
	return esito, nil
}
