// Package chat collega l'app alla chat Telegram usata come "database" delle spese (libreria gotd).
// Sostituisce telegram_source.py: legge i messaggi nuovi, li segna con ✅/❌, scrive i messaggi di log.
//
// La sessione è un file JSON accanto ai dati (<session_name>.gotd.json). Se c'è ancora solo la sessione
// della versione Python (<session_name>.session, SQLite di Telethon) viene convertita al primo avvio,
// così non serve rifare il login.
package chat

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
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
)

var ErrNonAutenticato = errors.New("Telegram non è collegato: accedi dalle impostazioni (numero di telefono e codice)")

const attesa = 90 * time.Second

// Client è una connessione a Telegram tenuta aperta mentre l'app gira.
type Client struct {
	home   string
	set    core.Settings
	mu     sync.Mutex
	api    *tg.Client
	cl     *telegram.Client
	ferma  context.CancelFunc
	peer   tg.InputPeerClass
	telef  string
	hash   string
	utente string
}

func Nuovo(home string, s core.Settings) *Client { return &Client{home: home, set: s} }

func (c *Client) percorso(est string) string {
	p := c.set.SessionName
	if p == "" {
		p = "sessione_finanze"
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(c.home, p)
	}
	return p + est
}

// Configurato: ci sono le credenziali dell'app Telegram (api_id/api_hash da my.telegram.org).
func (c *Client) Configurato() bool { return c.set.ApiID != 0 && c.set.ApiHash != "" }

// Chiudi interrompe la connessione (si riapre da sola alla prossima richiesta).
func (c *Client) Chiudi() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.chiudi()
}

func (c *Client) chiudi() {
	if c.ferma != nil {
		c.ferma()
	}
	c.api, c.cl, c.ferma, c.peer = nil, nil, nil, nil
}

// Aggiorna applica nuove impostazioni (es. chat o credenziali cambiate).
func (c *Client) Aggiorna(s core.Settings) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s.ApiID != c.set.ApiID || s.ApiHash != c.set.ApiHash || s.SessionName != c.set.SessionName {
		c.chiudi()
	}
	if s.Channel != c.set.Channel {
		c.peer = nil
	}
	c.set = s
}

// connetti apre (una volta) la connessione; va chiamata con c.mu preso.
func (c *Client) connetti() error {
	if c.api != nil {
		return nil
	}
	if !c.Configurato() {
		return errors.New("mancano api_id e api_hash di Telegram: impostali nella configurazione")
	}
	if err := c.importaTelethon(); err != nil {
		return fmt.Errorf("conversione della sessione Telegram: %w", err)
	}
	cl := telegram.NewClient(int(c.set.ApiID), c.set.ApiHash, telegram.Options{
		SessionStorage: &session.FileStorage{Path: c.percorso(".gotd.json")},
		Device: telegram.DeviceConfig{DeviceModel: "FinanceTracker", SystemVersion: "Windows",
			AppVersion: "2.0", LangCode: "it", SystemLangCode: "it"},
	})
	ctx, ferma := context.WithCancel(context.Background())
	pronto, fine := make(chan struct{}), make(chan error, 1)
	go func() {
		fine <- cl.Run(ctx, func(ctx context.Context) error {
			close(pronto)
			<-ctx.Done()
			return ctx.Err()
		})
	}()
	select {
	case <-pronto:
	case err := <-fine:
		ferma()
		return fmt.Errorf("connessione a Telegram non riuscita: %w", err)
	case <-time.After(attesa):
		ferma()
		return errors.New("connessione a Telegram: tempo scaduto (sei online?)")
	}
	go func() { // se la connessione cade del tutto, alla prossima richiesta si riapre
		<-fine
		c.mu.Lock()
		if c.cl == cl {
			c.api, c.cl, c.ferma, c.peer = nil, nil, nil, nil
		}
		c.mu.Unlock()
	}()
	c.cl, c.api, c.ferma = cl, cl.API(), ferma
	return nil
}

func (c *Client) conCtx(f func(ctx context.Context) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.connetti(); err != nil {
		return err
	}
	ctx, annulla := context.WithTimeout(context.Background(), attesa)
	defer annulla()
	return f(ctx)
}

// ------------------------------------------------------------------ accesso

type Stato struct {
	Configurato bool   `json:"configurato"`
	Collegato   bool   `json:"collegato"`
	Utente      string `json:"utente"`
	Chat        string `json:"chat"`
	Errore      string `json:"errore"`
}

func nomeUtente(u *tg.User) string {
	n := strings.TrimSpace(u.FirstName + " " + u.LastName)
	if u.Username != "" {
		n += " (@" + u.Username + ")"
	}
	return n
}

func (c *Client) Stato() Stato {
	st := Stato{Configurato: c.Configurato()}
	if !st.Configurato {
		return st
	}
	err := c.conCtx(func(ctx context.Context) error {
		s, err := c.cl.Auth().Status(ctx)
		if err != nil {
			return err
		}
		st.Collegato = s.Authorized
		if s.User != nil {
			st.Utente = nomeUtente(s.User)
		}
		if st.Collegato && c.set.Channel != 0 {
			if ch, err := c.trovaChat(ctx, c.set.Channel); err == nil {
				st.Chat = ch.Nome
			}
		}
		return nil
	})
	if err != nil {
		st.Errore = err.Error()
	}
	return st
}

// InviaCodice chiede a Telegram di mandare il codice di accesso al numero indicato.
func (c *Client) InviaCodice(telefono string) error {
	return c.conCtx(func(ctx context.Context) error {
		r, err := c.cl.Auth().SendCode(ctx, telefono, auth.SendCodeOptions{})
		if err != nil {
			return err
		}
		sc, ok := r.(*tg.AuthSentCode)
		if !ok {
			return errors.New("risposta inattesa di Telegram")
		}
		c.telef, c.hash = telefono, sc.PhoneCodeHash
		return nil
	})
}

// Accedi completa l'accesso con il codice; serveAncheLaPassword se l'account ha la verifica in due passaggi.
func (c *Client) Accedi(codice string) (serveAncheLaPassword bool, err error) {
	err = c.conCtx(func(ctx context.Context) error {
		if c.hash == "" {
			return errors.New("prima chiedi il codice")
		}
		_, err := c.cl.Auth().SignIn(ctx, c.telef, strings.TrimSpace(codice), c.hash)
		if errors.Is(err, auth.ErrPasswordAuthNeeded) {
			serveAncheLaPassword = true
			return nil
		}
		return err
	})
	return
}

func (c *Client) Password(pw string) error {
	return c.conCtx(func(ctx context.Context) error {
		_, err := c.cl.Auth().Password(ctx, pw)
		return err
	})
}

// Esci chiude la sessione su Telegram e cancella il file locale.
func (c *Client) Esci() error {
	err := c.conCtx(func(ctx context.Context) error {
		_, err := c.api.AuthLogOut(ctx)
		return err
	})
	c.Chiudi()
	os.Remove(c.percorso(".gotd.json"))
	return err
}

// ------------------------------------------------------------------ chat

type Chat struct {
	ID   int64  `json:"id"` // id "marcato" come in Telethon: -100… canali, -… gruppi, utenti positivi
	Nome string `json:"nome"`
	Tipo string `json:"tipo"`
	peer tg.InputPeerClass
}

func (c *Client) dialoghi(ctx context.Context) ([]Chat, error) {
	s, err := c.cl.Auth().Status(ctx)
	if err != nil {
		return nil, err
	}
	if !s.Authorized {
		return nil, ErrNonAutenticato
	}
	var out []Chat
	visti := map[int64]bool{}
	req := &tg.MessagesGetDialogsRequest{OffsetPeer: &tg.InputPeerEmpty{}, Limit: 100}
	for pagina := 0; pagina < 10; pagina++ {
		r, err := c.api.MessagesGetDialogs(ctx, req)
		if err != nil {
			return nil, err
		}
		var dialogs []tg.DialogClass
		var msgs []tg.MessageClass
		var chats []tg.ChatClass
		var users []tg.UserClass
		finito := true
		switch d := r.(type) {
		case *tg.MessagesDialogs:
			dialogs, msgs, chats, users = d.Dialogs, d.Messages, d.Chats, d.Users
		case *tg.MessagesDialogsSlice:
			dialogs, msgs, chats, users = d.Dialogs, d.Messages, d.Chats, d.Users
			finito = len(d.Dialogs) < req.Limit
		}
		utenti, gruppi, canali := map[int64]*tg.User{}, map[int64]*tg.Chat{}, map[int64]*tg.Channel{}
		for _, u := range users {
			if u, ok := u.(*tg.User); ok {
				utenti[u.ID] = u
			}
		}
		for _, ch := range chats {
			switch ch := ch.(type) {
			case *tg.Chat:
				gruppi[ch.ID] = ch
			case *tg.Channel:
				canali[ch.ID] = ch
			}
		}
		var ultimo Chat
		for _, dc := range dialogs {
			d, ok := dc.(*tg.Dialog)
			if !ok {
				continue
			}
			var ch Chat
			switch p := d.Peer.(type) {
			case *tg.PeerUser:
				u := utenti[p.UserID]
				if u == nil {
					continue
				}
				ch = Chat{p.UserID, nomeUtente(u), "utente", &tg.InputPeerUser{UserID: u.ID, AccessHash: u.AccessHash}}
				if u.Self {
					ch.Nome, ch.Tipo, ch.peer = "Messaggi salvati", "salvati", &tg.InputPeerSelf{}
				}
			case *tg.PeerChat:
				g := gruppi[p.ChatID]
				if g == nil {
					continue
				}
				ch = Chat{-p.ChatID, g.Title, "gruppo", &tg.InputPeerChat{ChatID: g.ID}}
			case *tg.PeerChannel:
				k := canali[p.ChannelID]
				if k == nil {
					continue
				}
				tipo := "canale"
				if k.Megagroup {
					tipo = "gruppo"
				}
				ch = Chat{-1000000000000 - p.ChannelID, k.Title, tipo, &tg.InputPeerChannel{ChannelID: k.ID, AccessHash: k.AccessHash}}
			}
			if !visti[ch.ID] {
				visti[ch.ID] = true
				out = append(out, ch)
			}
			ultimo = ch
			req.OffsetID = d.TopMessage
		}
		if finito || ultimo.peer == nil {
			break
		}
		req.OffsetPeer = ultimo.peer
		for _, m := range msgs {
			if m, ok := m.(*tg.Message); ok && m.ID == req.OffsetID {
				req.OffsetDate = m.Date
			}
		}
	}
	return out, nil
}

// ElencoChat: le chat dell'account, per scegliere quella delle spese.
func (c *Client) ElencoChat() ([]Chat, error) {
	var out []Chat
	err := c.conCtx(func(ctx context.Context) (err error) {
		out, err = c.dialoghi(ctx)
		return
	})
	return out, err
}

func (c *Client) trovaChat(ctx context.Context, id int64) (Chat, error) {
	chats, err := c.dialoghi(ctx)
	if err != nil {
		return Chat{}, err
	}
	for _, ch := range chats {
		if ch.ID == id {
			return ch, nil
		}
	}
	return Chat{}, fmt.Errorf("non trovo la chat %d tra le tue conversazioni Telegram: sceglila di nuovo nelle impostazioni", id)
}

func (c *Client) peerSpese(ctx context.Context) (tg.InputPeerClass, error) {
	if c.peer != nil {
		return c.peer, nil
	}
	if c.set.Channel == 0 {
		return nil, errors.New("non hai ancora scelto la chat delle spese: sceglila nelle impostazioni")
	}
	ch, err := c.trovaChat(ctx, c.set.Channel)
	if err != nil {
		return nil, err
	}
	c.peer = ch.peer
	return c.peer, nil
}

// ------------------------------------------------------------------ core.Telegram

func messaggi(r tg.MessagesMessagesClass) []tg.MessageClass {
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

// Scarica: i messaggi con id > minID, dal più vecchio.
func (c *Client) Scarica(minID int64) ([]core.MessaggioGrezzo, error) {
	var out []core.MessaggioGrezzo
	err := c.conCtx(func(ctx context.Context) error {
		peer, err := c.peerSpese(ctx)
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
			ms := messaggi(r)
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
				out = append(out, core.MessaggioGrezzo{ID: int64(m.ID), Data: oraLocale(m.Date), Testo: m.Message})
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

func oraLocale(unix int) time.Time {
	t := time.Unix(int64(unix), 0).Local()
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.Local)
}

// Segna aggiunge ✅/❌ in fondo ai messaggi: {msg_id: (testo attuale, segno)}.
func (c *Client) Segna(segni map[int64][2]string) (int, error) {
	fatti := 0
	ids := make([]int64, 0, len(segni))
	for id := range segni {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	err := c.conCtx(func(ctx context.Context) error {
		peer, err := c.peerSpese(ctx)
		if err != nil {
			return err
		}
		for _, id := range ids {
			testo, segno := segni[id][0], segni[id][1]
			base := strings.TrimRight(strings.TrimRight(strings.TrimRight(testo, " \t\n"), core.SegnoEsportato+core.SegnoScartato), " \t\n")
			nuovo := base + " " + segno
			if nuovo == testo {
				continue
			}
			req := &tg.MessagesEditMessageRequest{Peer: peer, ID: int(id)}
			req.SetMessage(nuovo)
			if _, err := c.api.MessagesEditMessage(ctx, req); err != nil && !strings.Contains(err.Error(), "MESSAGE_NOT_MODIFIED") {
				return err
			}
			fatti++
		}
		return nil
	})
	return fatti, err
}

func (c *Client) Invia(testo string) error {
	return c.conCtx(func(ctx context.Context) error {
		peer, err := c.peerSpese(ctx)
		if err != nil {
			return err
		}
		var b [8]byte
		rand.Read(b[:])
		_, err = c.api.MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{Peer: peer, Message: testo,
			RandomID: int64(binary.LittleEndian.Uint64(b[:]))})
		return err
	})
}

func (c *Client) UltimoID() (int64, error) {
	var id int64
	err := c.conCtx(func(ctx context.Context) error {
		peer, err := c.peerSpese(ctx)
		if err != nil {
			return err
		}
		r, err := c.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{Peer: peer, Limit: 1})
		if err != nil {
			return err
		}
		for _, m := range messaggi(r) {
			id = max(id, int64(m.GetID()))
		}
		return nil
	})
	return id, err
}

// ------------------------------------------------------------------ sessione Telethon

// importaTelethon converte la sessione SQLite di Telethon (versione Python) se non c'è ancora quella nuova.
func (c *Client) importaTelethon() error {
	nuova, vecchia := c.percorso(".gotd.json"), c.percorso(".session")
	if _, err := os.Stat(nuova); err == nil {
		return nil
	}
	if _, err := os.Stat(vecchia); err != nil {
		return nil
	}
	d, err := LeggiSessioneTelethon(vecchia)
	if err != nil {
		return err
	}
	return (&session.Loader{Storage: &session.FileStorage{Path: nuova}}).Save(context.Background(), d)
}

// LeggiSessioneTelethon legge DC, indirizzo e chiave di autorizzazione dal file .session di Telethon.
func LeggiSessioneTelethon(path string) (*session.Data, error) {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var dc, porta int
	var ind string
	var chiave []byte
	if err := db.QueryRow("SELECT dc_id, server_address, port, auth_key FROM sessions LIMIT 1").Scan(&dc, &ind, &porta, &chiave); err != nil {
		return nil, err
	}
	if len(chiave) != 256 {
		return nil, errors.New("la sessione non contiene un accesso valido")
	}
	var k crypto.Key
	copy(k[:], chiave)
	id := k.WithID().ID
	return &session.Data{DC: dc, Addr: net.JoinHostPort(ind, strconv.Itoa(porta)), AuthKey: k[:], AuthKeyID: id[:]}, nil
}
