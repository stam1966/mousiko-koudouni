// Μουσικό Κουδούνι — μουσική στα κουδούνια και στα διαλείμματα του σχολείου.
// Ιδέα και σχεδιασμός: Σταμάτης Κοκολόγος, εκπαιδευτικός ΠΕ70, 22ο Δημοτικό Σχολείο Λαμίας
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func main() {
	port := flag.Int("port", 8795, "θύρα")
	data := flag.String("data", "", "φάκελος στοιχείων")
	hidden := flag.Bool("hidden", false, "χωρίς παράθυρο (εκκίνηση με τα Windows)")
	wait := flag.Bool("wait", false, "περίμενε να κλείσει η προηγούμενη")
	flag.Parse()
	url := fmt.Sprintf("http://127.0.0.1:%d/", *port)

	ln, err := listen(*port)
	for i := 0; err != nil && *wait && i < 40; i++ {
		time.Sleep(250 * time.Millisecond)
		ln, err = listen(*port)
	}
	if err != nil { // τρέχει ήδη: δείξε το παράθυρό της
		if !*hidden {
			openWindow(url, "")
		}
		return
	}
	dir := *data
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, "Documents", "Μουσικό Κουδούνι")
	}
	music := filepath.Join(dir, "Μουσική")
	if err := os.MkdirAll(music, 0o755); err != nil {
		fatal("Δεν δημιουργήθηκε ο φάκελος στα Έγγραφα:\n" + err.Error())
	}
	logPath := filepath.Join(dir, "app.log")
	if fi, err := os.Stat(logPath); err == nil && fi.Size() > 1<<20 {
		os.Rename(logPath, logPath+".old")
	}
	if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		log.SetOutput(f)
	}
	log.Println("Έναρξη", appVersion)

	pl := &player{}
	lib := newLibrary(music, filepath.Join(dir, "vivliothiki.json"))
	e := newEngine(filepath.Join(dir, "rythmiseis.json"), lib, pl)
	a := &app{e: e, lib: lib, pl: pl, dataDir: dir, port: *port}
	done := make(chan struct{})
	var once sync.Once
	a.quit = func() {
		once.Do(func() { log.Println("Έξοδος"); keepAwake(false); trayQuit(); close(done) })
	}
	a.restart = func() { ln.Close(); relaunch(*port, dir); a.quit() }

	if autostartOn() { // νέα έκδοση: ενημέρωσε το αντίγραφο που ξεκινά με τα Windows
		if err := syncInstalled(); err != nil {
			log.Println("Ενημέρωση αντιγράφου:", err)
		}
	}
	go lib.scan()
	go func() { // ήχος: αν η κάρτα δεν ανοίγει, ξαναδοκιμάζει
		if err := startOutput(pl); err != nil {
			log.Println("Ήχος:", err)
			e.mu.Lock()
			e.audio = "Δεν βρέθηκε έξοδος ήχου. Ελέγξτε το καλώδιο και περιμένετε: ξαναδοκιμάζει μόνο του κάθε λεπτό."
			e.mu.Unlock()
			// Η κάρτα μπορεί να αργεί στο άνοιγμα των Windows ή να λείπει το καλώδιο.
			// Η βιβλιοθήκη ήχου ανοίγει μία φορά ανά εκτέλεση, γι' αυτό ξεκινά πάλι όλη η εφαρμογή.
			time.Sleep(time.Minute)
			a.restart()
			return
		}
		watchOutput(e, pl, a.restart)
	}()
	go func() {
		keepAwake(true)
		for {
			e.tick()
			time.Sleep(250 * time.Millisecond)
		}
	}()
	go func() { log.Println(http.Serve(ln, a.handler())) }()
	if !*hidden {
		openWindow(url, dir)
	}
	tray(a, url)
	<-done
}

// watchOutput: αν η κάρτα ήχου σταματήσει να ζητά ήχο, το δείχνει στην οθόνη.
func watchOutput(e *engine, pl *player, restart func()) {
	var last int64 = -1
	bad := 0
	for {
		time.Sleep(2 * time.Second)
		_, _, _, _, n := pl.status()
		err := outputErr()
		if n == last || err != nil {
			bad++
		} else {
			bad = 0
		}
		last = n
		msg := ""
		if bad >= 3 {
			msg = "Η έξοδος ήχου δεν ανταποκρίνεται. Ελέγξτε το καλώδιο και περιμένετε: ξαναδοκιμάζει μόνο του κάθε λεπτό."
			if err != nil && bad == 3 {
				log.Println("Ήχος:", err)
			}
		}
		e.mu.Lock()
		e.audio = msg
		e.mu.Unlock()
		if bad >= 30 { // ένα λεπτό χωρίς ήχο
			log.Println("Ο ήχος δεν επανήλθε: νέα εκκίνηση")
			restart()
			return
		}
	}
}
