package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newTest(t *testing.T) (*engine, *time.Time) {
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "m"), 0o755)
	lib := newLibrary(filepath.Join(d, "m"), filepath.Join(d, "lib.json"))
	e := newEngine(filepath.Join(d, "c.json"), lib, &player{})
	now := time.Date(2027, 1, 11, 8, 14, 59, 0, time.Local) // Δευτέρα
	e.now = func() time.Time { return now }
	return e, &now
}

// run: προχωρά το ρολόι και «ακούει» τον ήχο, επιστρέφει τη μέση ένταση.
func run(e *engine, now *time.Time, d time.Duration) float64 {
	b := make([]byte, outRate/4*8)
	sum, n := 0.0, 0
	for x := time.Duration(0); x < d; x += 250 * time.Millisecond {
		*now = now.Add(250 * time.Millisecond)
		e.tick()
		e.pl.Read(b)
		for i := 0; i < len(b); i += 400 {
			v := math.Float32frombits(uint32(b[i]) | uint32(b[i+1])<<8 | uint32(b[i+2])<<16 | uint32(b[i+3])<<24)
			sum += float64(v * v)
			n++
		}
	}
	return math.Sqrt(sum / float64(n))
}

func TestDay(t *testing.T) {
	e, now := newTest(t)
	e.tick()
	if e.status().Playing {
		t.Fatal("παίζει πριν την ώρα")
	}
	if v := run(e, now, 30*time.Second); v < 0.01 || !e.status().Playing || e.status().Name != "Έναρξη μαθημάτων" {
		t.Fatal("08:15 δεν παίζει", v, e.status().Name)
	}
	run(e, now, 32*time.Second)
	if e.status().Playing {
		t.Fatal("δεν σταμάτησε στο 1 λεπτό")
	}
	if v := run(e, now, time.Minute); v != 0 {
		t.Fatal("ακούγεται ήχος μετά το τέλος", v)
	}
	*now = time.Date(2027, 1, 11, 9, 39, 59, 0, time.Local)
	run(e, now, 5*time.Minute)
	s := e.status()
	if !s.Playing || s.Left < 895 || s.Left > 902 {
		t.Fatal("διάλειμμα", s.Left)
	}
	if m := e.command("extend", "", 5); m != "" {
		t.Fatal(m)
	}
	*now = time.Date(2027, 1, 11, 10, 0, 1, 0, time.Local)
	run(e, now, time.Second)
	if s := e.status(); !s.Playing || s.To != "10:05" || s.Ending {
		t.Fatal("παράταση", s.To)
	}
	*now = time.Date(2027, 1, 11, 10, 4, 50, 0, time.Local)
	run(e, now, 12*time.Second)
	if s := e.status(); !s.Ending || s.Title != "Καμπανάκι" {
		t.Fatal("μελωδία λήξης", s)
	}
	run(e, now, 20*time.Second)
	if e.status().Playing {
		t.Fatal("δεν τελείωσε")
	}
}

func TestJoinAndMiss(t *testing.T) {
	e, now := newTest(t)
	*now = time.Date(2027, 1, 11, 9, 50, 0, 0, time.Local) // ανοίγει μέσα στο διάλειμμα
	run(e, now, time.Second)
	if s := e.status(); !s.Playing || s.Left > 600 {
		t.Fatal("δεν μπήκε στη μέση του διαλείμματος")
	}
	e.command("stop", "", 0)
	run(e, now, time.Minute)
	if e.status().Playing {
		t.Fatal("ξανάρχισε μετά το Τέλος")
	}
	e2, n2 := newTest(t)
	*n2 = time.Date(2027, 1, 11, 8, 15, 40, 0, time.Local) // το σύντομο κουδούνι χάθηκε
	run(e2, n2, time.Second)
	if e2.status().Playing {
		t.Fatal("χτύπησε καθυστερημένα")
	}
}

func TestOff(t *testing.T) {
	e, now := newTest(t)
	for d, want := range map[string]string{"2026-12-25": "Διακοπές Χριστουγέννων", "2027-01-07": "Διακοπές Χριστουγέννων", "2027-01-08": "", "2027-03-15": "Καθαρά Δευτέρα", "2027-04-26": "Διακοπές Πάσχα", "2027-05-09": "Διακοπές Πάσχα", "2027-05-10": "", "2027-06-21": "Αγίου Πνεύματος", "2027-06-15": "", "2026-10-28": "28η Οκτωβρίου", "2026-11-17": "", "2027-09-10": "Θερινές διακοπές"} {
		q, _ := time.Parse("2006-01-02", d)
		if d == "2027-06-21" {
			want = "Αγίου Πνεύματος"
		}
		if g := e.cfg.offReason(q); g != want {
			t.Error(d, g, "≠", want)
		}
	}
	*now = time.Date(2026, 12, 24, 8, 14, 59, 0, time.Local)
	run(e, now, 5*time.Second)
	s := e.status()
	if s.Playing || s.Next == nil || s.Next.Date != "2027-01-08" || s.Next.Time != "08:15" {
		t.Fatal("διακοπές", s.Playing, s.Next)
	}
	*now = time.Date(2027, 1, 16, 8, 14, 59, 0, time.Local) // Σάββατο
	run(e, now, 5*time.Second)
	if e.status().Playing {
		t.Fatal("Σάββατο")
	}
}

func TestEaster(t *testing.T) {
	for y, w := range map[int]string{2024: "05-05", 2025: "04-20", 2026: "04-12", 2027: "05-02", 2028: "04-16", 2029: "04-08", 2030: "04-28"} {
		if g := easter(y).Format("01-02"); g != w {
			t.Error(y, g, w)
		}
	}
}

func TestMatch(t *testing.T) {
	ls := defaultLists()
	for f, id := range map[string]string{
		"Τάνια Τσανακλίδου - Τα Παιδιά Ζωγραφίζουν (1980).mp3": "paidia",
		"Tania Tsanaklidou - Ta paidia zografizoun.mp3":        "paidia",
		"03 Roza Rozalia.mp3":                       "lili",
		"Burger Project - Mama tha kano mpanta.mp3": "burger",
		"05. ΤΣΙΜΠΑ ΤΗ ΧΟΡΔΗ.mp3":                   "burger",
		"O Tempelis Drakos.mp3":                     "drakos",
		"Vivaldi - Winter.mp3":                      "xeimonas",
		"Holiday photos winter.mp3":                 "",
	} {
		got := ""
		for _, l := range ls {
			for _, w := range l.Wishes {
				if got == "" && w.matches(skeleton(f)) {
					got = l.ID
				}
			}
		}
		if got != id {
			t.Errorf("%s → %q, θέλαμε %q (%s)", f, got, id, skeleton(f))
		}
	}
}

func TestPools(t *testing.T) {
	e, _ := newTest(t)
	n := func(d string) string { q, _ := time.Parse("2006-01-02", d); _, s := e.pool("season", q); return s }
	for d, w := range map[string]string{"2026-12-10": "Χριστούγεννα", "2027-01-20": "Χειμώνας", "2028-02-29": "Χειμώνας", "2027-02-22": "Απόκριες", "2027-03-14": "Απόκριες", "2027-03-20": "Άνοιξη", "2027-06-03": "Τελευταίες ημέρες", "2026-10-21": "Φθινόπωρο"} {
		if n(d) != w {
			t.Error(d, n(d), w)
		}
	}
	if p, _ := e.pool("list:okt28", time.Now()); len(p) == 0 {
		t.Error("κενή λίστα χωρίς εφεδρεία")
	}
	for _, m := range melodies {
		s, g, err := analyse(m.Path, "")
		if err != nil || math.Abs(s-m.Secs) > 2 {
			t.Error(m.Path, s, g, err)
		}
	}
}

func TestConfig(t *testing.T) {
	e, _ := newTest(t)
	if err := e.save(); err != nil {
		t.Fatal(err)
	}
	e.save()
	os.WriteFile(e.path, []byte("{χαλασμένο"), 0o644)
	c, note := loadConfig(e.path)
	if note == "" || len(c.Days[0]) != 5 {
		t.Fatal("δεν ανακτήθηκε", note)
	}
	b, _ := json.Marshal(c)
	json.Unmarshal(b, &c)
	c.Days[0][0].Start = "25:00"
	if c.check() == nil {
		t.Fatal("δέχτηκε λάθος ώρα")
	}
	for _, p := range []string{"../x.mp3", "/etc/x.mp3", ""} {
		if _, err := safeJoin("/m", p); err == nil {
			t.Fatal(p)
		}
	}
}

func TestBroken(t *testing.T) { // χαλασμένα αρχεία: δεν κολλά, παίζει εφεδρεία
	e, now := newTest(t)
	os.WriteFile(filepath.Join(e.lib.dir, "x.mp3"), []byte("δεν είμαι mp3 αλήθεια"), 0o644)
	os.WriteFile(filepath.Join(e.lib.dir, "y.wav"), []byte("RIFF1234WAVEfmt "), 0o644)
	os.WriteFile(filepath.Join(e.lib.dir, "z.ogg"), nil, 0o644)
	e.lib.scan()
	for _, x := range e.lib.all() {
		if x.Err == "" {
			t.Error(x.Path, "θεωρήθηκε καλό")
		}
	}
	for d := range e.cfg.Days {
		for i := range e.cfg.Days[d] {
			e.cfg.Days[d][i].Music = "all"
		}
	}
	if v := run(e, now, 10*time.Second); v < 0.01 {
		t.Fatal("σιωπή", v)
	}
}

func TestFormats(t *testing.T) {
	d := os.Getenv("AUDIO_SAMPLES")
	if d == "" {
		t.Skip()
	}
	fs, _ := os.ReadDir(d)
	for _, f := range fs {
		s, g, err := analyse(f.Name(), d)
		t.Log(f.Name(), s, g, err)
		if err != nil || math.Abs(s-10) > 0.2 {
			t.Error(f.Name(), s, err)
		}
	}
}

func TestSeqOnce(t *testing.T) {
	e, _ := newTest(t)
	pool := []string{"melody:odi", "melody:eliza", "melody:cancan"}
	next := e.chooser(pool, true, true)
	for _, w := range pool {
		if s, p, _ := next(); s == nil || p != w {
			t.Fatal(p, w)
		}
	}
	if s, _, _ := next(); s != nil {
		t.Fatal("επανέλαβε τη λίστα")
	}
	next = e.chooser(pool, true, false)
	for i := 0; i < 7; i++ {
		if _, p, _ := next(); p != pool[i%3] {
			t.Fatal(i, p)
		}
	}
}

func TestBackup(t *testing.T) {
	e, _ := newTest(t)
	os.WriteFile(filepath.Join(e.lib.dir, "τραγούδι.mp3"), []byte("abc"), 0o644)
	e.lib.scan()
	a := &app{e: e, lib: e.lib, pl: e.pl, dataDir: t.TempDir()}
	e.cfg.Days[0][0].Start = "08:10"
	p, err := a.backup()
	if err != nil {
		t.Fatal(err)
	}
	e.cfg = defaultConfig()
	os.Remove(filepath.Join(e.lib.dir, "τραγούδι.mp3"))
	f, _ := os.Open(p)
	n, err := a.restoreZip(f)
	f.Close()
	if err != nil || n != 1 || e.cfg.Days[0][0].Start != "08:10" {
		t.Fatal(n, err)
	}
	if b, _ := os.ReadFile(filepath.Join(e.lib.dir, "τραγούδι.mp3")); string(b) != "abc" {
		t.Fatal("η μουσική δεν γύρισε")
	}
	g, _ := os.Open(filepath.Join("lists.json"))
	defer g.Close()
	if _, err := a.restoreZip(g); err == nil {
		t.Fatal("δέχτηκε άσχετο αρχείο")
	}
	time.Sleep(100 * time.Millisecond)
}

func TestTwoWindows(t *testing.T) { // το δεύτερο παράθυρο δεν σβήνει τις αλλαγές του πρώτου
	e, _ := newTest(t)
	a := &app{e: e, lib: e.lib, pl: e.pl, dataDir: t.TempDir(), port: 1234}
	h := a.handler()
	post := func(rev int64, name string) int {
		c := defaultConfig()
		c.Lists[0].Name = name
		b, _ := json.Marshal(c)
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/api/config", bytes.NewReader(b))
		r.Header.Set("Origin", "http://127.0.0.1:1234")
		r.Header.Set("X-Rev", fmt.Sprint(rev))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	old := e.rev
	if c := post(old, "Α"); c != 200 {
		t.Fatal(c)
	}
	if c := post(old, "Β"); c != 409 || e.cfg.Lists[0].Name != "Α" {
		t.Fatal(c, e.cfg.Lists[0].Name)
	}
}
