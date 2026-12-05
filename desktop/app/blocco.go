package app

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

// attesaBlocco: quanto aspetta una copia nuova che la vecchia liberi i dati (riavvio dopo un aggiornamento).
var attesaBlocco = 8 * time.Second

// ErrGiaAperto: un'altra copia di FinanceTracker (finestra o versione browser) usa già gli stessi dati.
var ErrGiaAperto = errors.New("FinanceTracker è già aperto (nella finestra o nel browser): chiudi l'altra copia e riprova. " +
	"Aperte insieme si sovrascriverebbero i dati a vicenda")

// bloccaDati prende un blocco esclusivo sulla cartella dei dati per tutta la vita del processo.
// Il sistema lo rilascia da solo se il programma si chiude o si blocca, quindi non resta mai «appeso».
func bloccaDati(home string) (*os.File, error) {
	if err := os.MkdirAll(home, 0o700); err != nil {
		return nil, err
	}
	// dati personali: leggibili solo dall'utente (anche le cartelle create dalle versioni precedenti)
	os.Chmod(home, 0o700)
	f, err := os.OpenFile(filepath.Join(home, ".in_uso"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	// dopo un aggiornamento la copia vecchia può metterci un attimo a chiudersi: si riprova per qualche secondo
	err = bloccaFile(f)
	for fine := time.Now().Add(attesaBlocco); err != nil && time.Now().Before(fine); {
		time.Sleep(500 * time.Millisecond)
		err = bloccaFile(f)
	}
	if err != nil {
		f.Close()
		return nil, ErrGiaAperto
	}
	return f, nil
}
