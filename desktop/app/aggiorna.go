package app

// Aggiornamento automatico dalle release di GitHub: l'app controlla se c'è una versione nuova,
// la scarica, verifica l'impronta SHA-256 (file SHA256SUMS della release), si sostituisce e si riavvia.

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"time"
)

// Versione dell'app: la imposta la compilazione delle release (-ldflags "-X FinanceTracker/app.Versione=1.2.3").
var Versione = "dev"

// Modo: "finestra" (Wails) o "browser" (server web); lo imposta il main. Decide quale file scaricare.
var Modo = "finestra"

// Repository delle release.
const Repository = "Simon3Ragusa/FinanceTracker"

var (
	apiGitHub      = "https://api.github.com"
	scaricaGitHub  = "https://github.com"
	clientInternet = &http.Client{Timeout: 10 * time.Minute}
)

type Aggiornamento struct {
	Attuale     string `json:"attuale"`
	Ultima      string `json:"ultima"`
	Disponibile bool   `json:"disponibile"`
	Note        string `json:"note"`
	Pagina      string `json:"pagina"`
	Supportato  bool   `json:"supportato"` // false: l'aggiornamento va fatto a mano (es. versione di sviluppo)
}

// numeri: "v1.10.2" -> [1 10 2]; nil se non è una versione.
func numeri(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil
		}
		out = append(out, n)
	}
	return out
}

// piuNuova: b è più recente di a.
func piuNuova(a, b string) bool {
	na, nb := numeri(a), numeri(b)
	if na == nil || nb == nil {
		return false
	}
	for i := 0; i < max(len(na), len(nb)); i++ {
		x, y := 0, 0
		if i < len(na) {
			x = na[i]
		}
		if i < len(nb) {
			y = nb[i]
		}
		if x != y {
			return y > x
		}
	}
	return false
}

// nomeFile: il file della release adatto a questo computer e a questo modo.
func nomeFile() (string, error) {
	switch goruntime.GOOS + "/" + Modo {
	case "windows/finestra":
		return "FinanceTracker-windows.exe", nil
	case "windows/browser":
		return "FinanceTracker-server-windows.exe", nil
	case "darwin/finestra":
		return "FinanceTracker-mac.zip", nil
	case "darwin/browser":
		if goruntime.GOARCH == "arm64" {
			return "FinanceTracker-server-mac-arm64", nil
		}
		return "FinanceTracker-server-mac-intel", nil
	}
	return "", errors.New("aggiornamento automatico non disponibile su questo sistema")
}

func richiesta(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "FinanceTracker/"+Versione)
	r, err := clientInternet.Do(req)
	if err != nil {
		return nil, fmt.Errorf("non riesco a contattare GitHub (sei online?): %w", err)
	}
	if r.StatusCode != http.StatusOK {
		r.Body.Close()
		return nil, fmt.Errorf("GitHub ha risposto %s", r.Status)
	}
	return r, nil
}

// ControllaAggiornamento chiede a GitHub l'ultima versione pubblicata.
func (a *App) ControllaAggiornamento() (*Aggiornamento, error) {
	ag := &Aggiornamento{Attuale: Versione, Pagina: scaricaGitHub + "/" + Repository + "/releases/latest"}
	_, errFile := nomeFile()
	ag.Supportato = errFile == nil && numeri(Versione) != nil
	ctx, annulla := context.WithTimeout(context.Background(), 15*time.Second)
	defer annulla()
	r, err := richiesta(ctx, apiGitHub+"/repos/"+Repository+"/releases/latest")
	if err != nil {
		return ag, err
	}
	defer r.Body.Close()
	var rel struct {
		Tag  string `json:"tag_name"`
		Note string `json:"body"`
		URL  string `json:"html_url"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&rel); err != nil {
		return ag, err
	}
	ag.Ultima, ag.Note = strings.TrimPrefix(rel.Tag, "v"), rel.Note
	if rel.URL != "" {
		ag.Pagina = rel.URL
	}
	ag.Disponibile = piuNuova(Versione, rel.Tag)
	return ag, nil
}

// scarica salva url in path e ne restituisce l'impronta SHA-256.
func scarica(ctx context.Context, url, path string) (string, error) {
	r, err := richiesta(ctx, url)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), io.LimitReader(r.Body, 500<<20))
	if e := f.Close(); err == nil {
		err = e
	}
	return hex.EncodeToString(h.Sum(nil)), err
}

// impronta attesa per il file nome, dal SHA256SUMS della release.
func improntaAttesa(ctx context.Context, tag, nome string) (string, error) {
	r, err := richiesta(ctx, fmt.Sprintf("%s/%s/releases/download/%s/SHA256SUMS", scaricaGitHub, Repository, tag))
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	sc := bufio.NewScanner(io.LimitReader(r.Body, 1<<20))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == nome {
			return strings.ToLower(f[0]), nil
		}
	}
	return "", fmt.Errorf("la release non contiene l'impronta di %s", nome)
}

// eseguibile: il percorso reale del programma in esecuzione.
func eseguibile() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// pacchettoMac: la cartella FinanceTracker.app che contiene l'eseguibile.
func pacchettoMac(exe string) (string, error) {
	app := filepath.Dir(filepath.Dir(filepath.Dir(exe))) // X.app/Contents/MacOS/X
	if !strings.HasSuffix(app, ".app") {
		return "", errors.New("non è un'app installata: aggiornala con il comando di installazione")
	}
	return app, nil
}

// Aggiorna scarica l'ultima versione, la verifica e sostituisce quella installata (serve poi Riavvia).
func (a *App) Aggiorna() (string, error) {
	ag, err := a.ControllaAggiornamento()
	if err != nil {
		return "", err
	}
	if !ag.Supportato {
		return "", errors.New("questa copia non si aggiorna da sola: usa il comando di installazione")
	}
	if !ag.Disponibile {
		return "", fmt.Errorf("hai già l'ultima versione (%s)", Versione)
	}
	nome, _ := nomeFile()
	exe, err := eseguibile()
	if err != nil {
		return "", err
	}
	ctx, annulla := context.WithTimeout(context.Background(), 15*time.Minute)
	defer annulla()
	tag := "v" + ag.Ultima
	attesa, err := improntaAttesa(ctx, tag, nome)
	if err != nil {
		return "", err
	}

	// il file nuovo va nella stessa cartella di quello vecchio: così lo scambio è una semplice rinomina
	dir := filepath.Dir(exe)
	if goruntime.GOOS == "darwin" && Modo == "finestra" {
		app, err := pacchettoMac(exe)
		if err != nil {
			return "", err
		}
		dir = filepath.Dir(app)
	}
	tmp, err := os.MkdirTemp(dir, ".FinanceTracker-aggiornamento-")
	if err != nil {
		return "", fmt.Errorf("non posso scrivere in %s: rilancia il comando di installazione (%w)", dir, err)
	}
	defer os.RemoveAll(tmp)
	scaricato := filepath.Join(tmp, nome)
	impronta, err := scarica(ctx, fmt.Sprintf("%s/%s/releases/download/%s/%s", scaricaGitHub, Repository, tag, nome), scaricato)
	if err != nil {
		return "", err
	}
	if impronta != attesa {
		return "", errors.New("il file scaricato non corrisponde all'impronta della release: aggiornamento annullato")
	}

	if goruntime.GOOS == "darwin" && Modo == "finestra" {
		app, _ := pacchettoMac(exe)
		if out, err := exec.Command("ditto", "-x", "-k", scaricato, tmp).CombinedOutput(); err != nil {
			return "", fmt.Errorf("estrazione non riuscita: %s", strings.TrimSpace(string(out)))
		}
		nuova := filepath.Join(tmp, "FinanceTracker.app")
		if _, err := os.Stat(nuova); err != nil {
			return "", errors.New("lo zip della release non contiene FinanceTracker.app")
		}
		return ag.Ultima, scambia(app, nuova)
	}
	return ag.Ultima, scambia(exe, scaricato)
}

// vecchio: dove finisce la versione sostituita (cancellata al prossimo avvio).
func vecchio(path string) string {
	return filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".vecchio")
}

// scambia mette nuovo al posto di path; la versione in uso viene solo rinominata (si può, anche mentre gira).
func scambia(path, nuovo string) error {
	v := vecchio(path)
	os.RemoveAll(v)
	if err := os.Rename(path, v); err != nil {
		return fmt.Errorf("non riesco a sostituire %s: %w", path, err)
	}
	if err := os.Rename(nuovo, path); err != nil {
		os.Rename(v, path) // si torna come prima
		return fmt.Errorf("non riesco a installare la versione nuova: %w", err)
	}
	return nil
}

// pulisciVecchio cancella la versione sostituita dall'ultimo aggiornamento (all'avvio).
func pulisciVecchio() {
	exe, err := eseguibile()
	if err != nil {
		return
	}
	if goruntime.GOOS == "darwin" && Modo == "finestra" {
		if app, err := pacchettoMac(exe); err == nil {
			os.RemoveAll(vecchio(app))
		}
		return
	}
	os.Remove(vecchio(exe))
}

// Riavvia chiude questa copia e apre quella appena installata.
func (a *App) Riavvia() error {
	exe, err := eseguibile()
	if err != nil {
		return err
	}
	var avvio *exec.Cmd
	switch {
	case goruntime.GOOS == "darwin" && Modo == "finestra":
		app, err := pacchettoMac(exe)
		if err != nil {
			return err
		}
		avvio = exec.Command("open", "-n", app)
	case Modo == "browser":
		// stesso indirizzo; la pagina già aperta si ricarica da sola, senza aprirne un'altra
		args := []string{}
		for _, x := range os.Args[1:] {
			if x != "-riavvio" && x != "-non-aprire" {
				args = append(args, x)
			}
		}
		avvio = exec.Command(exe, append(args, "-riavvio")...)
		avvio.Stdin, avvio.Stdout, avvio.Stderr = os.Stdin, os.Stdout, os.Stderr
	default:
		avvio = exec.Command(exe)
	}
	// da qui in poi nessuna modifica ai dati: la copia nuova li riapre appena questa li libera
	a.mu.Lock()
	a.err = errors.New("FinanceTracker si sta riavviando")
	a.mu.Unlock()
	Chiudi(a)
	go func() {
		time.Sleep(300 * time.Millisecond) // la risposta a questa chiamata arriva prima della chiusura
		if err := riavviaQui(exe, avvio); err != nil {
			fmt.Fprintln(os.Stderr, "riavvio:", err)
		}
		a.ui.Esci()
	}()
	return nil
}
