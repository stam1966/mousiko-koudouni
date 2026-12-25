package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

//go:embed melodies/*.mp3
var melodyFS embed.FS

//go:embed lists.json
var listsJSON []byte

type Bell struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Start string `json:"start"` // ΩΩ:ΛΛ
	Dur   int    `json:"dur"`   // δευτερόλεπτα
	Music string `json:"music"` // season | all | list:<id> | melody:<όνομα> | track:<αρχείο>
	End   string `json:"end"`   // μελωδία λήξης ή κενό
	Vol   int    `json:"vol"`
}

type Wish struct {
	T string `json:"t"`
	A string `json:"a"`
}

type List struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Mode   string   `json:"mode"` // "" όλο τον χρόνο, "date", "easter"
	From   string   `json:"from,omitempty"`
	To     string   `json:"to,omitempty"` // MM-DD
	EFrom  int      `json:"efrom,omitempty"`
	ETo    int      `json:"eto,omitempty"` // ημέρες από το Πάσχα
	Only   bool     `json:"only"`          // στη γιορτή παίζει μόνο αυτή
	Mix    bool     `json:"mix"`           // μπαίνει και στη μουσική εποχής
	Seq    bool     `json:"seq"`           // με τη σειρά αντί για τυχαία
	Tracks []string `json:"tracks"`
	Wishes []Wish   `json:"wishes"`
	Note   string   `json:"note,omitempty"`
}

type Off struct {
	Name string `json:"name"`
	From string `json:"from"` // ΕΕΕΕ-ΜΜ-ΗΗ
	To   string `json:"to"`
}

type Config struct {
	Version  int             `json:"version"`
	Enabled  bool            `json:"enabled"`
	Vol      int             `json:"vol"`
	Days     [7][]Bell       `json:"days"` // 0 = Δευτέρα
	Lists    []List          `json:"lists"`
	Holidays map[string]bool `json:"holidays"` // ποιες αργίες ισχύουν
	Offs     []Off           `json:"offs"`
	Muted    string          `json:"muted"` // ημερομηνία που σιγήθηκε
	Rain     string          `json:"rain"`
	Once     bool            `json:"once"` // η λίστα παίζει μία φορά, χωρίς επανάληψη
}

func defaultLists() []List {
	var l []List
	if err := json.Unmarshal(listsJSON, &l); err != nil {
		panic(err)
	}
	for i := range l {
		if l[i].Tracks == nil {
			l[i].Tracks = []string{}
		}
		if l[i].Wishes == nil {
			l[i].Wishes = []Wish{}
		}
	}
	return l
}

// Το ωράριο του Δημοτικού από το «Κουδούνι Σχολείου» 2.8. Όλα αλλάζουν από την οθόνη.
var defaultDay = []Bell{
	{Name: "Έναρξη μαθημάτων", Start: "08:15", Dur: 60, Music: "melody:odi", Vol: 80},
	{Name: "1ο διάλειμμα", Start: "09:40", Dur: 1200, Music: "season", End: "melody:kampanaki", Vol: 70},
	{Name: "2ο διάλειμμα", Start: "11:30", Dur: 900, Music: "season", End: "melody:kampanaki", Vol: 70},
	{Name: "3ο διάλειμμα", Start: "12:25", Dur: 600, Music: "season", End: "melody:kampanaki", Vol: 70},
	{Name: "Λήξη μαθημάτων", Start: "13:15", Dur: 60, Music: "melody:cancan", Vol: 80},
}

func defaultConfig() Config {
	c := Config{Version: 1, Enabled: true, Vol: 80, Lists: defaultLists(), Holidays: map[string]bool{}, Offs: []Off{}}
	for _, h := range holidayDefs {
		c.Holidays[h.id] = h.on
	}
	for d := 0; d < 7; d++ {
		c.Days[d] = []Bell{}
		if d < 5 {
			for i, x := range defaultDay {
				x.ID = fmt.Sprintf("d%d_%d", d, i)
				c.Days[d] = append(c.Days[d], x)
			}
		}
	}
	return c
}

var hhmm = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
var mmdd = regexp.MustCompile(`^(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`)

func (c *Config) check() error {
	if c.Vol < 0 || c.Vol > 100 {
		return errors.New("Η γενική ένταση πρέπει να είναι από 0 έως 100.")
	}
	if c.Holidays == nil {
		c.Holidays = map[string]bool{}
	}
	if c.Offs == nil {
		c.Offs = []Off{}
	}
	ids := map[string]bool{}
	for d := range c.Days {
		if c.Days[d] == nil {
			c.Days[d] = []Bell{}
		}
		for i := range c.Days[d] {
			b := &c.Days[d][i]
			if !hhmm.MatchString(b.Start) {
				return fmt.Errorf("Η ώρα του «%s» δεν είναι σωστή.", b.Name)
			}
			if b.Dur < 1 || b.Dur > 4*3600 {
				return fmt.Errorf("Η διάρκεια του «%s» πρέπει να είναι από 1 δευτερόλεπτο έως 4 ώρες.", b.Name)
			}
			if b.Vol < 0 || b.Vol > 100 {
				return fmt.Errorf("Η ένταση του «%s» δεν είναι σωστή.", b.Name)
			}
			if b.ID == "" || ids[b.ID] {
				b.ID = fmt.Sprintf("b%d_%d_%d", d, i, time.Now().UnixNano())
			}
			ids[b.ID] = true
		}
		sort.SliceStable(c.Days[d], func(i, j int) bool { return c.Days[d][i].Start < c.Days[d][j].Start })
	}
	for i := range c.Lists {
		l := &c.Lists[i]
		if l.Tracks == nil {
			l.Tracks = []string{}
		}
		if l.Wishes == nil {
			l.Wishes = []Wish{}
		}
		if l.Mode == "date" && (!mmdd.MatchString(l.From) || !mmdd.MatchString(l.To)) {
			return fmt.Errorf("Οι ημερομηνίες της λίστας «%s» δεν είναι σωστές.", l.Name)
		}
	}
	for _, o := range c.Offs {
		a, e1 := time.Parse("2006-01-02", o.From)
		b, e2 := time.Parse("2006-01-02", o.To)
		if e1 != nil || e2 != nil || b.Before(a) {
			return fmt.Errorf("Οι ημερομηνίες του «%s» δεν είναι σωστές.", o.Name)
		}
	}
	return nil
}

func saveJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if e := f.Sync(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if old, e := os.ReadFile(path); e == nil && len(old) > 0 {
		os.WriteFile(path+".bak", old, 0o644)
	}
	return os.Rename(tmp, path)
}

func loadConfig(path string) (Config, string) {
	for _, p := range []string{path, path + ".bak"} {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var c Config
		if json.Unmarshal(b, &c) == nil && c.Version > 0 && c.check() == nil {
			if p != path {
				return c, "Οι ρυθμίσεις ήταν χαλασμένες και ανακτήθηκαν από το αντίγραφο."
			}
			return c, ""
		}
		os.WriteFile(p+".xalasmeno", b, 0o644)
	}
	return defaultConfig(), ""
}

// safeJoin: μόνο μέσα στον φάκελο μουσικής.
func safeJoin(dir, rel string) (string, error) {
	rel = filepath.FromSlash(rel)
	if rel == "" || !filepath.IsLocal(rel) {
		return "", errors.New("μη έγκυρο όνομα αρχείου")
	}
	return filepath.Join(dir, rel), nil
}

// ---- ημερολόγιο ----

func easter(y int) time.Time { // ορθόδοξο Πάσχα
	a, b, c := y%4, y%7, y%19
	d := (19*c + 15) % 30
	e := (2*a + 4*b - d + 34) % 7
	m := (d + e + 114) / 31
	day := (d+e+114)%31 + 1
	return time.Date(y, time.Month(m), day+13, 0, 0, 0, 0, time.UTC)
}

type hdef struct {
	id, name string
	on       bool
	rng      func(y int) (time.Time, time.Time)
}

func day(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC) }
func fixed(m, d int) func(int) (time.Time, time.Time) {
	return func(y int) (time.Time, time.Time) { return day(y, m, d), day(y, m, d) }
}
func east(a, b int) func(int) (time.Time, time.Time) {
	return func(y int) (time.Time, time.Time) { e := easter(y); return e.AddDate(0, 0, a), e.AddDate(0, 0, b) }
}

var holidayDefs = []hdef{
	{"okt28", "28η Οκτωβρίου", true, fixed(10, 28)},
	{"noe17", "17 Νοεμβρίου (γιορτή, χωρίς κουδούνια)", false, fixed(11, 17)},
	{"xmas", "Διακοπές Χριστουγέννων", true, func(y int) (time.Time, time.Time) { return day(y, 12, 24), day(y+1, 1, 7) }},
	{"kathara", "Καθαρά Δευτέρα", true, east(-48, -48)},
	{"mar25", "25η Μαρτίου", true, fixed(3, 25)},
	{"pasxa", "Διακοπές Πάσχα", true, east(-6, 7)},
	{"mai1", "Πρωτομαγιά", true, fixed(5, 1)},
	{"pnevma", "Αγίου Πνεύματος", true, east(50, 50)},
	{"kalokairi", "Θερινές διακοπές", true, func(y int) (time.Time, time.Time) { return day(y, 6, 16), day(y, 9, 10) }},
}

func dateOf(t time.Time) time.Time { return day(t.Year(), int(t.Month()), t.Day()) }

// offReason: γιατί δεν χτυπά σήμερα ("" = χτυπά κανονικά).
func (c *Config) offReason(t time.Time) string {
	d := dateOf(t)
	in := func(a, b time.Time) bool { return !d.Before(a) && !d.After(b) }
	for _, h := range holidayDefs {
		if !c.Holidays[h.id] {
			continue
		}
		for _, y := range []int{d.Year() - 1, d.Year()} {
			if a, b := h.rng(y); in(a, b) {
				return h.name
			}
		}
	}
	for _, o := range c.Offs {
		a, e1 := time.Parse("2006-01-02", o.From)
		b, e2 := time.Parse("2006-01-02", o.To)
		if e1 == nil && e2 == nil && in(a, b) {
			if o.Name == "" {
				return "Εξαίρεση"
			}
			return o.Name
		}
	}
	if c.Muted == d.Format("2006-01-02") {
		return "Σίγαση για σήμερα"
	}
	return ""
}

func weekday(t time.Time) int { return (int(t.Weekday()) + 6) % 7 }

// active: ισχύει η λίστα σήμερα; και πόσες ημέρες διαρκεί (για να κερδίζει η πιο ειδική).
func (l *List) active(t time.Time) (bool, int) {
	d := dateOf(t)
	switch l.Mode {
	case "date":
		md := d.Format("01-02")
		a, _ := time.Parse("2006-01-02", "2024-"+l.From)
		b, _ := time.Parse("2006-01-02", "2024-"+l.To)
		n := int(b.Sub(a).Hours()/24) + 1
		if l.From <= l.To {
			return md >= l.From && md <= l.To, n
		}
		return md >= l.From || md <= l.To, n + 366
	case "easter":
		e := easter(d.Year())
		return !d.Before(e.AddDate(0, 0, l.EFrom)) && !d.After(e.AddDate(0, 0, l.ETo)), l.ETo - l.EFrom + 1
	}
	return false, 0
}

// ---- ταίριασμα τίτλων: ελληνικά και greeklish καταλήγουν στην ίδια γραφή ----

var accents = strings.NewReplacer("ά", "α", "έ", "ε", "ή", "η", "ί", "ι", "ϊ", "ι", "ΐ", "ι", "ό", "ο", "ύ", "υ", "ϋ", "υ", "ΰ", "υ", "ώ", "ω", "ς", "σ", "ʼ", "", "\u0301", "", "\u0308", "")
var grLat = strings.NewReplacer("ου", "u", "αι", "e", "ει", "i", "οι", "i", "μπ", "b", "ντ", "d", "γκ", "g", "γγ", "g", "τσ", "ts", "τζ", "tz",
	"αυ", "av", "ευ", "ev", "α", "a", "β", "v", "γ", "g", "δ", "d", "ε", "e", "ζ", "z", "η", "i", "θ", "t", "ι", "i", "κ", "k", "λ", "l", "μ", "m", "ν", "n",
	"ξ", "x", "ο", "o", "π", "p", "ρ", "r", "σ", "s", "τ", "t", "υ", "i", "φ", "f", "χ", "h", "ψ", "ps", "ω", "o")
var latFix = strings.NewReplacer("th", "t", "ch", "h", "ph", "f", "ks", "x", "ou", "u", "ai", "e", "ei", "i", "oi", "i", "mp", "b", "nt", "d", "gk", "g", "gg", "g", "au", "av", "af", "av", "eu", "ev", "ef", "ev", "y", "i", "w", "o", "c", "k", "b", "b", "dh", "d")

func skeleton(s string) string {
	s = grLat.Replace(accents.Replace(strings.ToLower(s)))
	var words []string
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') }) {
		w = latFix.Replace(w)
		o := []byte{}
		for i := 0; i < len(w); i++ { // διπλά γράμματα → ένα
			if len(o) == 0 || o[len(o)-1] != w[i] {
				o = append(o, w[i])
			}
		}
		words = append(words, string(o))
	}
	return " " + strings.Join(words, " ") + " "
}

func (w Wish) matches(sk string) bool {
	t := skeleton(w.T)
	if len(strings.ReplaceAll(t, " ", "")) < 4 {
		return false
	}
	if strings.Contains(sk, t) {
		if len(strings.Fields(t)) > 1 {
			return true
		}
		// μονολεκτικός τίτλος: θέλουμε και τον καλλιτέχνη
		for _, a := range strings.Fields(skeleton(w.A)) {
			if len(a) > 3 && strings.Contains(sk, " "+a+" ") {
				return true
			}
		}
	}
	return false
}
