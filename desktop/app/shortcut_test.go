package app

import (
	"testing"

	"FinanceTracker/core"
)

func TestQRText(t *testing.T) {
	s := core.Settings{BotToken: "123456789:AAFinto", Channel: -1001234567890}
	cats := []core.Category{
		{Name: "Stipendio", Type: core.Income}, {Name: "Spesa", Type: core.Expense},
		{Name: core.UnrecordedExpenses(), Type: core.Expense}, {Name: "Cibo fuori", Type: core.Expense},
		{Name: "Unrecorded expenses", Type: core.Expense},
	}
	want := `{"v":1,"token":"123456789:AAFinto","chat":"-1001234567890","categorie":["Spesa","Cibo fuori","Stipendio"]}`
	if got := qrText(s, cats); got != want {
		t.Errorf("qrText:\n %s\nwant\n %s", got, want)
	}
}
