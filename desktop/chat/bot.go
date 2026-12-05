package chat

// Bot di Telegram per il comando rapido dell'iPhone: il telefono manda le spese con le API dei bot
// (basta il token di BotFather), l'app le legge dalla stessa chat con l'account dell'utente.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/tg"
)

var reToken = regexp.MustCompile(`^\d{5,12}:[A-Za-z0-9_-]{30,50}$`)

// TokenValido: il formato dei token di BotFather (123456789:AA...).
func TokenValido(token string) bool { return reToken.MatchString(token) }

var apiBot = "https://api.telegram.org"

type Bot struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Nome     string `json:"first_name"`
}

func chiamaBot(token, metodo string, parametri any, risultato any) error {
	corpo, _ := json.Marshal(parametri)
	ctx, annulla := context.WithTimeout(context.Background(), 20*time.Second)
	defer annulla()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiBot+"/bot"+token+"/"+metodo, bytes.NewReader(corpo))
	if err != nil {
		return errors.New("token del bot non valido")
	}
	req.Header.Set("Content-Type", "application/json")
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return errors.New("non riesco a contattare Telegram (sei online?)")
	}
	defer r.Body.Close()
	var out struct {
		OK          bool            `json:"ok"`
		Descrizione string          `json:"description"`
		Risultato   json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(r.Body).Decode(&out); err != nil {
		return fmt.Errorf("risposta di Telegram non valida (%s)", r.Status)
	}
	if !out.OK {
		if r.StatusCode == http.StatusUnauthorized || r.StatusCode == http.StatusNotFound {
			return errors.New("Telegram non riconosce questo token: copialo di nuovo da BotFather")
		}
		return fmt.Errorf("Telegram: %s", out.Descrizione)
	}
	if risultato != nil {
		return json.Unmarshal(out.Risultato, risultato)
	}
	return nil
}

// InfoBot controlla il token e restituisce il bot.
func InfoBot(token string) (Bot, error) {
	var b Bot
	if !TokenValido(token) {
		return b, errors.New("il token non sembra quello di BotFather (es. 123456789:AAH…): copialo di nuovo")
	}
	err := chiamaBot(token, "getMe", map[string]any{}, &b)
	if err == nil && b.Username == "" {
		err = errors.New("questo token non è di un bot")
	}
	return b, err
}

// ScriviComeBot manda un messaggio nella chat con il bot (prova che il comando rapido funzionerà).
func ScriviComeBot(token string, chatID int64, testo string) error {
	return chiamaBot(token, "sendMessage", map[string]any{"chat_id": strconv.FormatInt(chatID, 10), "text": testo}, nil)
}

// già fatto: errori di Telegram che vogliono dire «è già così».
func giaFatto(err error) bool {
	if err == nil {
		return true
	}
	s := err.Error()
	return strings.Contains(s, "USER_ALREADY_PARTICIPANT") || strings.Contains(s, "RIGHTS_NOT_MODIFIED") ||
		strings.Contains(s, "BOT_ALREADY")
}

// CollegaBot fa entrare il bot nella chat delle spese (o in un canale nuovo creato con l'account
// dell'utente) con il permesso di scrivere. Restituisce la chat usata.
func (c *Client) CollegaBot(bot Bot, nuovoCanale bool, titolo string) (Chat, error) {
	var ch Chat
	err := c.conCtx(func(ctx context.Context) error {
		s, err := c.cl.Auth().Status(ctx)
		if err != nil {
			return err
		}
		if !s.Authorized {
			return ErrNonAutenticato
		}
		if nuovoCanale {
			up, err := c.api.ChannelsCreateChannel(ctx, &tg.ChannelsCreateChannelRequest{Broadcast: true, Title: titolo,
				About: "Spese per FinanceTracker: le scrive il comando rapido dell'iPhone"})
			if err != nil {
				return fmt.Errorf("non riesco a creare il canale: %w", err)
			}
			var chats []tg.ChatClass
			switch u := up.(type) {
			case *tg.Updates:
				chats = u.Chats
			case *tg.UpdatesCombined:
				chats = u.Chats
			}
			for _, x := range chats {
				if k, ok := x.(*tg.Channel); ok {
					ch = Chat{-1000000000000 - k.ID, k.Title, "canale", &tg.InputPeerChannel{ChannelID: k.ID, AccessHash: k.AccessHash}}
				}
			}
			if ch.peer == nil {
				return errors.New("canale creato, ma Telegram non l'ha restituito: sceglilo dall'elenco delle chat")
			}
		} else {
			if c.set.Channel == 0 {
				return errors.New("scegli prima la chat delle spese (o fai creare un canale nuovo)")
			}
			if ch, err = c.trovaChat(ctx, c.set.Channel); err != nil {
				return err
			}
		}

		r, err := c.api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: bot.Username})
		if err != nil {
			return fmt.Errorf("non trovo il bot @%s: %w", bot.Username, err)
		}
		var utente *tg.InputUser
		for _, u := range r.Users {
			if u, ok := u.(*tg.User); ok && u.ID == bot.ID {
				utente = &tg.InputUser{UserID: u.ID, AccessHash: u.AccessHash}
			}
		}
		if utente == nil {
			return fmt.Errorf("non trovo il bot @%s", bot.Username)
		}

		switch p := ch.peer.(type) {
		case *tg.InputPeerChannel:
			canale := &tg.InputChannel{ChannelID: p.ChannelID, AccessHash: p.AccessHash}
			if ch.Tipo == "canale" { // in un canale scrive solo chi è amministratore
				_, err = c.api.ChannelsEditAdmin(ctx, &tg.ChannelsEditAdminRequest{Channel: canale, UserID: utente,
					AdminRights: tg.ChatAdminRights{PostMessages: true}})
			} else {
				_, err = c.api.ChannelsInviteToChannel(ctx, &tg.ChannelsInviteToChannelRequest{Channel: canale,
					Users: []tg.InputUserClass{utente}})
			}
		case *tg.InputPeerChat:
			_, err = c.api.MessagesAddChatUser(ctx, &tg.MessagesAddChatUserRequest{ChatID: p.ChatID, UserID: utente})
		default:
			return errors.New("il bot non può scrivere in una chat privata o nei Messaggi salvati: fai creare un canale nuovo")
		}
		if !giaFatto(err) {
			return fmt.Errorf("non riesco ad aggiungere il bot alla chat «%s» (serve essere amministratore): %w", ch.Nome, err)
		}
		return nil
	})
	return ch, err
}
