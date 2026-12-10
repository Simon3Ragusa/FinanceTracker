package app

// iPhone shortcut: a single generic shortcut (the same for everybody, with no secret inside) that sends
// the expenses to the chat through the user's bot. The QR code with the configuration is disabled: scanned
// with the camera, the iPhone offered to search its text (bot token included) in the browser.

import (
	"strings"

	"FinanceTracker/chat"
	"FinanceTracker/core"
	"FinanceTracker/i18n"
)

// docURL: a guide in docs/ on GitHub, in the language of the app (key: its file name per language).
func docURL(key string) string {
	return "https://github.com/" + Repository + "/blob/main/docs/" + i18n.T(key)
}

// Guide to the shortcut (recipe and link to add it to the iPhone), in the language of the app.
func shortcutGuide() string { return docURL("doc.shortcut") }

type Shortcut struct {
	Configured bool   `json:"configured"`
	Bot        string `json:"bot"`
	Guide      string `json:"guide"`
}

func (a *App) shortcutStatus() (*Shortcut, error) {
	s := a.svc.Settings
	cr := &Shortcut{Guide: shortcutGuide(), Bot: s.BotUsername}
	if s.BotToken == "" || s.Channel == 0 {
		return cr, nil
	}
	cr.Configured = true
	return cr, nil
}

// Shortcut: status of the bot.
func (a *App) Shortcut() (*Shortcut, error) {
	release, err := a.acquire()
	defer release()
	if err != nil {
		return nil, err
	}
	return a.shortcutStatus()
}

// ConfigureShortcut connects the bot created with BotFather: adds it to the expenses chat (or to a new
// channel), tries to write there and saves the token.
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
