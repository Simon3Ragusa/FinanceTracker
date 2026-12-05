package app

// iPhone shortcut: a single generic shortcut (the same for everybody, with no secret inside) that the
// first time it runs scans the QR code shown here: bot token, chat and categories.

import (
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"

	"rsc.io/qr"

	"FinanceTracker/chat"
	"FinanceTracker/core"
	"FinanceTracker/i18n"
)

// Guide to the shortcut (recipe and link to add it to the iPhone), in the language of the app.
func shortcutGuide() string {
	return "https://github.com/" + Repository + "/blob/main/docs/" + i18n.T("doc.shortcut")
}

type Shortcut struct {
	Configured bool   `json:"configured"`
	Bot        string `json:"bot"`
	QR         string `json:"qr"` // PNG image (data URL)
	Guide      string `json:"guide"`
}

// configuration read by the shortcut (JSON in the QR code). The keys are read by the published shortcut:
// they must not change.
type qrConfig struct {
	V          int      `json:"v"`
	Token      string   `json:"token"`
	Chat       string   `json:"chat"`
	Categories []string `json:"categorie"`
}

// qrText: the configuration the shortcut reads from the code.
func qrText(s core.Settings, categories []core.Category) string {
	conf := qrConfig{V: 1, Token: s.BotToken, Chat: strconv.FormatInt(s.Channel, 10)}
	for _, typ := range []string{core.Expense, core.Income} { // expenses first: they are the most frequent
		for _, c := range categories {
			// the adjustments of the review are not expenses to choose by hand
			if c.Type == typ && !core.IsAdjustmentCategory(c.Name) {
				conf.Categories = append(conf.Categories, c.Name)
			}
		}
	}
	text, _ := json.Marshal(conf)
	return string(text)
}

func (a *App) shortcutStatus() (*Shortcut, error) {
	s := a.svc.Settings
	cr := &Shortcut{Guide: shortcutGuide(), Bot: s.BotUsername}
	if s.BotToken == "" || s.Channel == 0 {
		return cr, nil
	}
	code, err := qr.Encode(qrText(s, a.svc.Categories), qr.M)
	if err != nil {
		return nil, err
	}
	code.Scale = 8
	cr.Configured = true
	cr.QR = "data:image/png;base64," + base64.StdEncoding.EncodeToString(code.PNG())
	return cr, nil
}

// Shortcut: status and QR code (if the bot is already connected).
func (a *App) Shortcut() (*Shortcut, error) {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	return a.shortcutStatus()
}

// ConfigureShortcut connects the bot created with BotFather: adds it to the expenses chat (or to a new
// channel), tries to write there and saves the token for the QR code.
func (a *App) ConfigureShortcut(token string, newChannel bool) (*Shortcut, error) {
	token = strings.TrimSpace(token)
	bot, err := chat.BotInfo(token)
	if err != nil {
		return nil, err
	}
	if a.tg == nil || !a.tg.Configured() {
		return nil, i18n.Err("app.telegram_first")
	}
	ch, err := a.tg.ConnectBot(bot, newChannel, i18n.T("bot.channel_title"))
	if err != nil {
		return nil, err
	}
	if newChannel {
		if err := a.TelegramChooseChat(ch.ID); err != nil {
			return nil, err
		}
	}
	if err := chat.SendAsBot(token, ch.ID, core.LogPrefix+" "+i18n.T("bot.connected")); err != nil {
		return nil, i18n.Errorf("bot.cannot_write", err)
	}
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	s := a.svc.Settings
	s.BotToken, s.BotUsername = token, bot.Username
	if err := a.svc.SaveSettings(s); err != nil {
		return nil, err
	}
	return a.shortcutStatus()
}

// DisconnectShortcut forgets the bot token (the bot stays on Telegram: delete it from BotFather).
func (a *App) DisconnectShortcut() error {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return err
	}
	s := a.svc.Settings
	s.BotToken, s.BotUsername = "", ""
	return a.svc.SaveSettings(s)
}
