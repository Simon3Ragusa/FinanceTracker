package core

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"FinanceTracker/i18n"
)

// Parsing of the Telegram messages in the format `Category, amount[, note]`.

const (
	MarkExported = "✅"
	MarkRejected = "❌"
	LogPrefix    = "📒" // messages written by the app: the export ignores them
	CmdPrefix    = "/" // commands for the app (/balance...): the export ignores them
)

type RawMessage struct {
	ID   int64
	Date time.Time // local time
	Text string
}

type ParsedMessage struct {
	MsgID           int64     `json:"msg_id"`
	Date            time.Time `json:"-"`
	Text            string    `json:"text"`
	WrittenCategory string    `json:"written_category"`
	Amount          float64   `json:"amount"`
	Note            string    `json:"note"`
	Category        *Category `json:"-"` // nil = unknown category
	Error           string    `json:"error"`
}

var (
	reSpaces    = regexp.MustCompile(`\s+`)
	reInteger   = regexp.MustCompile(`^[+-]?(\d+|\d{1,3}(\.\d{3})+)$`) // also with the thousands dot: 1.500
	reCents     = regexp.MustCompile(`^\d{1,2}$`)
	reThousands = regexp.MustCompile(`^[+-]?\d{1,3}(\.\d{3})+$`)
	// English: 1,500 and 1,500.75 (the comma groups thousands)
	reThousandsEN = regexp.MustCompile(`^[+-]?\d{1,3}(,\d{3})+(\.\d{1,2})?$`)
	reGroupEN     = regexp.MustCompile(`^\d{3}(\.\d{1,2})?$`)
)

func Normalize(s string) string {
	return reSpaces.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), " ")
}

func FindCategory(name string, categories []Category) *Category {
	k := Normalize(name)
	for i := range categories {
		c := &categories[i]
		if k == Normalize(c.Name) {
			return c
		}
		for _, a := range c.Aliases {
			if k == Normalize(a) {
				return c
			}
		}
	}
	return nil
}

func parseAmount(s string) (float64, error) {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "€", ""), " ", "")
	// Italian format: comma for decimals, dot for thousands (1.500 = one thousand five hundred, 1.500,75).
	// A lone dot is decimal (23.40), except groups of three digits (1.500): nobody writes €1.5 that way.
	// English format: comma for thousands (1,500 = one thousand five hundred, 1,500.75).
	switch {
	case i18n.Lang() == i18n.English && reThousandsEN.MatchString(s):
		s = strings.ReplaceAll(s, ",", "")
	case strings.Contains(s, ","):
		if strings.LastIndex(s, ".") > strings.LastIndex(s, ",") { // 1,234.50 (English style)
			s = strings.ReplaceAll(s, ",", "")
		} else {
			s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
		}
	case reThousands.MatchString(s):
		s = strings.ReplaceAll(s, ".", "")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || strings.ContainsAny(s, "xX") {
		return 0, i18n.Err("err.invalid")
	}
	return math.Abs(v), nil
}

func ParseMessage(id int64, date time.Time, text string, categories []Category) ParsedMessage {
	m := ParsedMessage{MsgID: id, Date: date, Text: text}
	t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(text), MarkExported+MarkRejected))
	sep := ","
	if strings.Contains(t, ";") {
		sep = ";"
	}
	var parts []string
	for _, p := range strings.Split(t, sep) {
		parts = append(parts, strings.TrimSpace(p))
	}
	// "Spesa, 12,50, Esselunga": the second comma is the decimal one
	if sep == "," && len(parts) >= 3 && reInteger.MatchString(parts[1]) && reCents.MatchString(parts[2]) {
		parts = append([]string{parts[0], parts[1] + "," + parts[2]}, parts[3:]...)
	}
	// English "Groceries, 1,500.75, rent": the second comma groups the thousands
	if sep == "," && i18n.Lang() == i18n.English && len(parts) >= 3 && reInteger.MatchString(parts[1]) &&
		len(parts[1]) <= 3 && reGroupEN.MatchString(parts[2]) {
		parts = append([]string{parts[0], parts[1] + "," + parts[2]}, parts[3:]...)
	}
	if len(parts) < 2 || parts[0] == "" {
		m.Error = i18n.T("msg.bad_format")
		return m
	}
	m.WrittenCategory = parts[0]
	amount, err := parseAmount(parts[1])
	if err != nil {
		m.Error = i18n.T("msg.bad_amount", parts[1])
		return m
	}
	m.Amount = amount
	if amount == 0 {
		m.Error = i18n.T("msg.zero_amount")
		return m
	}
	var note []string
	for _, p := range parts[2:] {
		if p != "" {
			note = append(note, p)
		}
	}
	m.Note = strings.Join(note, ", ")
	m.Category = FindCategory(parts[0], categories)
	return m
}
