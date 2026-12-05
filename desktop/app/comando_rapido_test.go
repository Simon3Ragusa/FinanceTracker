package app

import (
	"testing"

	"FinanceTracker/core"
)

func TestTestoQR(t *testing.T) {
	s := core.Settings{BotToken: "123456789:AAFinto", Channel: -1001234567890}
	cats := []core.Categoria{
		{Nome: "Stipendio", Tipo: core.Guadagno}, {Nome: "Spesa", Tipo: core.Spesa},
		{Nome: core.CatSpeseNonRegistrate, Tipo: core.Spesa}, {Nome: "Cibo fuori", Tipo: core.Spesa},
	}
	atteso := `{"v":1,"token":"123456789:AAFinto","chat":"-1001234567890","categorie":["Spesa","Cibo fuori","Stipendio"]}`
	if got := testoQR(s, cats); got != atteso {
		t.Errorf("testoQR:\n %s\natteso\n %s", got, atteso)
	}
}
