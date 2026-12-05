// Package core è il cuore di FinanceTracker: legge e scrive gli stessi file della versione Python
// (estratti Excel mensili e JSON di configurazione) e fa tutti i calcoli (saldo, budget, previsione,
// revisioni). Non sa nulla dell'interfaccia.
package core

import (
	"fmt"
	"time"
)

const (
	Spesa    = "Spesa"
	Guadagno = "Guadagno"

	FonteFisso    = "Costo fisso"
	FonteManuale  = "Manuale"
	FonteTelegram = "Telegram"
)

// Movimento è una riga del foglio Movimenti di un estratto.
type Movimento struct {
	Data      time.Time
	Tipo      string // Spesa | Guadagno
	Categoria string
	Importo   float64 // sempre positivo: il segno lo dà Tipo
	Note      string
	Fonte     string // Telegram | Costo fisso | Manuale | Rettifica | Banca
	Rif       string // chiave univoca: "TG-<id>", "FIX-<id>-<YYYYMM>", "MAN-...", "ADJ-..."
}

// Valore è l'importo con segno: negativo per le spese.
func (m Movimento) Valore() float64 {
	if m.Tipo == Spesa {
		return -m.Importo
	}
	return m.Importo
}

func (m Movimento) Mese() AnnoMese { return AnnoMese{m.Data.Year(), int(m.Data.Month())} }

// AnnoMese identifica un estratto mensile.
type AnnoMese struct{ Anno, Mese int }

func (a AnnoMese) Prima(b AnnoMese) bool {
	return a.Anno < b.Anno || (a.Anno == b.Anno && a.Mese < b.Mese)
}
func (a AnnoMese) Dopo() AnnoMese {
	if a.Mese == 12 {
		return AnnoMese{a.Anno + 1, 1}
	}
	return AnnoMese{a.Anno, a.Mese + 1}
}
func (a AnnoMese) Precedente() AnnoMese {
	if a.Mese == 1 {
		return AnnoMese{a.Anno - 1, 12}
	}
	return AnnoMese{a.Anno, a.Mese - 1}
}
func (a AnnoMese) Chiave() string { return fmt.Sprintf("%04d-%02d", a.Anno, a.Mese) }
func (a AnnoMese) Giorni() int {
	return time.Date(a.Anno, time.Month(a.Mese)+1, 0, 0, 0, 0, 0, time.Local).Day()
}

// MesiTra elenca i mesi da quello di d0 a quello di d1 compresi.
func MesiTra(d0, d1 time.Time) []AnnoMese {
	var out []AnnoMese
	fine := AnnoMese{d1.Year(), int(d1.Month())}
	for am := (AnnoMese{d0.Year(), int(d0.Month())}); !fine.Prima(am); am = am.Dopo() {
		out = append(out, am)
	}
	return out
}

// Giorno restituisce la mezzanotte (ora locale) del giorno di t.
func Giorno(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// GiornoNelMese: il giorno `g` del mese, riportato all'ultimo giorno se il mese è più corto.
func GiornoNelMese(am AnnoMese, g int) time.Time {
	g = max(1, min(g, am.Giorni()))
	return time.Date(am.Anno, time.Month(am.Mese), g, 0, 0, 0, 0, time.Local)
}

// FineGiornata: l'ultimo istante del giorno (come datetime.max.time() in Python).
func FineGiornata(t time.Time) time.Time {
	return Giorno(t).Add(24*time.Hour - time.Microsecond)
}
