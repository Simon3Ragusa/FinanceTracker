package core

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Backup giornaliero (vedi archivio.py): a ogni avvio, al massimo uno al giorno, uno zip di data/*.json
// ed estratti in HOME/backup, tenendo gli ultimi BackupDaTenere. La sessione Telegram non va mai nei backup.

const BackupDaTenere = 14

func (a *Archivio) BackupDir() string { return filepath.Join(a.Home, "backup") }

// BackupGiornaliero ritorna il percorso dello zip creato ("" se quello di oggi c'è già o non c'è nulla).
func (a *Archivio) BackupGiornaliero(s Settings, oggi time.Time) (string, error) {
	dir := a.BackupDir()
	dest := filepath.Join(dir, "backup_"+oggi.Format("2006-01-02")+".zip")
	if _, err := os.Stat(dest); err == nil {
		return "", nil
	}
	type voce struct{ path, nome string }
	var file []voce
	js, _ := filepath.Glob(filepath.Join(a.DataDir(), "*.json"))
	sort.Strings(js)
	for _, p := range js {
		file = append(file, voce{p, "data/" + filepath.Base(p)})
	}
	xl, _ := filepath.Glob(filepath.Join(a.Risolvi(s.OutputDir), "*.xlsx"))
	sort.Strings(xl)
	for _, p := range xl {
		n := filepath.Base(p)
		if !strings.HasPrefix(n, "~$") && !strings.HasSuffix(n, ".tmp.xlsx") {
			file = append(file, voce{p, "Estratti/" + n})
		}
	}
	if len(file) == 0 {
		return "", nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tmp := strings.TrimSuffix(dest, ".zip") + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	z := zip.NewWriter(out)
	for _, v := range file {
		in, err := os.Open(v.path)
		if err != nil {
			continue // es. file bloccato: meglio un backup parziale che nessuno
		}
		w, err := z.Create(v.nome)
		if err == nil {
			_, err = io.Copy(w, in)
		}
		in.Close()
		if err != nil {
			z.Close()
			out.Close()
			os.Remove(tmp)
			return "", err
		}
	}
	if err := z.Close(); err != nil {
		out.Close()
		os.Remove(tmp)
		return "", err
	}
	out.Close()
	if err := os.Rename(tmp, dest); err != nil {
		return "", err
	}
	vecchi, _ := filepath.Glob(filepath.Join(dir, "backup_*.zip"))
	sort.Strings(vecchi)
	for len(vecchi) > BackupDaTenere {
		os.Remove(vecchi[0])
		vecchi = vecchi[1:]
	}
	return dest, nil
}
