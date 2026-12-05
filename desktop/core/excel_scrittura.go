package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// Scrittura di un estratto mensile nello stesso formato della versione Python (excel_store.py):
// Riepilogo (KPI, totali per categoria, torta, settimane x categorie), Sett 1..N, Movimenti.
// Riepilogo e matrici usano formule SUMIFS sul foglio Movimenti, così restano giuste anche se
// l'utente modifica i movimenti a mano in Excel.

// ErrFileBloccato: l'estratto è aperto in Excel e non si può sovrascrivere.
var ErrFileBloccato = errors.New("file bloccato")

type FileBloccato struct{ Nome string }

func (e FileBloccato) Error() string {
	return fmt.Sprintf("Impossibile scrivere «%s»: chiudi il file in Excel e riprova.", e.Nome)
}
func (e FileBloccato) Unwrap() error { return ErrFileBloccato }

var paletteExcel = []string{"#4E79A7", "#F28E2B", "#59A14F", "#E15759", "#76B7B2", "#EDC948",
	"#B07AA1", "#FF9DA7", "#9C755F", "#BAB0AC", "#86BCB6", "#D37295"}

const (
	fmtEuro = `#,##0.00 "€";[Red]-#,##0.00 "€"`
	fmtPct  = "0.0%"
	cData   = "Movimenti!$B:$B"
	cTipo   = "Movimenti!$E:$E"
	cCat    = "Movimenti!$F:$F"
	cImp    = "Movimenti!$G:$G"
	blu     = "1F3A5F"
)

// SerialeExcel: data e ora (di orologio) come numero seriale di Excel.
func SerialeExcel(t time.Time) float64 {
	u := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
	return u.Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)).Hours() / 24
}

// ------------------------------------------------------------------ stili

type stile struct {
	bold, italic, testata, bordo bool
	numFmt                       string
	fill                         string
	colore                       string
	size                         float64
}

type scrittore struct {
	f     *excelize.File
	stili map[stile]int
	err   error
}

func (w *scrittore) id(s stile) int {
	if id, ok := w.stili[s]; ok {
		return id
	}
	st := &excelize.Style{Font: &excelize.Font{Bold: s.bold, Italic: s.italic, Color: s.colore, Size: s.size}}
	if s.testata {
		st.Font.Bold, st.Font.Color = true, "FFFFFF"
		st.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{blu}}
		st.Alignment = &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true}
	}
	if s.fill != "" {
		st.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{s.fill}}
	}
	if s.bordo {
		st.Border = []excelize.Border{{Type: "bottom", Color: "BFBFBF", Style: 1}}
	}
	if s.numFmt != "" {
		f := s.numFmt
		st.CustomNumFmt = &f
	}
	id, err := w.f.NewStyle(st)
	if err != nil && w.err == nil {
		w.err = err
	}
	w.stili[s] = id
	return id
}

func cella(col, riga int) string {
	c, _ := excelize.CoordinatesToCellName(col, riga)
	return c
}

func lettera(col int) string {
	c, _ := excelize.ColumnNumberToName(col)
	return c
}

func (w *scrittore) val(sh string, col, riga int, v any, s stile) {
	c := cella(col, riga)
	if err := w.f.SetCellValue(sh, c, v); err != nil && w.err == nil {
		w.err = err
	}
	if s != (stile{}) {
		w.f.SetCellStyle(sh, c, c, w.id(s))
	}
}

func (w *scrittore) formula(sh string, col, riga int, formula string, s stile) {
	c := cella(col, riga)
	if err := w.f.SetCellFormula(sh, c, formula); err != nil && w.err == nil {
		w.err = err
	}
	if s != (stile{}) {
		w.f.SetCellStyle(sh, c, c, w.id(s))
	}
}

func (w *scrittore) stile(sh string, col, riga int, s stile) {
	c := cella(col, riga)
	w.f.SetCellStyle(sh, c, c, w.id(s))
}

func (w *scrittore) testata(sh string, riga int, valori []string, col int) {
	for i, v := range valori {
		w.val(sh, col+i, riga, v, stile{testata: true})
	}
}

func (w *scrittore) larghezza(sh string, col int, l float64) {
	c := lettera(col)
	w.f.SetColWidth(sh, c, c, l)
}

// ------------------------------------------------------------------ formule

func sumifs(criteri ...string) string {
	return "SUMIFS(" + cImp + "," + strings.Join(criteri, ",") + ")"
}

func rangeDate(d0, d1Escluso time.Time) string {
	return fmt.Sprintf(`%s,">="&DATE(%d,%d,%d),%s,"<"&DATE(%d,%d,%d)`, cData, d0.Year(), int(d0.Month()), d0.Day(),
		cData, d1Escluso.Year(), int(d1Escluso.Month()), d1Escluso.Day())
}

func virgolette(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

// categorieDelMese: categorie configurate + quelle presenti nei dati ma non più in configurazione.
func categorieDelMese(movs []Movimento, categorie []Categoria) []Categoria {
	out := append([]Categoria(nil), categorie...)
	noti := map[string]bool{}
	for _, c := range categorie {
		noti[c.Nome] = true
	}
	for _, m := range movs {
		if !noti[m.Categoria] {
			out = append(out, Categoria{Nome: m.Categoria, Tipo: m.Tipo, Alias: []string{}})
			noti[m.Categoria] = true
		}
	}
	return out
}

// ScriviMese riscrive l'estratto del mese (atomico: file temporaneo + rinomina).
func ScriviMese(path string, am AnnoMese, movimenti []Movimento, categorie []Categoria, adesso time.Time) error {
	movs := append([]Movimento(nil), movimenti...)
	sort.SliceStable(movs, func(i, j int) bool { return movs[i].Data.Before(movs[j].Data) })
	cats := categorieDelMese(movs, categorie)
	var spese, guadagni []Categoria
	colori := map[string]string{}
	for i, c := range cats {
		colori[c.Nome] = paletteExcel[i%len(paletteExcel)]
		if c.Tipo == Spesa {
			spese = append(spese, c)
		} else if c.Tipo == Guadagno {
			guadagni = append(guadagni, c)
		}
	}
	settimane := SettimaneDelMese(am)

	f := excelize.NewFile()
	defer f.Close()
	w := &scrittore{f: f, stili: map[stile]int{}}
	f.SetSheetName("Sheet1", "Riepilogo")
	w.riepilogo(am, movs, spese, guadagni, colori, settimane, adesso)
	for _, s := range settimane {
		nome := fmt.Sprintf("Sett %d", s.N)
		f.NewSheet(nome)
		w.settimana(nome, s, movs, spese)
	}
	f.NewSheet("Movimenti")
	w.movimenti(movs)
	vero := true
	f.SetCalcProps(&excelize.CalcPropsOptions{FullCalcOnLoad: &vero})
	f.SetActiveSheet(0)
	// l'intervallo usato va scritto giusto: openpyxl in sola lettura (la versione Python) si fida di quello
	for _, sh := range f.GetSheetList() {
		righe, _ := f.GetRows(sh, excelize.Options{RawCellValue: true})
		colonne := 1
		for _, r := range righe {
			colonne = max(colonne, len(r))
		}
		f.SetSheetDimension(sh, "A1:"+cella(colonne, max(len(righe), 1)))
	}
	if w.err != nil {
		return w.err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := strings.TrimSuffix(path, ".xlsx") + ".tmp.xlsx"
	if err := f.SaveAs(tmp); err != nil {
		return err
	}
	os.Chmod(tmp, 0o600) // dati personali: leggibili solo dall'utente
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return FileBloccato{filepath.Base(path)}
	}
	return nil
}

func (w *scrittore) riepilogo(am AnnoMese, movs []Movimento, spese, guadagni []Categoria, colori map[string]string,
	settimane []Settimana, adesso time.Time) {
	const sh = "Riepilogo"
	w.val(sh, 1, 1, "Estratto conto "+NomeMese(am), stile{bold: true, size: 16, colore: blu})
	w.val(sh, 1, 2, "Aggiornato il "+adesso.Format("02/01/2006 15:04"), stile{italic: true, colore: "808080"})

	var escluse []Categoria
	var nomiEscluse []string
	for _, c := range spese {
		if c.EscludiGrafico {
			escluse = append(escluse, c)
			nomiEscluse = append(nomiEscluse, c.Nome)
		}
	}
	kpi := [][2]string{
		{"Totale spese", sumifs(cTipo, virgolette(Spesa))},
		{"Totale guadagni", sumifs(cTipo, virgolette(Guadagno))},
		{"Saldo (guadagni - spese)", "B5-B4"},
	}
	if len(escluse) > 0 {
		var parti []string
		for _, c := range escluse {
			parti = append(parti, sumifs(cCat, virgolette(c.Nome)))
		}
		kpi = append(kpi, [2]string{fmt.Sprintf("Spese fuori grafico (%s)", strings.Join(nomiEscluse, ", ")),
			strings.Join(parti, "+")}, [2]string{"Spese nel grafico", "B4-B7"})
	}
	for i, k := range kpi {
		r := 4 + i
		w.val(sh, 1, r, k[0], stile{bold: true, bordo: true})
		w.formula(sh, 2, r, k[1], stile{bold: true, bordo: true, numFmt: fmtEuro})
	}

	// totali per categoria
	r0 := 10
	w.testata(sh, r0, []string{"Categoria", "Tipo", "Totale", "% sulle spese", "Nel grafico"}, 1)
	r := r0 + 1
	for _, c := range append(append([]Categoria(nil), spese...), guadagni...) {
		w.val(sh, 1, r, c.Nome, stile{})
		w.val(sh, 2, r, c.Tipo, stile{})
		w.formula(sh, 3, r, sumifs(cCat, fmt.Sprintf("A%d", r)), stile{numFmt: fmtEuro})
		if c.Tipo == Spesa {
			w.formula(sh, 4, r, fmt.Sprintf("IF($B$4=0,0,C%d/$B$4)", r), stile{numFmt: fmtPct})
			nel := "sì"
			if c.EscludiGrafico {
				nel = "no"
			}
			w.val(sh, 5, r, nel, stile{})
		}
		r++
	}
	fineCat := r - 1

	// dati e torta: solo spese incluse e con importo > 0
	totali := map[string]float64{}
	for _, m := range movs {
		if m.Tipo == Spesa {
			totali[m.Categoria] += m.Importo
		}
	}
	var nelGrafico []Categoria
	for _, c := range spese {
		if !c.EscludiGrafico && totali[c.Nome] > 0 {
			nelGrafico = append(nelGrafico, c)
		}
	}
	w.testata(sh, r0, []string{"Grafico", "Totale"}, 8)
	for i, c := range nelGrafico {
		rr := r0 + 1 + i
		w.val(sh, 8, rr, c.Nome, stile{})
		w.formula(sh, 9, rr, sumifs(cCat, fmt.Sprintf("H%d", rr)), stile{numFmt: fmtEuro})
	}
	if len(nelGrafico) > 0 {
		titolo := "Spese " + NomeMese(am)
		if len(escluse) > 0 {
			titolo += " (escl. " + strings.Join(nomiEscluse, ", ") + ")"
		}
		var punti []excelize.ChartDataPoint
		for i, c := range nelGrafico {
			punti = append(punti, excelize.ChartDataPoint{Index: i,
				Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{strings.TrimPrefix(colori[c.Nome], "#")}}})
		}
		ultima := r0 + len(nelGrafico)
		err := w.f.AddChart(sh, "K2", &excelize.Chart{
			Type: excelize.Pie,
			Series: []excelize.ChartSeries{{
				Name:       fmt.Sprintf("Riepilogo!$I$%d", r0),
				Categories: fmt.Sprintf("Riepilogo!$H$%d:$H$%d", r0+1, ultima),
				Values:     fmt.Sprintf("Riepilogo!$I$%d:$I$%d", r0+1, ultima),
				DataPoint:  punti,
			}},
			Title:     excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: titolo}}},
			PlotArea:  excelize.ChartPlotArea{ShowPercent: true},
			Legend:    excelize.ChartLegend{Position: "right"},
			Dimension: excelize.ChartDimension{Width: 567, Height: 340},
		})
		if err != nil && w.err == nil {
			w.err = err
		}
	} else {
		w.val(sh, 8, r0+1, "Nessuna spesa da mostrare", stile{italic: true, colore: "808080"})
	}

	// settimane x categorie
	rs := max(fineCat+3, r0+len(nelGrafico)+3, 22)
	w.val(sh, 1, rs-1, "Spese per settimana", stile{bold: true, size: 12, colore: blu})
	intest := []string{"Settimana", "Periodo"}
	for _, c := range spese {
		intest = append(intest, c.Nome)
	}
	w.testata(sh, rs, append(intest, "Tot. spese", "Guadagni", "Saldo"), 1)
	nc := len(spese)
	euro := stile{numFmt: fmtEuro}
	for i, s := range settimane {
		r := rs + 1 + i
		rng := rangeDate(s.Inizio, s.Fine.AddDate(0, 0, 1))
		w.val(sh, 1, r, fmt.Sprintf("Sett %d", s.N), stile{bold: true})
		w.val(sh, 2, r, s.Inizio.Format("02/01")+" – "+s.Fine.Format("02/01"), stile{})
		for j, c := range spese {
			w.formula(sh, 3+j, r, sumifs(cCat, virgolette(c.Nome), rng), euro)
		}
		ct, cg := 3+nc, 4+nc
		if nc > 0 {
			w.formula(sh, ct, r, fmt.Sprintf("SUM(%s%d:%s%d)", lettera(3), r, lettera(2+nc), r), euro)
		} else {
			w.formula(sh, ct, r, "0", euro)
		}
		w.formula(sh, cg, r, sumifs(cTipo, virgolette(Guadagno), rng), euro)
		w.formula(sh, cg+1, r, fmt.Sprintf("%s%d-%s%d", lettera(cg), r, lettera(ct), r), euro)
	}
	rt := rs + 1 + len(settimane)
	for col := 1; col < 6+nc; col++ {
		w.stile(sh, col, rt, stile{fill: "F2F2F2"})
	}
	w.val(sh, 1, rt, "Totale", stile{bold: true, fill: "F2F2F2"})
	for col := 3; col < 6+nc; col++ {
		L := lettera(col)
		w.formula(sh, col, rt, fmt.Sprintf("SUM(%s%d:%s%d)", L, rs+1, L, rt-1),
			stile{bold: true, numFmt: fmtEuro, fill: "F2F2F2"})
	}

	w.larghezza(sh, 1, 42)
	w.larghezza(sh, 2, 16)
	for col := 3; col < 6+nc; col++ {
		w.larghezza(sh, col, 14)
	}
	w.larghezza(sh, 8, 18)
	w.f.SetRowHeight(sh, rs, 32)
}

func (w *scrittore) settimana(sh string, s Settimana, movs []Movimento, spese []Categoria) {
	w.val(sh, 1, 1, fmt.Sprintf("Settimana %d · %s %s – %s %s", s.N, GiornoSettimana(s.Inizio), s.Inizio.Format("02/01"),
		GiornoSettimana(s.Fine), s.Fine.Format("02/01/2006")), stile{bold: true, size: 14, colore: blu})
	nc := len(spese)
	intest := []string{"Giorno", "Data"}
	for _, c := range spese {
		intest = append(intest, c.Nome)
	}
	w.testata(sh, 3, append(intest, "Tot. spese", "Guadagni"), 1)
	euro := stile{numFmt: fmtEuro}
	n := giorni(s.Inizio, s.Fine) + 1
	for i := 0; i < n; i++ {
		g := s.Inizio.AddDate(0, 0, i)
		r := 4 + i
		rng := rangeDate(g, g.AddDate(0, 0, 1))
		w.val(sh, 1, r, GiornoSettimana(g), stile{bold: true})
		w.val(sh, 2, r, SerialeExcel(g), stile{numFmt: "dd/mm/yyyy"})
		for j, c := range spese {
			w.formula(sh, 3+j, r, sumifs(cCat, virgolette(c.Nome), rng), euro)
		}
		if nc > 0 {
			w.formula(sh, 3+nc, r, fmt.Sprintf("SUM(C%d:%s%d)", r, lettera(2+nc), r), euro)
		} else {
			w.formula(sh, 3+nc, r, "0", euro)
		}
		w.formula(sh, 4+nc, r, sumifs(cTipo, virgolette(Guadagno), rng), euro)
	}
	rt := 4 + n
	for col := 1; col < 5+nc; col++ {
		w.stile(sh, col, rt, stile{fill: "F2F2F2"})
	}
	w.val(sh, 1, rt, "Totale", stile{bold: true, fill: "F2F2F2"})
	for col := 3; col < 5+nc; col++ {
		L := lettera(col)
		w.formula(sh, col, rt, fmt.Sprintf("SUM(%s4:%s%d)", L, L, rt-1), stile{bold: true, numFmt: fmtEuro, fill: "F2F2F2"})
	}

	// dettaglio dei movimenti della settimana
	rd := rt + 3
	w.val(sh, 1, rd-1, "Dettaglio movimenti", stile{bold: true, size: 12, colore: blu})
	w.testata(sh, rd, []string{"Giorno", "Data", "Ora", "Tipo", "Categoria", "Importo", "Note", "Fonte"}, 1)
	r := rd + 1
	for _, m := range movs {
		g := Giorno(m.Data)
		if g.Before(s.Inizio) || g.After(s.Fine) {
			continue
		}
		w.val(sh, 1, r, GiornoSettimana(m.Data), stile{})
		w.val(sh, 2, r, SerialeExcel(g), stile{numFmt: "dd/mm/yyyy"})
		w.val(sh, 3, r, m.Data.Format("15:04"), stile{})
		w.val(sh, 4, r, m.Tipo, stile{})
		w.val(sh, 5, r, m.Categoria, stile{})
		imp := stile{numFmt: fmtEuro}
		if m.Tipo == Guadagno {
			imp.colore = "2E7D32"
		}
		w.val(sh, 6, r, m.Importo, imp)
		w.val(sh, 7, r, m.Note, stile{})
		w.val(sh, 8, r, m.Fonte, stile{})
		r++
	}
	if r == rd+1 {
		w.val(sh, 1, r, "Nessun movimento", stile{italic: true, colore: "808080"})
	}

	w.larghezza(sh, 1, 12)
	w.larghezza(sh, 2, 12)
	for col := 3; col < max(5+nc, 9); col++ {
		w.larghezza(sh, col, 14)
	}
	w.larghezza(sh, 7, 24)
	w.f.SetRowHeight(sh, 3, 32)
	w.f.SetPanes(sh, &excelize.Panes{Freeze: true, XSplit: 2, YSplit: 3, TopLeftCell: "C4", ActivePane: "bottomRight"})
}

func (w *scrittore) movimenti(movs []Movimento) {
	const sh = "Movimenti"
	for i, h := range MovCols {
		w.val(sh, 1+i, 1, h, stile{})
	}
	for i, m := range movs {
		r := i + 2
		w.val(sh, 1, r, i+1, stile{})
		w.val(sh, 2, r, SerialeExcel(m.Data), stile{numFmt: "dd/mm/yyyy hh:mm"})
		w.val(sh, 3, r, fmt.Sprintf("Sett %d", SettimanaDi(m.Data)), stile{})
		w.val(sh, 4, r, GiornoSettimana(m.Data), stile{})
		w.val(sh, 5, r, m.Tipo, stile{})
		w.val(sh, 6, r, m.Categoria, stile{})
		w.val(sh, 7, r, m.Importo, stile{numFmt: fmtEuro})
		w.val(sh, 8, r, m.Note, stile{})
		w.val(sh, 9, r, m.Fonte, stile{})
		w.val(sh, 10, r, m.Rif, stile{})
	}
	ultima := max(len(movs)+1, 2)
	strisce := true
	if err := w.f.AddTable(sh, &excelize.Table{Range: fmt.Sprintf("A1:J%d", ultima), Name: "Movimenti",
		StyleName: "TableStyleMedium2", ShowRowStripes: &strisce}); err != nil && w.err == nil {
		w.err = err
	}
	for i, l := range []float64{6, 17, 10, 11, 10, 18, 12, 34, 12, 20} {
		w.larghezza(sh, i+1, l)
	}
	w.f.SetPanes(sh, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
}
