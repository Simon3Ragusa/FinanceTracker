package core

import (
	"testing"
	"time"
)

// Gli esempi di LEGGIMI-MAC.md devono essere letti come scritto lì.
func TestEsempiGuida(t *testing.T) {
	cats := append([]Categoria(nil), CategoriePredefinite...)
	for testo, atteso := range map[string]float64{
		"Cibo fuori, 12,50, pizza":   12.5,
		"spesa, 23.40, supermercato": 23.4,
		"Stipendio, 1500":            1500,
		"Spesa; 12,50; pane":         12.5,
	} {
		p := ParseMessaggio(1, time.Now(), testo, cats)
		if p.Errore != "" || p.Categoria == nil || p.Importo != atteso {
			t.Errorf("%q: %+v", testo, p)
		}
	}
}

// Il comando rapido per iPhone compone "categoria, importo, note" con l'importo nel formato italiano
// (virgola per i decimali, a volte il punto per le migliaia) e le note anche vuote.
func TestComandoRapidoIPhone(t *testing.T) {
	cats := append([]Categoria(nil), CategoriePredefinite...)
	for testo, atteso := range map[string]struct {
		imp  float64
		note string
	}{
		"Spesa, 12,5, pane":           {12.5, "pane"},
		"Spesa, 12,50, ":              {12.5, ""},
		"Spesa, 12, ":                 {12, ""},
		"Trasporti/Viaggi, 3, metro":  {3, "metro"},
		"Stipendio, 1.500, ":          {1500, ""},
		"Stipendio, 1.500,75, giugno": {1500.75, "giugno"},
		"Stipendio, 1500,75, ":        {1500.75, ""},
		"Spesa, 2.345.678, ":          {2345678, ""},
		"Spesa, 23.40, supermercato":  {23.4, "supermercato"},
		"Spesa, 12, 10 uova e latte":  {12, "10 uova e latte"},
	} {
		p := ParseMessaggio(1, time.Now(), testo, cats)
		if p.Errore != "" || p.Categoria == nil || p.Importo != atteso.imp || p.Note != atteso.note {
			t.Errorf("%q: importo %v note %q errore %q (atteso %v %q)", testo, p.Importo, p.Note, p.Errore, atteso.imp, atteso.note)
		}
	}
}
