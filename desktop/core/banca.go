package core

import (
	"bytes"
	"crypto/sha1"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

// Import dell'estratto conto della banca (CSV/XLSX) e confronto con i movimenti registrati (vedi banca.py).

const TolleranzaGiorni = 4

var reIgnorati = regexp.MustCompile(`(?i)\bprelievo\b|\bprel\.|\bgiroconto\b|\bwithdrawal\b`)

var (
	kData      = []string{"data operazione", "data contabile", "data registrazione", "data", "date", "booking date", "data valuta", "valuta"}
	kImporto   = []string{"importo", "importo (eur)", "importo eur", "importo in euro", "amount", "ammontare"}
	kEntrate   = []string{"entrate", "avere", "accrediti", "accredito", "dare/avere +", "credit"}
	kUscite    = []string{"uscite", "dare", "addebiti", "addebito", "debit"}
	kDescr     = []string{"descrizione operazione", "descrizione", "causale", "dettagli", "operazione", "description", "beneficiario", "esercente", "concetto"}
	reMigliaia = regexp.MustCompile(`^[+-]?\d{1,3}(\.\d{3})+$`)
)

type FormatoNonRiconosciuto struct{ Msg string }

func (e FormatoNonRiconosciuto) Error() string { return e.Msg }

// Cella di un estratto bancario: testo, o numero se nel file era un numero (xlsx).
type Cella struct {
	Testo  string
	Numero *float64
}

func (c Cella) vuota() bool { return c.Numero == nil && strings.TrimSpace(c.Testo) == "" }

type Tabella struct {
	Header []string  `json:"header"`
	Righe  [][]Cella `json:"-"`
}

type Mappatura struct {
	Data        *int  `json:"data"`
	Importo     *int  `json:"importo"` // colonna unica con segno...
	Entrate     *int  `json:"entrate"` // ...oppure due colonne separate
	Uscite      *int  `json:"uscite"`
	Descrizione []int `json:"descrizione"`
}

func (m Mappatura) Completa() bool {
	return m.Data != nil && (m.Importo != nil || (m.Entrate != nil && m.Uscite != nil))
}

type MovimentoBanca struct {
	Data        time.Time `json:"-"`
	Importo     float64   `json:"importo"` // con segno: negativo = uscita
	Descrizione string    `json:"descrizione"`
}

// Rif: come in Python, sha1 di "data|importo|descrizione".
func (m MovimentoBanca) Rif() string {
	h := sha1.Sum([]byte(fmt.Sprintf("%s|%.2f|%s", m.Data.Format("2006-01-02"), m.Importo, m.Descrizione)))
	return "BANK-" + hex.EncodeToString(h[:])[:10]
}

func normB(s string) string { return Normalizza(s) }

func cerca(header []string, chiavi []string, escludi map[int]bool) *int {
	h := make([]string, len(header))
	for i, x := range header {
		h[i] = normB(x)
	}
	for _, k := range chiavi {
		for i, x := range h {
			if x == k && !escludi[i] {
				return &i
			}
		}
	}
	for _, k := range chiavi {
		for i, x := range h {
			if strings.Contains(x, k) && !escludi[i] {
				return &i
			}
		}
	}
	return nil
}

func rigaIntestazione(righe [][]Cella) int {
	for i, r := range righe {
		if i >= 40 {
			break
		}
		haData, haImp := false, false
		for _, c := range r {
			x := normB(c.Testo)
			if strings.HasPrefix(x, "data") || x == "date" || x == "booking date" || x == "valuta" {
				haData = true
			}
			for _, k := range append(append(append([]string{}, kImporto...), kEntrate...), kUscite...) {
				if strings.Contains(x, k) {
					haImp = true
				}
			}
		}
		if haData && haImp {
			return i
		}
	}
	return 0
}

// decodifica: UTF-8 (con o senza BOM), altrimenti Windows-1252.
func decodifica(b []byte) string {
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(b) {
		return string(b)
	}
	cp := []rune{'€', '�', '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', '�', 'Ž', '�',
		'�', '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', '�', 'ž', 'Ÿ'}
	var sb strings.Builder
	for _, c := range b {
		if c >= 0x80 && c < 0xA0 {
			sb.WriteRune(cp[c-0x80])
		} else {
			sb.WriteRune(rune(c))
		}
	}
	return sb.String()
}

// separatore: quello che compare lo stesso numero di volte (>0) nelle prime righe.
func separatore(testo string) rune {
	righe := strings.Split(testo, "\n")
	if len(righe) > 30 {
		righe = righe[:30]
	}
	migliore, punti := ';', -1
	for _, d := range []string{";", ",", "\t", "|"} {
		conteggi := map[int]int{}
		for _, r := range righe {
			if strings.TrimSpace(r) != "" {
				conteggi[strings.Count(r, d)]++
			}
		}
		best, n := 0, 0
		for k, v := range conteggi {
			if k > 0 && v > n {
				best, n = k, v
			}
		}
		if best > 0 && n > punti {
			migliore, punti = []rune(d)[0], n
		}
	}
	return migliore
}

func LeggiTabella(path string) (*Tabella, error) {
	var righe [][]Cella
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".xlsx":
		f, err := excelize.OpenFile(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		sh := f.GetSheetList()[0]
		raw, err := f.GetRows(sh, excelize.Options{RawCellValue: true})
		if err != nil {
			return nil, err
		}
		for i, r := range raw {
			var riga []Cella
			for j, v := range r {
				c := Cella{Testo: v}
				if tipo, _ := f.GetCellType(sh, cella(j+1, i+1)); tipo == excelize.CellTypeNumber ||
					tipo == excelize.CellTypeUnset || tipo == excelize.CellTypeDate {
					if n, err := strconv.ParseFloat(v, 64); err == nil {
						c.Numero = &n
					}
				}
				riga = append(riga, c)
			}
			righe = append(righe, riga)
		}
	case ".csv", ".txt":
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		testo := decodifica(b)
		r := csv.NewReader(strings.NewReader(testo))
		r.Comma, r.FieldsPerRecord, r.LazyQuotes = separatore(testo), -1, true
		tutte, err := r.ReadAll()
		if err != nil {
			return nil, FormatoNonRiconosciuto{"Impossibile leggere il CSV: " + err.Error()}
		}
		for _, rr := range tutte {
			riga := make([]Cella, len(rr))
			for j, v := range rr {
				riga[j] = Cella{Testo: v}
			}
			righe = append(righe, riga)
		}
	case ".xls":
		return nil, FormatoNonRiconosciuto{"Il formato .xls (Excel 97) non è supportato: apri il file in Excel e salvalo come .xlsx oppure .csv."}
	default:
		return nil, FormatoNonRiconosciuto{fmt.Sprintf("Formato '%s' non supportato: usa un file .csv o .xlsx.", ext)}
	}
	var piene [][]Cella
	for _, r := range righe {
		for _, c := range r {
			if !c.vuota() {
				piene = append(piene, r)
				break
			}
		}
	}
	if len(piene) == 0 {
		return nil, FormatoNonRiconosciuto{"Il file è vuoto."}
	}
	i := rigaIntestazione(piene)
	t := &Tabella{}
	for j, c := range piene[i] {
		h := strings.TrimSpace(c.Testo)
		if c.vuota() {
			h = fmt.Sprintf("Colonna %d", j+1)
		}
		t.Header = append(t.Header, h)
	}
	for _, r := range piene[i+1:] {
		for len(r) < len(t.Header) {
			r = append(r, Cella{})
		}
		t.Righe = append(t.Righe, r)
	}
	return t, nil
}

// ------------------------------------------------------------------ mappature

func firma(header []string) string {
	var p []string
	for _, h := range header {
		p = append(p, normB(h))
	}
	return strings.Join(p, "|")
}

func (a *Archivio) mappature() map[string]Mappatura {
	m := map[string]Mappatura{}
	leggiJSON(a.file("banca_mappature.json"), &m)
	return m
}

func (a *Archivio) RicordaMappatura(header []string, m Mappatura) error {
	tutte := a.mappature()
	tutte[firma(header)] = m
	return scriviJSON(a.file("banca_mappature.json"), tutte)
}

func (a *Archivio) IndovinaMappatura(header []string) Mappatura {
	if m, ok := a.mappature()[firma(header)]; ok {
		return m
	}
	var m Mappatura
	usate := map[int]bool{}
	segna := func(p *int) {
		if p != nil {
			usate[*p] = true
		}
	}
	m.Data = cerca(header, kData, usate)
	segna(m.Data)
	m.Importo = cerca(header, kImporto, usate)
	if m.Importo == nil {
		m.Entrate = cerca(header, kEntrate, usate)
		segna(m.Entrate)
		m.Uscite = cerca(header, kUscite, usate)
	}
	segna(m.Importo)
	segna(m.Uscite)
	m.Descrizione = []int{}
	if d := cerca(header, kDescr, usate); d != nil {
		m.Descrizione = []int{*d}
	}
	return m
}

// ------------------------------------------------------------------ conversione

func ParseNumero(c Cella) (float64, bool) {
	if c.Numero != nil {
		return *c.Numero, true
	}
	s := c.Testo
	for _, x := range []string{"€", "EUR", " ", " "} {
		s = strings.ReplaceAll(s, x, "")
	}
	s = strings.TrimSpace(s)
	if s == "" || s == "-" || s == "+" {
		return 0, false
	}
	neg := strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")")
	s = strings.Trim(s, "()")
	switch {
	case strings.Contains(s, ",") && strings.Contains(s, "."):
		if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
			s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	case strings.Contains(s, ","):
		s = strings.ReplaceAll(s, ",", ".")
	case reMigliaia.MatchString(s):
		s = strings.ReplaceAll(s, ".", "")
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	if neg {
		n = -n
	}
	return n, true
}

var formatiDataBanca = []string{"02/01/2006", "02/01/06", "02-01-2006", "02.01.2006", "2006-01-02", "2006/01/02", "02-01-06"}

func ParseDataBanca(c Cella) (time.Time, bool) {
	if c.Numero != nil && *c.Numero > 1 && *c.Numero < 2958466 {
		if t, err := excelize.ExcelDateToTime(*c.Numero, false); err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local), true
		}
	}
	s := strings.TrimSpace(c.Testo)
	if i := strings.Index(s, " "); i >= 0 {
		s = s[:i]
	}
	if i := strings.Index(s, "T"); i >= 0 {
		s = s[:i]
	}
	for _, f := range formatiDataBanca {
		if t, err := time.ParseInLocation(f, s, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// Converti: (movimenti, righe scartate perché senza data/importo validi).
func Converti(t *Tabella, m Mappatura) ([]MovimentoBanca, int) {
	var out []MovimentoBanca
	scartate := 0
	col := func(r []Cella, i *int) Cella {
		if i == nil || *i >= len(r) {
			return Cella{}
		}
		return r[*i]
	}
	for _, r := range t.Righe {
		d, okD := ParseDataBanca(col(r, m.Data))
		var imp float64
		okI := false
		if m.Importo != nil {
			imp, okI = ParseNumero(col(r, m.Importo))
		} else {
			e, okE := ParseNumero(col(r, m.Entrate))
			u, okU := ParseNumero(col(r, m.Uscite))
			if (okE && e != 0) || (okU && u != 0) {
				imp, okI = math.Abs(e)-math.Abs(u), true
			}
		}
		if !okD || !okI || imp == 0 {
			scartate++
			continue
		}
		var parti []string
		for _, i := range m.Descrizione {
			if c := col(r, &i); !c.vuota() {
				parti = append(parti, strings.TrimSpace(c.Testo))
			}
		}
		out = append(out, MovimentoBanca{d, Arrotonda(imp), reSpazi.ReplaceAllString(strings.Join(parti, " · "), " ")})
	}
	return out, scartate
}

// ------------------------------------------------------------------ confronto

type Abbinamento struct {
	Banca      MovimentoBanca
	Registrato Movimento
}

type EsitoConfronto struct {
	Inizio, Fine   time.Time
	Abbinati       []Abbinamento
	SoloBanca      []MovimentoBanca // da registrare?
	SoloRegistrati []Movimento      // contanti o errori
	Ignorati       []MovimentoBanca // prelievi, giroconti
}

// Confronta abbina ogni movimento bancario a uno registrato con stesso importo e data vicina.
func Confronta(banca []MovimentoBanca, registrati []Movimento, tolleranza int) (*EsitoConfronto, error) {
	if len(banca) == 0 {
		return nil, errors.New("nessun movimento nel file della banca")
	}
	p0, p1 := banca[0].Data, banca[0].Data
	for _, m := range banca {
		if m.Data.Before(p0) {
			p0 = m.Data
		}
		if m.Data.After(p1) {
			p1 = m.Data
		}
	}
	es := &EsitoConfronto{Inizio: p0, Fine: p1}
	var cand []Movimento
	for _, m := range registrati {
		g := Giorno(m.Data)
		if m.Importo != 0 && !g.Before(p0.AddDate(0, 0, -tolleranza)) && !g.After(p1) {
			cand = append(cand, m)
		}
	}
	liberi := map[int]bool{}
	perRif := map[string]int{}
	for i, m := range cand {
		liberi[i] = true
		if strings.HasPrefix(m.Rif, "BANK-") {
			perRif[m.Rif] = i
		}
	}
	ordinati := append([]MovimentoBanca(nil), banca...)
	sort.SliceStable(ordinati, func(i, j int) bool { return ordinati[i].Data.Before(ordinati[j].Data) })
	for _, mb := range ordinati {
		if mb.Importo < 0 && reIgnorati.MatchString(mb.Descrizione) {
			es.Ignorati = append(es.Ignorati, mb)
			continue
		}
		i, ok := perRif[mb.Rif()]
		if !ok || !liberi[i] {
			tipo := Guadagno
			if mb.Importo < 0 {
				tipo = Spesa
			}
			i, ok = -1, false
			best := 0
			for j := range cand { // a parità di distanza vince il primo, come min() in Python
				if !liberi[j] || cand[j].Tipo != tipo || math.Abs(cand[j].Importo-math.Abs(mb.Importo)) >= 0.005 {
					continue
				}
				dist := giorni(Giorno(cand[j].Data), mb.Data)
				if dist < 0 {
					dist = -dist
				}
				if dist <= tolleranza && (!ok || dist < best) {
					i, ok, best = j, true, dist
				}
			}
		}
		if !ok {
			es.SoloBanca = append(es.SoloBanca, mb)
		} else {
			delete(liberi, i)
			es.Abbinati = append(es.Abbinati, Abbinamento{mb, cand[i]})
		}
	}
	for j, m := range cand {
		if liberi[j] && !Giorno(m.Data).Before(p0) {
			es.SoloRegistrati = append(es.SoloRegistrati, m)
		}
	}
	sort.SliceStable(es.SoloRegistrati, func(i, j int) bool { return es.SoloRegistrati[i].Data.Before(es.SoloRegistrati[j].Data) })
	return es, nil
}

// IndovinaCategoria: categoria del tipo giusto il cui nome o alias compare nella descrizione.
func IndovinaCategoria(mb MovimentoBanca, categorie []Categoria) string {
	descr := normB(mb.Descrizione)
	for _, c := range categorie {
		if (c.Tipo == Guadagno) != (mb.Importo > 0) {
			continue
		}
		for _, k := range append([]string{c.Nome}, c.Alias...) {
			if k != "" && strings.Contains(descr, normB(k)) {
				return c.Nome
			}
		}
	}
	return ""
}
