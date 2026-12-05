package app

import "os/exec"

// riavviaQui apre la copia nuova (la versione browser eredita la stessa finestra nera).
func riavviaQui(_ string, avvio *exec.Cmd) error { return avvio.Start() }
