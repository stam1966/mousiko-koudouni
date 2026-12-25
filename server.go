package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed web
var webFS embed.FS

const appVersion = "1.1.0"

type app struct {
	e       *engine
	lib     *library
	pl      *player
	dataDir string
	port    int
	quit    func()
	restart func()
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

type holidayView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	From string `json:"from"`
	To   string `json:"to"`
}

func (a *app) holidays(t time.Time) []holidayView {
	y := t.Year() // σχολικό έτος
	if t.Month() < 8 {
		y--
	}
	lo, hi := day(y, 9, 11), day(y+1, 9, 10)
	var out []holidayView
	for _, h := range holidayDefs {
		for _, yy := range []int{y, y + 1} {
			f, to := h.rng(yy)
			if !f.Before(lo) && !f.After(hi) {
				out = append(out, holidayView{h.id, h.name, f.Format("2006-01-02"), to.Format("2006-01-02")})
			}
		}
	}
	return out
}

func freeName(dir, name string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 2; ; i++ {
		if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
			return name
		}
		name = fmt.Sprintf("%s (%d)%s", base, i, ext)
	}
}

func cleanName(n string) string {
	n = filepath.Base(strings.ReplaceAll(n, "\\", "/"))
	n = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, n)
	return strings.TrimLeft(strings.TrimSpace(n), ".")
}

func (a *app) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		b, err := webFS.ReadFile("web/" + p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		switch filepath.Ext(p) {
		case ".html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
		case ".ttf":
			w.Header().Set("Content-Type", "font/ttf")
			w.Header().Set("Cache-Control", "max-age=86400")
		case ".js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
		case ".css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
		}
		w.Write(b)
	})
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, a.e.status()) })
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		a.e.mu.Lock()
		hits := map[string][]string{}
		for i := range a.e.cfg.Lists {
			hits[a.e.cfg.Lists[i].ID] = a.lib.wishHits(&a.e.cfg.Lists[i])
		}
		b, _ := json.Marshal(a.e.cfg)
		rev := a.e.rev
		_, season := a.e.pool("season", a.e.now())
		a.e.mu.Unlock()
		writeJSON(w, map[string]any{"rev": rev, "config": json.RawMessage(b), "library": a.lib.all(), "melodies": melodies, "hits": hits, "season": season,
			"holidays": a.holidays(a.e.now()), "version": appVersion, "folder": a.lib.dir, "autostart": autostartOn()})
	})
	mux.HandleFunc("POST /api/config", func(w http.ResponseWriter, r *http.Request) {
		var c Config
		if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&c); err != nil {
			fail(w, 400, "Οι ρυθμίσεις δεν διαβάστηκαν.")
			return
		}
		if err := c.check(); err != nil {
			fail(w, 400, err.Error())
			return
		}
		a.e.mu.Lock()
		if r.Header.Get("X-Rev") != fmt.Sprint(a.e.rev) { // άλλαξε από άλλο παράθυρο: μην το σβήσεις
			a.e.mu.Unlock()
			fail(w, 409, "Κάτι άλλαξε σε άλλο παράθυρο. Φορτώθηκε η νέα εικόνα, κάντε ξανά την αλλαγή σας.")
			return
		}
		old := a.e.cfg
		// αυτά αλλάζουν μόνο με εντολές
		c.Version, c.Enabled, c.Vol, c.Muted, c.Rain = 1, old.Enabled, old.Vol, old.Muted, old.Rain
		a.e.cfg = c
		err := a.e.save()
		if err != nil {
			a.e.cfg = old
		} else {
			a.e.rev++
		}
		rev := a.e.rev
		a.e.mu.Unlock()
		if err != nil {
			fail(w, 500, "Δεν αποθηκεύτηκε: "+err.Error())
			return
		}
		writeJSON(w, map[string]int64{"rev": rev})
	})
	mux.HandleFunc("POST /api/lists/restore", func(w http.ResponseWriter, r *http.Request) {
		a.e.mu.Lock()
		defer a.e.mu.Unlock()
		n := 0
		for _, d := range defaultLists() {
			found := false
			for i := range a.e.cfg.Lists {
				if a.e.cfg.Lists[i].ID == d.ID {
					found = true
				}
			}
			if !found {
				a.e.cfg.Lists = append(a.e.cfg.Lists, d)
				n++
			}
		}
		if err := a.e.save(); err != nil {
			fail(w, 500, err.Error())
			return
		}
		a.e.rev++
		writeJSON(w, map[string]int{"added": n})
	})
	mux.HandleFunc("POST /api/cmd", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Do  string `json:"do"`
			Arg string `json:"arg"`
			Val int    `json:"val"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&q) != nil {
			fail(w, 400, "Μη έγκυρη εντολή.")
			return
		}
		msg := ""
		switch q.Do {
		case "folder":
			openPath(a.lib.dir)
		case "rescan":
			go a.lib.scan()
		case "autostart":
			if err := setAutostart(q.Val == 1); err != nil {
				msg = "Δεν άλλαξε η αυτόματη εκκίνηση: " + err.Error()
			}
		case "restart":
			go func() { time.Sleep(300 * time.Millisecond); a.restart() }()
		case "quit":
			go func() { time.Sleep(300 * time.Millisecond); a.quit() }()
		default:
			msg = a.e.command(q.Do, q.Arg, q.Val)
		}
		if msg != "" {
			fail(w, 400, msg)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/upload", func(w http.ResponseWriter, r *http.Request) {
		name := cleanName(r.URL.Query().Get("name"))
		if name == "" || !supported(name) {
			fail(w, 400, "Δέχεται αρχεία MP3, WAV και OGG.")
			return
		}
		if r.ContentLength > 0 { // το ίδιο αρχείο δεύτερη φορά: δεν το διπλογράφει
			if fi, err := os.Stat(filepath.Join(a.lib.dir, name)); err == nil && fi.Size() == r.ContentLength {
				writeJSON(w, map[string]any{"path": name, "same": true})
				return
			}
		}
		name = freeName(a.lib.dir, name)
		p := filepath.Join(a.lib.dir, name)
		f, err := os.Create(p + ".part")
		if err != nil {
			fail(w, 500, "Δεν αποθηκεύτηκε το αρχείο: "+err.Error())
			return
		}
		_, err = io.Copy(f, io.LimitReader(r.Body, 1<<30))
		if e := f.Close(); err == nil {
			err = e
		}
		if err == nil {
			err = os.Rename(p+".part", p)
		}
		if err != nil {
			os.Remove(p + ".part")
			fail(w, 500, "Δεν αποθηκεύτηκε το αρχείο: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"path": name})
	})
	mux.HandleFunc("POST /api/backup", func(w http.ResponseWriter, r *http.Request) {
		p, err := a.backup()
		if err != nil {
			fail(w, 500, "Δεν έγινε αντίγραφο: "+err.Error())
			return
		}
		openPath(filepath.Dir(p))
		writeJSON(w, map[string]string{"path": p})
	})
	mux.HandleFunc("POST /api/restorezip", func(w http.ResponseWriter, r *http.Request) {
		n, err := a.restoreZip(r.Body)
		if err != nil {
			fail(w, 400, "Δεν έγινε επαναφορά: "+err.Error())
			return
		}
		writeJSON(w, map[string]int{"files": n})
	})
	mux.HandleFunc("POST /api/delete", func(w http.ResponseWriter, r *http.Request) {
		p, err := safeJoin(a.lib.dir, r.URL.Query().Get("track"))
		if err != nil || !supported(p) {
			fail(w, 400, "Μη έγκυρο αρχείο.")
			return
		}
		if t, _, _, _, _ := a.pl.status(); t == r.URL.Query().Get("track") {
			a.pl.skip()
		}
		if err := os.Remove(p); err != nil {
			fail(w, 500, "Δεν διαγράφηκε: "+err.Error())
			return
		}
		a.lib.scan()
		writeJSON(w, map[string]bool{"ok": true})
	})
	return a.guard(mux)
}

// guard: μόνο από αυτόν τον υπολογιστή και μόνο από τη δική μας σελίδα.
func (a *app) guard(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := fmt.Sprintf("127.0.0.1:%d", a.port)
		if r.Host != host {
			http.Error(w, "forbidden", 403)
			return
		}
		if r.Method != "GET" && r.Header.Get("Origin") != "http://"+host {
			http.Error(w, "forbidden", 403)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		h.ServeHTTP(w, r)
	})
}

func listen(port int) (net.Listener, error) {
	return net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
}
