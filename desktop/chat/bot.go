package chat

// Telegram bot for the iPhone shortcut: the phone sends the expenses with the Bot API (the BotFather
// token is enough), the app reads them from the same chat with the user's account.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"FinanceTracker/i18n"
)

var reToken = regexp.MustCompile(`^\d{5,12}:[A-Za-z0-9_-]{30,50}$`)

// ValidToken: the format of the BotFather tokens (123456789:AA...).
func ValidToken(token string) bool { return reToken.MatchString(token) }

var botAPI = "https://api.telegram.org"

type Bot struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"first_name"`
}

func callBot(token, method string, params any, result any) error {
	body, _ := json.Marshal(params)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, botAPI+"/bot"+token+"/"+method, bytes.NewReader(body))
	if err != nil {
		return i18n.Err("bot.bad_token")
	}
	req.Header.Set("Content-Type", "application/json")
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return i18n.Err("bot.offline")
	}
	defer r.Body.Close()
	var out struct {
		OK          bool            `json:"ok"`
		Description string          `json:"description"`
		Result      json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(r.Body).Decode(&out); err != nil {
		return i18n.Errorf("bot.bad_response", r.Status)
	}
	if !out.OK {
		if r.StatusCode == http.StatusUnauthorized || r.StatusCode == http.StatusNotFound {
			return i18n.Err("bot.unknown_token")
		}
		return fmt.Errorf("Telegram: %s", out.Description)
	}
	if result != nil {
		return json.Unmarshal(out.Result, result)
	}
	return nil
}

// BotInfo checks the token and returns the bot.
func BotInfo(token string) (Bot, error) {
	var b Bot
	if !ValidToken(token) {
		return b, i18n.Err("bot.token_format")
	}
	err := callBot(token, "getMe", map[string]any{}, &b)
	if err == nil && b.Username == "" {
		err = i18n.Err("bot.not_a_bot")
	}
	return b, err
}

// SendAsBot sends a message in the chat as the bot (proof that the shortcut will work).
func SendAsBot(token string, chatID int64, text string) error {
	return callBot(token, "sendMessage", map[string]any{"chat_id": strconv.FormatInt(chatID, 10), "text": text}, nil)
}

// alreadyDone: Telegram errors that mean "it is already so".
func alreadyDone(err error) bool {
	if err == nil {
		return true
	}
	s := err.Error()
	return strings.Contains(s, "USER_ALREADY_PARTICIPANT") || strings.Contains(s, "RIGHTS_NOT_MODIFIED") ||
		strings.Contains(s, "BOT_ALREADY")
}

// ConnectBot adds the bot to the expenses chat (or to a new channel created with the user's account)
// with the right to write. Returns the chat used.
func (c *Client) ConnectBot(bot Bot, newChannel bool, title string) (Chat, error) {
	var ch Chat
	err := c.withCtx(func(ctx context.Context) error {
		s, err := c.cl.Auth().Status(ctx)
		if err != nil {
			return err
		}
		if !s.Authorized {
			return ErrNotAuthenticated
		}
		if newChannel {
			up, err := c.api.ChannelsCreateChannel(ctx, &tg.ChannelsCreateChannelRequest{Broadcast: true, Title: title,
				About: i18n.T("bot.channel_about")})
			if err != nil {
				return i18n.Errorf("bot.create_failed", err)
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
					ch = Chat{-1000000000000 - k.ID, k.Title, "channel", &tg.InputPeerChannel{ChannelID: k.ID, AccessHash: k.AccessHash}}
				}
			}
			if ch.peer == nil {
				return i18n.Err("bot.channel_missing")
			}
		} else {
			if c.set.Channel == 0 {
				return i18n.Err("bot.no_chat")
			}
			if ch, err = c.findChat(ctx, c.set.Channel); err != nil {
				return err
			}
		}

		r, err := c.api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: bot.Username})
		if err != nil {
			return i18n.Errorf("bot.not_found_err", bot.Username, err)
		}
		var user *tg.InputUser
		for _, u := range r.Users {
			if u, ok := u.(*tg.User); ok && u.ID == bot.ID {
				user = &tg.InputUser{UserID: u.ID, AccessHash: u.AccessHash}
			}
		}
		if user == nil {
			return i18n.Errorf("bot.not_found", bot.Username)
		}

		switch p := ch.peer.(type) {
		case *tg.InputPeerChannel:
			channel := &tg.InputChannel{ChannelID: p.ChannelID, AccessHash: p.AccessHash}
			if ch.Type == "channel" { // in a channel only admins can write
				_, err = c.api.ChannelsEditAdmin(ctx, &tg.ChannelsEditAdminRequest{Channel: channel, UserID: user,
					AdminRights: tg.ChatAdminRights{PostMessages: true}})
			} else {
				_, err = c.api.ChannelsInviteToChannel(ctx, &tg.ChannelsInviteToChannelRequest{Channel: channel,
					Users: []tg.InputUserClass{user}})
			}
		case *tg.InputPeerChat:
			_, err = c.api.MessagesAddChatUser(ctx, &tg.MessagesAddChatUserRequest{ChatID: p.ChatID, UserID: user})
		default:
			return i18n.Err("bot.private_chat")
		}
		if !alreadyDone(err) {
			return i18n.Errorf("bot.add_failed", ch.Name, err)
		}
		return nil
	})
	return ch, err
}
