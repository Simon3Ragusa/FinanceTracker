package chat

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"FinanceTracker/i18n"
)

// Fake Bot API: no call to the real Telegram.
func TestFakeBot(t *testing.T) {
	const good = "123456789:AAFintoFintoFintoFintoFintoFinto12345"
	var sent map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bot" + good + "/getMe":
			w.Write([]byte(`{"ok":true,"result":{"id":42,"is_bot":true,"first_name":"Prova","username":"prova_bot"}}`))
		case "/bot" + good + "/sendMessage":
			json.NewDecoder(r.Body).Decode(&sent)
			w.Write([]byte(`{"ok":true,"result":{}}`))
		default:
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"ok":false,"description":"Unauthorized"}`))
		}
	}))
	defer srv.Close()
	botAPI = srv.URL
	i18n.Set(i18n.English)
	defer i18n.Set(i18n.Italian)

	b, err := BotInfo(good)
	if err != nil || b.ID != 42 || b.Username != "prova_bot" {
		t.Fatalf("InfoBot: %+v %v", b, err)
	}
	if _, err := BotInfo("123456789:AAAltroAltroAltroAltroAltroAltro9999"); err == nil || !strings.Contains(err.Error(), "does not recognise") {
		t.Errorf("token rejected: %v", err)
	}
	if _, err := BotInfo("not a token"); err == nil {
		t.Error("wrong format accepted")
	}
	if err := SendAsBot(good, -1001234567890, "hello"); err != nil || sent["chat_id"] != "-1001234567890" || sent["text"] != "hello" {
		t.Errorf("ScriviComeBot: %v %v", sent, err)
	}
}
