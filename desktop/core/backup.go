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

// Daily backup: at every start, at most one a day, a zip of data/*.json and the statements in
// HOME/backup, keeping the last BackupsToKeep. The Telegram session never goes into the backups.

const BackupsToKeep = 14

func (a *Store) BackupDir() string { return filepath.Join(a.Home, "backup") }

// DailyBackup returns the path of the zip created ("" if today's is already there or there is nothing to save).
func (a *Store) DailyBackup(s Settings, today time.Time) (string, error) {
	dir := a.BackupDir()
	dest := filepath.Join(dir, "backup_"+today.Format("2006-01-02")+".zip")
	if _, err := os.Stat(dest); err == nil {
		return "", nil
	}
	type entry struct{ path, name string }
	var files []entry
	js, _ := filepath.Glob(filepath.Join(a.DataDir(), "*.json"))
	sort.Strings(js)
	for _, p := range js {
		files = append(files, entry{p, "data/" + filepath.Base(p)})
	}
	xl, _ := filepath.Glob(filepath.Join(a.Resolve(s.OutputDir), "*.xlsx"))
	sort.Strings(xl)
	for _, p := range xl {
		n := filepath.Base(p)
		if !strings.HasPrefix(n, "~$") && !strings.HasSuffix(n, ".tmp.xlsx") {
			files = append(files, entry{p, "Estratti/" + n})
		}
	}
	if len(files) == 0 {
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
	for _, v := range files {
		in, err := os.Open(v.path)
		if err != nil {
			continue // e.g. a locked file: better a partial backup than none
		}
		w, err := z.Create(v.name)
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
	old, _ := filepath.Glob(filepath.Join(dir, "backup_*.zip"))
	sort.Strings(old)
	for len(old) > BackupsToKeep {
		os.Remove(old[0])
		old = old[1:]
	}
	return dest, nil
}
