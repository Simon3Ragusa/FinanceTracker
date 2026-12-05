package core

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Parsing dei messaggi Telegram nel formato `Categoria, importo[, note]` (vedi parser.py).

const (
	SegnoEsportato  = "✅"
	SegnoScartato   = "❌"
	PrefissoLog     = "📒" // messaggi scritti dall'app: l'export li ignora
	PrefissoComando = "/" // comandi per l'app (/saldo...): l'export li ignora
)

type MessaggioGrezzo struct {
	ID    int64
	Data  time.Time // ora locale
	Testo string
}

type MessaggioParsato struct {
	MsgID            int64      `json:"msg_id"`
	Data             time.Time  `json:"-"`
	Testo            string     `json:"testo"`
	CategoriaScritta string     `json:"categoria_scritta"`
	Importo          float64    `json:"importo"`
	Note             string     `json:"note"`
	Categoria        *Categoria `json:"-"` // nil = categoria non riconosciuta
	Errore           string     `json:"errore"`
}

var (
	reSpazi  = regexp.MustCompile(`\s+`)
	reIntero = regexp.MustCompile(`^[+-]?(\d+|\d{1,3}(\.\d{3})+)$`) // anche col punto delle migliaia: 1.500
	reCent   = regexp.MustCompile(`^\d{1,2}$`)
)

func Normalizza(s string) string {
	return reSpazi.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), " ")
}

func TrovaCategoria(nome string, categorie []Categoria) *Categoria {
	k := Normalizza(nome)
	for i := range categorie {
		c := &categorie[i]
		if k == Normalizza(c.Nome) {
			return c
		}
		for _, a := range c.Alias {
			if k == Normalizza(a) {
				return c
			}
		}
	}
	return nil
}

func parseImporto(s string) (float64, error) {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "€", ""), " ", "")
	// formato italiano: virgola per i decimali, punto per le migliaia (1.500 = millecinquecento, 1.500,75).
	// Col solo punto è decimale (23.40), tranne i gruppi di tre cifre (1.500): nessuno scrive 1,5 € così.
	switch {
	case strings.Contains(s, ","):
		if strings.LastIndex(s, ".") > strings.LastIndex(s, ",") { // 1,234.50 (all'inglese)
			s = strings.ReplaceAll(s, ",", "")
		} else {
			s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
		}
	case reMigliaia.MatchString(s):
		s = strings.ReplaceAll(s, ".", "")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || strings.ContainsAny(s, "xX") {
		return 0, fmt.Errorf("non valido")
	}
	return math.Abs(v), nil
}

func ParseMessaggio(id int64, data time.Time, testo string, categorie []Categoria) MessaggioParsato {
	m := MessaggioParsato{MsgID: id, Data: data, Testo: testo}
	t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(testo), SegnoEsportato+SegnoScartato))
	sep := ","
	if strings.Contains(t, ";") {
		sep = ";"
	}
	var parti []string
	for _, p := range strings.Split(t, sep) {
		parti = append(parti, strings.TrimSpace(p))
	}
	// "Spesa, 12,50, Esselunga": la seconda virgola è quella dei decimali
	if sep == "," && len(parti) >= 3 && reIntero.MatchString(parti[1]) && reCent.MatchString(parti[2]) {
		parti = append([]string{parti[0], parti[1] + "," + parti[2]}, parti[3:]...)
	}
	if len(parti) < 2 || parti[0] == "" {
		m.Errore = "formato atteso: Categoria, importo, note"
		return m
	}
	m.CategoriaScritta = parti[0]
	imp, err := parseImporto(parti[1])
	if err != nil {
		m.Errore = fmt.Sprintf("importo non valido: '%s'", parti[1])
		return m
	}
	m.Importo = imp
	if imp == 0 {
		m.Errore = "importo zero"
		return m
	}
	var note []string
	for _, p := range parti[2:] {
		if p != "" {
			note = append(note, p)
		}
	}
	m.Note = strings.Join(note, ", ")
	m.Categoria = TrovaCategoria(parti[0], categorie)
	return m
}
