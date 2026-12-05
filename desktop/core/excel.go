package core

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// Estratti conto mensili: un file EstrattoConto_<Mese><Anno>.xlsx per mese (vedi excel_store.py).
// Il foglio "Movimenti" è la fonte di verità che l'app rilegge.

var MESI = []string{"Gennaio", "Febbraio", "Marzo", "Aprile", "Maggio", "Giugno", "Luglio",
	"Agosto", "Settembre", "Ottobre", "Novembre", "Dicembre"}
var GIORNI = []string{"Lunedì", "Martedì", "Mercoledì", "Giovedì", "Venerdì", "Sabato", "Domenica"}

var MovCols = []string{"N°", "Data", "Settimana", "Giorno", "Tipo", "Categoria", "Importo", "Note", "Fonte", "Rif"}

var reFile = regexp.MustCompile(`^EstrattoConto_([A-Za-z]+)(\d{4})\.xlsx$`)

func NomeMese(am AnnoMese) string { return fmt.Sprintf("%s %d", MESI[am.Mese-1], am.Anno) }

func FileMese(dir string, am AnnoMese) string {
	return filepath.Join(dir, fmt.Sprintf("EstrattoConto_%s%d.xlsx", MESI[am.Mese-1], am.Anno))
}

// ElencoMesi: mesi con un estratto conto, dal più recente.
func ElencoMesi(dir string) []AnnoMese {
	var out []AnnoMese
	voci, _ := os.ReadDir(dir)
	for _, v := range voci {
		m := reFile.FindStringSubmatch(v.Name())
		if m == nil {
			continue
		}
		if i := slices.Index(MESI, m[1]); i >= 0 {
			a, _ := strconv.Atoi(m[2])
			out = append(out, AnnoMese{a, i + 1})
		}
	}
	slices.SortFunc(out, func(a, b AnnoMese) int {
		if a == b {
			return 0
		}
		if b.Prima(a) {
			return -1
		}
		return 1
	})
	return out
}

// Settimana del mese (lun-dom, tagliata ai bordi del mese).
type Settimana struct {
	N            int
	Inizio, Fine time.Time
}

func SettimaneDelMese(am AnnoMese) []Settimana {
	var out []Settimana
	ultimo := GiornoNelMese(am, 31)
	d, n := GiornoNelMese(am, 1), 1
	for int(d.Month()) == am.Mese && d.Year() == am.Anno {
		wd := (int(d.Weekday()) + 6) % 7 // lunedì = 0
		fine := d.AddDate(0, 0, 6-wd)
		if fine.After(ultimo) {
			fine = ultimo
		}
		out = append(out, Settimana{n, d, fine})
		d, n = fine.AddDate(0, 0, 1), n+1
	}
	return out
}

func SettimanaDi(d time.Time) int {
	g := Giorno(d)
	for _, s := range SettimaneDelMese(AnnoMese{d.Year(), int(d.Month())}) {
		if !g.Before(s.Inizio) && !g.After(s.Fine) {
			return s.N
		}
	}
	return 0
}

// GiornoSettimana: nome italiano del giorno (Lunedì...).
func GiornoSettimana(d time.Time) string { return GIORNI[(int(d.Weekday())+6)%7] }

// ------------------------------------------------------------------ lettura

var formatiData = []string{"02/01/2006 15:04", "02/01/2006", "2006-01-02 15:04", "2006-01-02"}

// cellaData interpreta il valore grezzo della colonna Data: numero seriale di Excel o testo.
func cellaData(v string) (time.Time, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return time.Time{}, false
	}
	if f, err := strconv.ParseFloat(v, 64); err == nil {
		t, err := excelize.ExcelDateToTime(f, false)
		if err != nil {
			return time.Time{}, false
		}
		t = t.Round(time.Second)
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.Local), true
	}
	for _, f := range formatiData {
		if t, err := time.ParseInLocation(f, v, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// LeggiMovimenti legge il foglio Movimenti di un estratto (nessun errore se il file non c'è).
func LeggiMovimenti(path string, categorie []Categoria) ([]Movimento, error) {
	f, err := excelize.OpenFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	defer f.Close()
	righe, err := f.GetRows("Movimenti", excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	if len(righe) == 0 {
		return nil, nil
	}
	tipi := map[string]string{}
	for _, c := range categorie {
		tipi[c.Nome] = c.Tipo
	}
	idx := map[string]int{}
	for i, h := range righe[0] {
		if _, ok := idx[strings.TrimSpace(h)]; !ok {
			idx[strings.TrimSpace(h)] = i
		}
	}
	get := func(r []string, col, def string) string {
		if i, ok := idx[col]; ok && i < len(r) && r[i] != "" {
			return r[i]
		}
		return def
	}
	var out []Movimento
	for _, r := range righe[1:] {
		data, ok := cellaData(get(r, "Data", ""))
		imp, cat := strings.TrimSpace(get(r, "Importo", "")), strings.TrimSpace(get(r, "Categoria", ""))
		if !ok || imp == "" || cat == "" {
			continue
		}
		importo, err := strconv.ParseFloat(imp, 64)
		if err != nil {
			continue
		}
		tipo := get(r, "Tipo", "")
		if tipo == "" {
			if tipo = tipi[cat]; tipo == "" {
				tipo = Spesa
			}
		}
		out = append(out, Movimento{Data: data, Tipo: strings.TrimSpace(tipo), Categoria: cat,
			Importo: math.Abs(importo), Note: get(r, "Note", ""), Fonte: get(r, "Fonte", FonteManuale),
			Rif: get(r, "Rif", "")})
	}
	return out, nil
}
