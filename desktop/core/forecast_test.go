package core

import (
	"testing"
	"time"
)

// The forecast needs the balance at the salary that opened the period: set up in the middle of the period
// it waits for the next salary; set up on payday before the salary arrives it is ready at once.
func TestForecastReadyAfterSalary(t *testing.T) {
	cases := []struct {
		name, setup string
		txs         []Transaction
		ready       bool
		before      float64
	}{
		{"set up mid-period", "2026-11-20T10:00", []Transaction{mov("2026-11-13", "Stipendio", 900)}, false, 0},
		{"salary after the setup", "2026-11-01T10:00",
			[]Transaction{mov("2026-11-05", "Spesa", 100), mov("2026-11-13", "Stipendio", 900)}, true, 900},
		{"setup on payday, salary later", "2026-11-13T08:00",
			[]Transaction{mov("2026-11-13T09:00", "Spesa", 50), mov("2026-11-13T12:00", "Stipendio", 900)}, true, 950},
		{"setup on payday, salary already in the balance", "2026-11-13T18:00",
			[]Transaction{mov("2026-11-13T12:00", "Stipendio", 900)}, false, 0},
		{"setup on payday, refund before the salary", "2026-11-13T08:00",
			[]Transaction{mov("2026-11-13T09:00", "Bonifici", 40), mov("2026-11-13T12:00", "Stipendio", 900)}, true, 1040},
		{"setup on payday, salary in the balance, refund later", "2026-11-13T18:00",
			[]Transaction{mov("2026-11-13T12:00", "Stipendio", 900), mov("2026-11-13T19:00", "Bonifici", 40)}, false, 0},
	}
	for _, c := range cases {
		s := emptyService(t)
		st := s.Settings
		st.InitialBalanceDate, st.SalaryCategory = c.setup, "Stipendio"
		if err := s.SaveSettings(st); err != nil {
			t.Fatal(err)
		}
		s.AddTransactions(c.txs)
		start, end := PayPeriod(dt("2026-11-20"), 13, []time.Time{dt("2026-11-13")})
		var txs []Transaction
		for _, ym := range MonthsBetween(start, end) {
			txs = append(txs, s.MonthTransactions(ym)...)
		}
		p := ComputeForecast(dt("2026-11-20"), start, end, txs, s.EstimatedBalance, s.InitialBalanceDate(), nil,
			s.Categories, "Stipendio", dt("2026-11-20"), 0, 0)
		got := 0.0
		if p.BalanceBeforeSalary != nil {
			got = *p.BalanceBeforeSalary
		}
		if p.Ready() != c.ready || got != c.before {
			t.Errorf("%s: ready %v before %v, want %v %v", c.name, p.Ready(), got, c.ready, c.before)
		}
	}
}
