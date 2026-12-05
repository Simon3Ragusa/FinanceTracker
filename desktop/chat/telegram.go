// Package chat connects the app to the Telegram chat used as the "database" of the expenses (gotd library):
// it reads the new messages, marks them with ✅/❌ and writes the log messages.
//
// The session is a JSON file next to the data (<session_name>.gotd.json). If there is only the session of
// the old Python version (<session_name>.session, Telethon's SQLite) it is converted at the first start,
// so there is no need to log in again.
package chat

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gotd/td/crypto"
	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	_ "modernc.org/sqlite"

	"FinanceTracker/core"
	"FinanceTracker/i18n"
)

var ErrNotAuthenticated = i18n.Err("tg.not_authenticated")

const timeout = 90 * time.Second

// Client is a connection to Telegram kept open while the app runs.
type Client struct {
	home  string
	set   core.Settings
	mu    sync.Mutex
	api   *tg.Client
	cl    *telegram.Client
	stop  context.CancelFunc
	peer  tg.InputPeerClass
	phone string
	hash  string
	user  string
}

func New(home string, s core.Settings) *Client { return &Client{home: home, set: s} }

func (c *Client) path(ext string) string {
	p := c.set.SessionName
	if p == "" {
		p = "sessione_finanze"
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(c.home, p)
	}
	return p + ext
}

// Configured: the credentials of the Telegram app are there (api_id/api_hash from my.telegram.org).
func (c *Client) Configured() bool { return c.set.ApiID != 0 && c.set.ApiHash != "" }

// Close drops the connection (it reopens by itself at the next request).
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.close()
}

func (c *Client) close() {
	if c.stop != nil {
		c.stop()
	}
	c.api, c.cl, c.stop, c.peer = nil, nil, nil, nil
}

// Update applies new settings (e.g. a different chat or credentials).
func (c *Client) Update(s core.Settings) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s.ApiID != c.set.ApiID || s.ApiHash != c.set.ApiHash || s.SessionName != c.set.SessionName {
		c.close()
	}
	if s.Channel != c.set.Channel {
		c.peer = nil
	}
	c.set = s
}

// connect opens the connection (once); call it with c.mu held.
func (c *Client) connect() error {
	if c.api != nil {
		return nil
	}
	if !c.Configured() {
		return i18n.Err("tg.no_credentials")
	}
	if err := c.importTelethon(); err != nil {
		return i18n.Errorf("tg.session_convert", err)
	}
	cl := telegram.NewClient(int(c.set.ApiID), c.set.ApiHash, telegram.Options{
		SessionStorage: &session.FileStorage{Path: c.path(".gotd.json")},
		Device: telegram.DeviceConfig{DeviceModel: "FinanceTracker", SystemVersion: "Windows",
			AppVersion: "2.0", LangCode: i18n.Lang(), SystemLangCode: i18n.Lang()},
	})
	ctx, stop := context.WithCancel(context.Background())
	ready, done := make(chan struct{}), make(chan error, 1)
	go func() {
		done <- cl.Run(ctx, func(ctx context.Context) error {
			close(ready)
			<-ctx.Done()
			return ctx.Err()
		})
	}()
	select {
	case <-ready:
	case err := <-done:
		stop()
		return i18n.Errorf("tg.connect_failed", err)
	case <-time.After(timeout):
		stop()
		return i18n.Err("tg.timeout")
	}
	go func() { // if the connection drops for good, it reopens at the next request
		<-done
		c.mu.Lock()
		if c.cl == cl {
			c.api, c.cl, c.stop, c.peer = nil, nil, nil, nil
		}
		c.mu.Unlock()
	}()
	c.cl, c.api, c.stop = cl, cl.API(), stop
	return nil
}

func (c *Client) withCtx(f func(ctx context.Context) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.connect(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return f(ctx)
}

// ------------------------------------------------------------------ login

type Status struct {
	Configured bool   `json:"configured"`
	Connected  bool   `json:"connected"`
	User       string `json:"user"`
	Chat       string `json:"chat"`
	Error      string `json:"error"`
}

func userName(u *tg.User) string {
	n := strings.TrimSpace(u.FirstName + " " + u.LastName)
	if u.Username != "" {
		n += " (@" + u.Username + ")"
	}
	return n
}

func (c *Client) Status() Status {
	st := Status{Configured: c.Configured()}
	if !st.Configured {
		return st
	}
	err := c.withCtx(func(ctx context.Context) error {
		s, err := c.cl.Auth().Status(ctx)
		if err != nil {
			return err
		}
		st.Connected = s.Authorized
		if s.User != nil {
			st.User = userName(s.User)
		}
		if st.Connected && c.set.Channel != 0 {
			if ch, err := c.findChat(ctx, c.set.Channel); err == nil {
				st.Chat = ch.Name
			}
		}
		return nil
	})
	if err != nil {
		st.Error = err.Error()
	}
	return st
}

// SendCode asks Telegram to send the login code to the given number.
func (c *Client) SendCode(phone string) error {
	return c.withCtx(func(ctx context.Context) error {
		r, err := c.cl.Auth().SendCode(ctx, phone, auth.SendCodeOptions{})
		if err != nil {
			return err
		}
		sc, ok := r.(*tg.AuthSentCode)
		if !ok {
			return i18n.Err("tg.unexpected")
		}
		c.phone, c.hash = phone, sc.PhoneCodeHash
		return nil
	})
}

// SignIn completes the login with the code; needsPassword if the account has two-step verification.
func (c *Client) SignIn(code string) (needsPassword bool, err error) {
	err = c.withCtx(func(ctx context.Context) error {
		if c.hash == "" {
			return i18n.Err("tg.code_first")
		}
		_, err := c.cl.Auth().SignIn(ctx, c.phone, strings.TrimSpace(code), c.hash)
		if errors.Is(err, auth.ErrPasswordAuthNeeded) {
			needsPassword = true
			return nil
		}
		return err
	})
	return
}

func (c *Client) Password(pw string) error {
	return c.withCtx(func(ctx context.Context) error {
		_, err := c.cl.Auth().Password(ctx, pw)
		return err
	})
}

// LogOut closes the session on Telegram and deletes the local file.
func (c *Client) LogOut() error {
	err := c.withCtx(func(ctx context.Context) error {
		_, err := c.api.AuthLogOut(ctx)
		return err
	})
	c.Close()
	os.Remove(c.path(".gotd.json"))
	return err
}

// ------------------------------------------------------------------ chat

type Chat struct {
	ID   int64  `json:"id"` // "marked" id as in Telethon: -100… channels, -… groups, users positive
	Name string `json:"name"`
	Type string `json:"type"` // user | saved | group | channel
	peer tg.InputPeerClass
}

func (c *Client) dialogs(ctx context.Context) ([]Chat, error) {
	s, err := c.cl.Auth().Status(ctx)
	if err != nil {
		return nil, err
	}
	if !s.Authorized {
		return nil, ErrNotAuthenticated
	}
	var out []Chat
	seen := map[int64]bool{}
	req := &tg.MessagesGetDialogsRequest{OffsetPeer: &tg.InputPeerEmpty{}, Limit: 100}
	for page := 0; page < 10; page++ {
		r, err := c.api.MessagesGetDialogs(ctx, req)
		if err != nil {
			return nil, err
		}
		var dialogs []tg.DialogClass
		var msgs []tg.MessageClass
		var chats []tg.ChatClass
		var users []tg.UserClass
		last := true
		switch d := r.(type) {
		case *tg.MessagesDialogs:
			dialogs, msgs, chats, users = d.Dialogs, d.Messages, d.Chats, d.Users
		case *tg.MessagesDialogsSlice:
			dialogs, msgs, chats, users = d.Dialogs, d.Messages, d.Chats, d.Users
			last = len(d.Dialogs) < req.Limit
		}
		byID, groups, channels := map[int64]*tg.User{}, map[int64]*tg.Chat{}, map[int64]*tg.Channel{}
		for _, u := range users {
			if u, ok := u.(*tg.User); ok {
				byID[u.ID] = u
			}
		}
		for _, ch := range chats {
			switch ch := ch.(type) {
			case *tg.Chat:
				groups[ch.ID] = ch
			case *tg.Channel:
				channels[ch.ID] = ch
			}
		}
		var prev Chat
		for _, dc := range dialogs {
			d, ok := dc.(*tg.Dialog)
			if !ok {
				continue
			}
			var ch Chat
			switch p := d.Peer.(type) {
			case *tg.PeerUser:
				u := byID[p.UserID]
				if u == nil {
					continue
				}
				ch = Chat{p.UserID, userName(u), "user", &tg.InputPeerUser{UserID: u.ID, AccessHash: u.AccessHash}}
				if u.Self {
					ch.Name, ch.Type, ch.peer = i18n.T("tg.saved_messages"), "saved", &tg.InputPeerSelf{}
				}
			case *tg.PeerChat:
				g := groups[p.ChatID]
				if g == nil {
					continue
				}
				ch = Chat{-p.ChatID, g.Title, "group", &tg.InputPeerChat{ChatID: g.ID}}
			case *tg.PeerChannel:
				k := channels[p.ChannelID]
				if k == nil {
					continue
				}
				typ := "channel"
				if k.Megagroup {
					typ = "group"
				}
				ch = Chat{-1000000000000 - p.ChannelID, k.Title, typ, &tg.InputPeerChannel{ChannelID: k.ID, AccessHash: k.AccessHash}}
			}
			if !seen[ch.ID] {
				seen[ch.ID] = true
				out = append(out, ch)
			}
			prev = ch
			req.OffsetID = d.TopMessage
		}
		if last || prev.peer == nil {
			break
		}
		req.OffsetPeer = prev.peer
		for _, m := range msgs {
			if m, ok := m.(*tg.Message); ok && m.ID == req.OffsetID {
				req.OffsetDate = m.Date
			}
		}
	}
	return out, nil
}

// ListChats: the chats of the account, to choose the one of the expenses.
func (c *Client) ListChats() ([]Chat, error) {
	var out []Chat
	err := c.withCtx(func(ctx context.Context) (err error) {
		out, err = c.dialogs(ctx)
		return
	})
	return out, err
}

func (c *Client) findChat(ctx context.Context, id int64) (Chat, error) {
	chats, err := c.dialogs(ctx)
	if err != nil {
		return Chat{}, err
	}
	for _, ch := range chats {
		if ch.ID == id {
			return ch, nil
		}
	}
	return Chat{}, i18n.Errorf("tg.chat_not_found", id)
}

func (c *Client) expensesPeer(ctx context.Context) (tg.InputPeerClass, error) {
	if c.peer != nil {
		return c.peer, nil
	}
	if c.set.Channel == 0 {
		return nil, i18n.Err("tg.no_chat")
	}
	ch, err := c.findChat(ctx, c.set.Channel)
	if err != nil {
		return nil, err
	}
	c.peer = ch.peer
	return c.peer, nil
}

// ------------------------------------------------------------------ core.Telegram

func messages(r tg.MessagesMessagesClass) []tg.MessageClass {
	switch m := r.(type) {
	case *tg.MessagesMessages:
		return m.Messages
	case *tg.MessagesMessagesSlice:
		return m.Messages
	case *tg.MessagesChannelMessages:
		return m.Messages
	}
	return nil
}

// Download: the messages with id > minID, oldest first.
func (c *Client) Download(minID int64) ([]core.RawMessage, error) {
	var out []core.RawMessage
	err := c.withCtx(func(ctx context.Context) error {
		peer, err := c.expensesPeer(ctx)
		if err != nil {
			return err
		}
		offset := 0
		for {
			r, err := c.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{Peer: peer, OffsetID: offset,
				Limit: 100, MinID: int(minID)})
			if err != nil {
				return err
			}
			ms := messages(r)
			n := 0
			for _, mc := range ms {
				if id := mc.GetID(); offset == 0 || id < offset {
					offset = id
				}
				m, ok := mc.(*tg.Message)
				if !ok || int64(m.ID) <= minID {
					continue
				}
				n++
				out = append(out, core.RawMessage{ID: int64(m.ID), Date: localTime(m.Date), Text: m.Message})
			}
			if len(ms) == 0 || offset <= int(minID)+1 {
				break
			}
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, err
}

func localTime(unix int) time.Time {
	t := time.Unix(int64(unix), 0).Local()
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.Local)
}

// Mark adds ✅/❌ at the end of the messages: {msg_id: (current text, mark)}.
func (c *Client) Mark(marks map[int64][2]string) (int, error) {
	done := 0
	ids := make([]int64, 0, len(marks))
	for id := range marks {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	err := c.withCtx(func(ctx context.Context) error {
		peer, err := c.expensesPeer(ctx)
		if err != nil {
			return err
		}
		for _, id := range ids {
			text, mark := marks[id][0], marks[id][1]
			base := strings.TrimRight(strings.TrimRight(strings.TrimRight(text, " \t\n"), core.MarkExported+core.MarkRejected), " \t\n")
			updated := base + " " + mark
			if updated == text {
				continue
			}
			req := &tg.MessagesEditMessageRequest{Peer: peer, ID: int(id)}
			req.SetMessage(updated)
			if _, err := c.api.MessagesEditMessage(ctx, req); err != nil && !strings.Contains(err.Error(), "MESSAGE_NOT_MODIFIED") {
				return err
			}
			done++
		}
		return nil
	})
	return done, err
}

func (c *Client) Send(text string) error {
	return c.withCtx(func(ctx context.Context) error {
		peer, err := c.expensesPeer(ctx)
		if err != nil {
			return err
		}
		var b [8]byte
		rand.Read(b[:])
		_, err = c.api.MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{Peer: peer, Message: text,
			RandomID: int64(binary.LittleEndian.Uint64(b[:]))})
		return err
	})
}

func (c *Client) LastID() (int64, error) {
	var id int64
	err := c.withCtx(func(ctx context.Context) error {
		peer, err := c.expensesPeer(ctx)
		if err != nil {
			return err
		}
		r, err := c.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{Peer: peer, Limit: 1})
		if err != nil {
			return err
		}
		for _, m := range messages(r) {
			id = max(id, int64(m.GetID()))
		}
		return nil
	})
	return id, err
}

// ------------------------------------------------------------------ Telethon session

// importTelethon converts the SQLite session of Telethon (Python version) if the new one is not there yet.
func (c *Client) importTelethon() error {
	newPath, oldPath := c.path(".gotd.json"), c.path(".session")
	if _, err := os.Stat(newPath); err == nil {
		return nil
	}
	if _, err := os.Stat(oldPath); err != nil {
		return nil
	}
	d, err := ReadTelethonSession(oldPath)
	if err != nil {
		return err
	}
	return (&session.Loader{Storage: &session.FileStorage{Path: newPath}}).Save(context.Background(), d)
}

// ReadTelethonSession reads DC, address and authorization key from Telethon's .session file.
func ReadTelethonSession(path string) (*session.Data, error) {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var dc, port int
	var addr string
	var key []byte
	if err := db.QueryRow("SELECT dc_id, server_address, port, auth_key FROM sessions LIMIT 1").Scan(&dc, &addr, &port, &key); err != nil {
		return nil, err
	}
	if len(key) != 256 {
		return nil, i18n.Err("tg.bad_session")
	}
	var k crypto.Key
	copy(k[:], key)
	id := k.WithID().ID
	return &session.Data{DC: dc, Addr: net.JoinHostPort(addr, strconv.Itoa(port)), AuthKey: k[:], AuthKeyID: id[:]}, nil
}
