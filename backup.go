package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const zipMusic = "music/"

// backup: ρυθμίσεις και όλη η μουσική σε ένα ZIP.
func (a *app) backup() (string, error) {
	dir := filepath.Join(a.dataDir, "Αντίγραφα")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, "Koudouni_backup_"+a.e.now().Format("20060102_150405")+".zip")
	f, err := os.Create(p + ".part")
	if err != nil {
		return "", err
	}
	z := zip.NewWriter(f)
	err = func() error {
		a.e.mu.Lock()
		b, err := json.MarshalIndent(&a.e.cfg, "", " ")
		a.e.mu.Unlock()
		if err != nil {
			return err
		}
		w, err := z.Create("rythmiseis.json")
		if err != nil {
			return err
		}
		if _, err = w.Write(b); err != nil {
			return err
		}
		for _, t := range a.lib.all() {
			sp, err := safeJoin(a.lib.dir, t.Path)
			if err != nil {
				return err
			}
			in, err := os.Open(sp)
			if err != nil {
				return err
			}
			w, err := z.CreateHeader(&zip.FileHeader{Name: zipMusic + t.Path, Method: zip.Store})
			if err == nil {
				_, err = io.Copy(w, in)
			}
			in.Close()
			if err != nil {
				return err
			}
		}
		return z.Close()
	}()
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(p+".part", p)
	}
	if err != nil {
		os.Remove(p + ".part")
		return "", err
	}
	return p, nil
}

// restoreZip: φέρνει τις ρυθμίσεις και όση μουσική λείπει. Δεν σβήνει και δεν αντικαθιστά μουσική.
func (a *app) restoreZip(r io.Reader) (int, error) {
	tmp, err := os.CreateTemp(a.dataDir, "epanafora-*.tmp")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	size, err := io.Copy(tmp, io.LimitReader(r, 20<<30))
	if err != nil {
		return 0, err
	}
	z, err := zip.NewReader(tmp, size)
	if err != nil {
		return 0, errors.New("το αρχείο δεν είναι αντίγραφο του Μουσικού Κουδουνιού")
	}
	var c Config
	found := false
	for _, f := range z.File {
		if f.Name == "rythmiseis.json" {
			rc, err := f.Open()
			if err != nil {
				return 0, err
			}
			err = json.NewDecoder(io.LimitReader(rc, 8<<20)).Decode(&c)
			rc.Close()
			if err != nil || c.Version < 1 {
				return 0, errors.New("οι ρυθμίσεις του αντιγράφου δεν διαβάζονται")
			}
			if err := c.check(); err != nil {
				return 0, err
			}
			found = true
		}
	}
	if !found {
		return 0, errors.New("το αρχείο δεν είναι αντίγραφο του Μουσικού Κουδουνιού")
	}
	n := 0
	for _, f := range z.File {
		if !strings.HasPrefix(f.Name, zipMusic) || !supported(f.Name) {
			continue
		}
		p, err := safeJoin(a.lib.dir, strings.TrimPrefix(f.Name, zipMusic))
		if err != nil {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return n, err
		}
		rc, err := f.Open()
		if err != nil {
			return n, err
		}
		out, err := os.Create(p + ".part")
		if err == nil {
			_, err = io.Copy(out, rc)
			if e := out.Close(); err == nil {
				err = e
			}
			if err == nil {
				err = os.Rename(p+".part", p)
			} else {
				os.Remove(p + ".part")
			}
		}
		rc.Close()
		if err != nil {
			return n, err
		}
		n++
	}
	c.Muted, c.Rain = "", ""
	a.e.mu.Lock()
	defer a.e.mu.Unlock()
	old := a.e.cfg
	a.e.cfg = c
	if err := a.e.save(); err != nil {
		a.e.cfg = old
		return n, err
	}
	a.e.rev++
	go a.lib.scan()
	return n, nil
}
