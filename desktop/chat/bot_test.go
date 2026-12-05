package chat

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Bot API finta: nessuna chiamata a Telegram vero.
func TestBotFinto(t *testing.T) {
	const buono = "123456789:AAFintoFintoFintoFintoFintoFinto12345"
	var inviato map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bot" + buono + "/getMe":
			w.Write([]byte(`{"ok":true,"result":{"id":42,"is_bot":true,"first_name":"Prova","username":"prova_bot"}}`))
		case "/bot" + buono + "/sendMessage":
			json.NewDecoder(r.Body).Decode(&inviato)
			w.Write([]byte(`{"ok":true,"result":{}}`))
		default:
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"ok":false,"description":"Unauthorized"}`))
		}
	}))
	defer srv.Close()
	apiBot = srv.URL

	b, err := InfoBot(buono)
	if err != nil || b.ID != 42 || b.Username != "prova_bot" {
		t.Fatalf("InfoBot: %+v %v", b, err)
	}
	if _, err := InfoBot("123456789:AAAltroAltroAltroAltroAltroAltro9999"); err == nil || !strings.Contains(err.Error(), "non riconosce") {
		t.Errorf("token rifiutato: %v", err)
	}
	if _, err := InfoBot("non è un token"); err == nil {
		t.Error("formato sbagliato accettato")
	}
	if err := ScriviComeBot(buono, -1001234567890, "ciao"); err != nil || inviato["chat_id"] != "-1001234567890" || inviato["text"] != "ciao" {
		t.Errorf("ScriviComeBot: %v %v", inviato, err)
	}
}
