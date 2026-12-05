//go:build !windows

package app

import (
	"os"
	"os/exec"
	"syscall"
)

// riavviaQui: la versione browser si sostituisce nello stesso processo (resta nella stessa finestra
// del Terminale); l'app con la finestra apre la copia nuova.
func riavviaQui(exe string, avvio *exec.Cmd) error {
	if Modo == "browser" {
		return syscall.Exec(exe, append([]string{exe}, avvio.Args[1:]...), os.Environ())
	}
	return avvio.Start()
}
