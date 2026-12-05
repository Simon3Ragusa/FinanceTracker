//go:build web

// Versione server: stessa app, aperta nel browser su http://localhost:<porta>.
// Non usa Wails né cgo, quindi si compila per Mac anche da Windows:
//
//	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -tags web -o FinanceTracker-server .
//
// Ascolta solo su 127.0.0.1: dagli altri computer della rete non è raggiungibile.
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"reflect"
	goruntime "runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"FinanceTracker/app"
)

//go:embed all:frontend/dist
var assets embed.FS

// intestazione obbligatoria per le chiamate: una pagina di un altro sito non può aggiungerla
// senza il permesso CORS (che non diamo), quindi non può usare l'app al posto tuo.
const intestazione = "X-FinanceTracker"

func main() {
	porta := flag.Int("porta", 34560, "porta del server (solo su questo computer)")
	nonAprire := flag.Bool("non-aprire", false, "non aprire il browser all'avvio")
	riavvio := flag.Bool("riavvio", false, "riavvio dopo un aggiornamento: aspetta che la copia vecchia liberi la porta")
	flag.Parse()
	app.Modo = "browser"
	indirizzo := fmt.Sprintf("http://localhost:%d", *porta)

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *porta))
	for i := 0; err != nil && *riavvio && i < 40; i++ {
		time.Sleep(250 * time.Millisecond)
		ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *porta))
	}
	if *riavvio {
		*nonAprire = true // la pagina è già aperta e si ricarica da sola
	}
	if err != nil {
		// già in esecuzione (es. doppio clic sul collegamento): basta aprire il browser
		if giaAttivo(indirizzo) {
			fmt.Println("FinanceTracker è già aperto:", indirizzo)
			apriBrowser(indirizzo)
			return
		}
		fmt.Fprintln(os.Stderr, "Non riesco ad avviare il server:", err)
		os.Exit(1)
	}

	ev := &eventi{iscritti: map[chan []byte]bool{}}
	a := app.Nuova(ev)
	app.Avvia(a)
	if err := app.Errore(a); errors.Is(err, app.ErrGiaAperto) {
		ln.Close()
		fmt.Fprintf(os.Stderr, "\n%s.\n", err)
		os.Exit(1)
	}

	pagine, _ := fs.Sub(assets, "frontend/dist")
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServerFS(pagine))
	mux.HandleFunc("GET /api/eventi", ev.servi)
	mux.HandleFunc("POST /api/{metodo}", chiamata(a))
	srv := &http.Server{Handler: protetto(mux, *porta), ReadHeaderTimeout: 10 * time.Second}

	// chiudendo la finestra del Terminale (SIGHUP) o con Ctrl+C si chiude bene anche Telegram
	fine := make(chan os.Signal, 1)
	signal.Notify(fine, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-fine
		app.Chiudi(a)
		os.Exit(0)
	}()

	fmt.Printf("\nFinanceTracker è aperto nel browser: %s\n", indirizzo)
	fmt.Println("Lascia aperta questa finestra mentre usi l'app; chiudila per spegnerla.")
	if !*nonAprire {
		go apriBrowser(indirizzo)
	}
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// protetto accetta solo richieste rivolte a localhost (contro il DNS rebinding) e, per le chiamate,
// solo dalla pagina dell'app stessa.
func protetto(h http.Handler, porta int) http.Handler {
	host := map[string]bool{fmt.Sprintf("localhost:%d", porta): true, fmt.Sprintf("127.0.0.1:%d", porta): true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !host[r.Host] {
			http.Error(w, "host non permesso", http.StatusForbidden)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && !host[strings.TrimPrefix(o, "http://")] {
			http.Error(w, "origine non permessa", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost && r.Header.Get(intestazione) != "1" {
			http.Error(w, "richiesta non permessa", http.StatusForbidden)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		h.ServeHTTP(w, r)
	})
}

// chiamata esegue un metodo esportato di app.App: corpo = array JSON degli argomenti,
// risposta = {"risultato": ...} oppure {"errore": "..."}.
func chiamata(a *app.App) http.HandlerFunc {
	v := reflect.ValueOf(a)
	tipoErrore := reflect.TypeFor[error]()
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		rispondi := func(stato int, corpo any) {
			w.WriteHeader(stato)
			json.NewEncoder(w).Encode(corpo)
		}
		m := v.MethodByName(r.PathValue("metodo"))
		if !m.IsValid() {
			rispondi(http.StatusNotFound, map[string]string{"errore": "azione sconosciuta"})
			return
		}
		var grezzi []json.RawMessage
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
		if err == nil && len(corpo) > 0 {
			err = json.Unmarshal(corpo, &grezzi)
		}
		t := m.Type()
		if err != nil || len(grezzi) != t.NumIn() {
			rispondi(http.StatusBadRequest, map[string]string{"errore": "argomenti non validi"})
			return
		}
		args := make([]reflect.Value, t.NumIn())
		for i := range args {
			p := reflect.New(t.In(i))
			if err := json.Unmarshal(grezzi[i], p.Interface()); err != nil {
				rispondi(http.StatusBadRequest, map[string]string{"errore": "argomento non valido: " + err.Error()})
				return
			}
			args[i] = p.Elem()
		}
		defer func() {
			if p := recover(); p != nil {
				rispondi(http.StatusInternalServerError, map[string]string{"errore": fmt.Sprint("errore interno: ", p)})
			}
		}()
		out := m.Call(args)
		if n := len(out); n > 0 && t.Out(n-1) == tipoErrore {
			if e := out[n-1]; !e.IsNil() {
				rispondi(http.StatusOK, map[string]string{"errore": e.Interface().(error).Error()})
				return
			}
			out = out[:n-1]
		}
		var ris any
		if len(out) > 0 {
			ris = out[0].Interface()
		}
		rispondi(http.StatusOK, map[string]any{"risultato": ris})
	}
}

// eventi implementa app.Interfaccia per il browser: gli eventi arrivano alla pagina con Server-Sent Events.
type eventi struct {
	mu       sync.Mutex
	iscritti map[chan []byte]bool
}

func (e *eventi) ScegliCartella(string, string) (string, error) { return "", app.ErrNonDisponibile }

func (e *eventi) Esci() { os.Exit(0) }

func (e *eventi) Emetti(evento string, dati any) {
	b, err := json.Marshal(dati)
	if err != nil {
		return
	}
	msg := []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", evento, b))
	e.mu.Lock()
	defer e.mu.Unlock()
	for c := range e.iscritti {
		select {
		case c <- msg:
		default: // pagina lenta o chiusa: si salta
		}
	}
}

func (e *eventi) servi(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming non supportato", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	c := make(chan []byte, 8)
	e.mu.Lock()
	e.iscritti[c] = true
	e.mu.Unlock()
	defer func() { e.mu.Lock(); delete(e.iscritti, c); e.mu.Unlock() }()
	fmt.Fprint(w, ": collegato\n\n")
	fl.Flush()
	battito := time.NewTicker(30 * time.Second)
	defer battito.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-c:
			w.Write(msg)
			fl.Flush()
		case <-battito.C:
			fmt.Fprint(w, ": .\n\n")
			fl.Flush()
		}
	}
}

func giaAttivo(indirizzo string) bool {
	cl := http.Client{Timeout: 2 * time.Second}
	r, err := cl.Get(indirizzo + "/")
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == http.StatusOK
}

func apriBrowser(url string) {
	time.Sleep(300 * time.Millisecond)
	switch goruntime.GOOS {
	case "darwin":
		exec.Command("open", url).Start()
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		exec.Command("xdg-open", url).Start()
	}
}
