package app

// Comando rapido per iPhone: un solo comando generico (lo stesso per tutti, senza segreti dentro)
// che alla prima apertura inquadra il codice QR mostrato qui: token del bot, chat e categorie.

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"rsc.io/qr"

	"FinanceTracker/chat"
	"FinanceTracker/core"
)

// Guida al comando rapido (ricetta e link per aggiungerlo all'iPhone).
const GuidaComandoRapido = "https://github.com/" + Repository + "/blob/main/docs/comando-rapido.md"

type ComandoRapido struct {
	Configurato bool   `json:"configurato"`
	Bot         string `json:"bot"`
	QR          string `json:"qr"` // immagine PNG (data URL)
	Guida       string `json:"guida"`
}

// configurazione letta dal comando rapido (JSON nel codice QR).
type configurazioneQR struct {
	V         int      `json:"v"`
	Token     string   `json:"token"`
	Chat      string   `json:"chat"`
	Categorie []string `json:"categorie"`
}

// testoQR: la configurazione che il comando rapido legge dal codice.
func testoQR(s core.Settings, categorie []core.Categoria) string {
	conf := configurazioneQR{V: 1, Token: s.BotToken, Chat: strconv.FormatInt(s.Channel, 10)}
	for _, tipo := range []string{core.Spesa, core.Guadagno} { // prima le spese: sono le più frequenti
		for _, c := range categorie {
			// le rettifiche della revisione non sono spese da scegliere a mano
			if c.Tipo == tipo && c.Nome != core.CatSpeseNonRegistrate && c.Nome != core.CatEntrateNonRegistrate {
				conf.Categorie = append(conf.Categorie, c.Nome)
			}
		}
	}
	testo, _ := json.Marshal(conf)
	return string(testo)
}

func (a *App) statoComandoRapido() (*ComandoRapido, error) {
	s := a.svc.Settings
	cr := &ComandoRapido{Guida: GuidaComandoRapido, Bot: s.BotUsername}
	if s.BotToken == "" || s.Channel == 0 {
		return cr, nil
	}
	codice, err := qr.Encode(testoQR(s, a.svc.Categorie), qr.M)
	if err != nil {
		return nil, err
	}
	codice.Scale = 8
	cr.Configurato = true
	cr.QR = "data:image/png;base64," + base64.StdEncoding.EncodeToString(codice.PNG())
	return cr, nil
}

// ComandoRapido: stato e codice QR (se il bot è già collegato).
func (a *App) ComandoRapido() (*ComandoRapido, error) {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return nil, err
	}
	return a.statoComandoRapido()
}

// ConfiguraComandoRapido collega il bot creato con BotFather: lo fa entrare nella chat delle spese
// (o in un canale nuovo), prova a scriverci e salva il token per il codice QR.
func (a *App) ConfiguraComandoRapido(token string, nuovoCanale bool) (*ComandoRapido, error) {
	token = strings.TrimSpace(token)
	bot, err := chat.InfoBot(token)
	if err != nil {
		return nil, err
	}
	if a.tg == nil || !a.tg.Configurato() {
		return nil, errors.New("collega prima Telegram (qui sopra): serve per preparare la chat del bot")
	}
	ch, err := a.tg.CollegaBot(bot, nuovoCanale, "Spese FinanceTracker")
	if err != nil {
		return nil, err
	}
	if nuovoCanale {
		if err := a.TelegramScegliChat(ch.ID); err != nil {
			return nil, err
		}
	}
	if err := chat.ScriviComeBot(token, ch.ID, core.PrefissoLog+" Comando rapido collegato: le spese dall'iPhone arriveranno qui."); err != nil {
		return nil, errors.New("il bot è nella chat ma non riesce a scriverci (" + err.Error() + "): controlla che sia amministratore")
	}
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return nil, err
	}
	s := a.svc.Settings
	s.BotToken, s.BotUsername = token, bot.Username
	if err := a.svc.SalvaSettings(s); err != nil {
		return nil, err
	}
	return a.statoComandoRapido()
}

// ScollegaComandoRapido dimentica il token del bot (il bot resta su Telegram: si cancella da BotFather).
func (a *App) ScollegaComandoRapido() error {
	sblocca, err := a.blocca()
	defer sblocca()
	if err != nil {
		return err
	}
	s := a.svc.Settings
	s.BotToken, s.BotUsername = "", ""
	return a.svc.SalvaSettings(s)
}
