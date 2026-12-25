package main

import (
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"
)

type playing struct {
	bell   Bell
	start  time.Time
	end    time.Time
	manual bool
	ending bool // παίζει η μελωδία λήξης
	fading bool
	list   string
}

type engine struct {
	mu    sync.Mutex
	cfg   Config
	path  string
	lib   *library
	pl    *player
	now   func() time.Time
	cur   *playing
	fired map[string]bool
	last  map[string]int64 // πότε έπαιξε κάθε κομμάτι
	seq   int64
	mu2   sync.Mutex // last, seq (καλείται από την κάρτα ήχου)
	note  string
	rev   int64  // αλλάζει όταν αλλάζουν πρόγραμμα ή λίστες
	audio string // πρόβλημα ήχου
}

func newEngine(path string, lib *library, pl *player) *engine {
	c, note := loadConfig(path)
	return &engine{rev: time.Now().UnixMilli(), cfg: c, note: note, path: path, lib: lib, pl: pl, now: time.Now, fired: map[string]bool{}, last: map[string]int64{}}
}

func bellTime(t time.Time, s string) time.Time {
	h := int(s[0]-'0')*10 + int(s[1]-'0')
	m := int(s[3]-'0')*10 + int(s[4]-'0')
	return time.Date(t.Year(), t.Month(), t.Day(), h, m, 0, 0, t.Location())
}

// pool: τι μπορεί να παίξει για μια επιλογή μουσικής, και με ποιο όνομα εμφανίζεται.
func (e *engine) pool(music string, t time.Time) ([]string, string) {
	basic := []string{}
	for _, m := range melodies[2:11] {
		basic = append(basic, m.Path)
	}
	switch {
	case strings.HasPrefix(music, "melody:"):
		if m, ok := e.lib.get(music); ok {
			return []string{music}, m.Title
		}
	case strings.HasPrefix(music, "track:"):
		p := strings.TrimPrefix(music, "track:")
		if m, ok := e.lib.get(p); ok {
			return []string{p}, m.Title
		}
	case strings.HasPrefix(music, "list:"):
		for i := range e.cfg.Lists {
			if e.cfg.Lists[i].ID == music[5:] {
				if r := e.lib.resolve(&e.cfg.Lists[i]); len(r) > 0 {
					return r, e.cfg.Lists[i].Name
				}
			}
		}
	case music == "all":
		var r []string
		for _, t := range e.lib.all() {
			if t.Err == "" {
				r = append(r, t.Path)
			}
		}
		if len(r) > 0 {
			return r, "Όλα τα αρχεία μου"
		}
	case music == "season":
		type cand struct {
			l    *List
			n    int
			trks []string
		}
		var cs []cand
		for i := range e.cfg.Lists {
			l := &e.cfg.Lists[i]
			if ok, n := l.active(t); ok {
				if r := e.lib.resolve(l); len(r) > 0 {
					cs = append(cs, cand{l, n, r})
				}
			}
		}
		sort.SliceStable(cs, func(i, j int) bool { return cs[i].n < cs[j].n })
		var r []string
		name := "Μουσική εποχής"
		if len(cs) > 0 {
			r, name = append(r, cs[0].trks...), cs[0].l.Name
			if cs[0].l.Only {
				return r, name
			}
		}
		have := map[string]bool{}
		for _, p := range r {
			have[p] = true
		}
		for i := range e.cfg.Lists {
			if l := &e.cfg.Lists[i]; l.Mix && l.Mode == "" {
				for _, p := range e.lib.resolve(l) {
					if !have[p] {
						have[p] = true
						r = append(r, p)
					}
				}
			}
		}
		if len(r) > 0 {
			return r, name
		}
	}
	return basic, "Ενσωματωμένες μελωδίες" // εφεδρεία: το κουδούνι δεν μένει ποτέ βουβό
}

// chooser: παίζει πρώτα όσα έχουν να ακουστούν περισσότερη ώρα, με τυχαία σειρά.
func (e *engine) chooser(pool []string, seq, once bool) func() (source, string, float64) {
	var mu sync.Mutex
	idx, played := 0, 0
	return func() (source, string, float64) {
		mu.Lock()
		defer mu.Unlock()
		if once && played >= len(pool) {
			return nil, "", 0
		}
		left := append([]string{}, pool...)
		if seq {
			left = append(append([]string{}, pool[idx%len(pool):]...), pool[:idx%len(pool)]...)
		}
		e.mu2.Lock()
		if !seq {
			rand.Shuffle(len(left), func(i, j int) { left[i], left[j] = left[j], left[i] })
			sort.SliceStable(left, func(i, j int) bool { return e.last[left[i]] < e.last[left[j]] })
		}
		e.mu2.Unlock()
		left = append(left, "melody:kampanaki")
		for k, p := range left {
			s, err := openSource(p, e.lib.dir)
			if err != nil {
				continue
			}
			idx += k + 1
			played++
			g := 0.6
			if t, ok := e.lib.get(p); ok {
				g = t.Gain
			}
			e.mu2.Lock()
			e.seq++
			e.last[p] = e.seq
			e.mu2.Unlock()
			return s, p, g
		}
		return nil, "", 0
	}
}

func (e *engine) volume(v int, t time.Time) float64 {
	x := float64(v) / 100 * float64(e.cfg.Vol) / 100
	if e.cfg.Rain == t.Format("2006-01-02") {
		x *= 0.45
	}
	return x * x // το αυτί ακούει λογαριθμικά
}

func (e *engine) play(b Bell, start, end time.Time, manual bool, fadeIn float64) {
	t := e.now()
	pool, name := e.pool(b.Music, t)
	seq := false
	for i := range e.cfg.Lists {
		if l := &e.cfg.Lists[i]; l.Seq && (b.Music == "list:"+l.ID || b.Music == "season" && l.Only && l.Name == name) {
			seq = true
		}
	}
	once := e.cfg.Once && len(pool) > 1
	e.cur = &playing{bell: b, start: start, end: end, manual: manual, list: name}
	e.pl.start(e.chooser(pool, seq, once), e.volume(b.Vol, t), fadeIn)
}

// tick καλείται τέσσερις φορές το δευτερόλεπτο.
func (e *engine) tick() {
	e.mu.Lock()
	defer e.mu.Unlock()
	t := e.now()
	key := t.Format("2006-01-02")
	if len(e.fired) > 400 {
		e.fired = map[string]bool{}
	}
	if e.cfg.Enabled && e.cfg.offReason(t) == "" {
		bells := e.cfg.Days[weekday(t)]
		for i := len(bells) - 1; i >= 0; i-- { // αν δύο πέφτουν μαζί, κερδίζει το πιο πρόσφατο
			b := bells[i]
			st := bellTime(t, b.Start)
			en := st.Add(time.Duration(b.Dur) * time.Second)
			k := key + b.ID + b.Start
			if t.Before(st) || e.fired[k] {
				continue
			}
			e.fired[k] = true
			if t.Before(en) && (t.Sub(st) < 20*time.Second || b.Dur >= 180) {
				for _, o := range bells[:i] { // τα προηγούμενα έχουν πια περάσει
					e.fired[key+o.ID+o.Start] = true
				}
				fade := 0.3
				if b.Dur >= 180 {
					fade = 2
				}
				e.play(b, st, en, false, fade)
				break
			}
		}
	}
	c := e.cur
	if c == nil {
		return
	}
	fade := 3 * time.Second
	if d := c.end.Sub(c.start); d < 20*time.Second {
		fade = d / 6
	}
	if !c.fading && !t.Before(c.end.Add(-fade)) {
		c.fading = true
		e.pl.fadeOut(fade.Seconds())
	}
	if !t.Before(c.end) {
		if c.bell.End != "" && !c.ending {
			b := c.bell
			b.Music = c.bell.End
			b.End = ""
			e.play(b, c.end, c.end.Add(15*time.Second), false, 0.05)
			e.cur.ending = true
			return
		}
		e.pl.fadeOut(0)
		e.cur = nil
	}
}

func (e *engine) save() error { return saveJSON(e.path, &e.cfg) }

type bellState struct {
	Bell
	EndT  string `json:"endt"`
	State string `json:"state"`
}

type status struct {
	Now      string      `json:"now"`
	Date     string      `json:"date"`
	Day      int         `json:"day"`
	Enabled  bool        `json:"enabled"`
	Off      string      `json:"off"`
	Vol      int         `json:"vol"`
	Rain     bool        `json:"rain"`
	Muted    bool        `json:"muted"`
	Playing  bool        `json:"playing"`
	Paused   bool        `json:"paused"`
	Name     string      `json:"name"`
	From     string      `json:"from"`
	To       string      `json:"to"`
	Left     int         `json:"left"`
	Total    int         `json:"total"`
	Ending   bool        `json:"ending"`
	Manual   bool        `json:"manual"`
	Title    string      `json:"title"`
	Artist   string      `json:"artist"`
	List     string      `json:"list"`
	Bells    []bellState `json:"bells"`
	Next     *nextBell   `json:"next"`
	Note     string      `json:"note"`
	Audio    string      `json:"audio"`
	LibRev   int64       `json:"librev"`
	Rev      int64       `json:"rev"`
	Scanning bool        `json:"scanning"`
}

type nextBell struct {
	Name string `json:"name"`
	Time string `json:"time"`
	Date string `json:"date"`
	In   int    `json:"in"`
}

func (e *engine) status() status {
	e.mu.Lock()
	defer e.mu.Unlock()
	t := e.now()
	key := t.Format("2006-01-02")
	s := status{Now: t.Format("15:04:05"), Date: key, Day: weekday(t), Enabled: e.cfg.Enabled, Off: e.cfg.offReason(t), Vol: e.cfg.Vol,
		Rain: e.cfg.Rain == key, Muted: e.cfg.Muted == key, Note: e.note, Audio: e.audio, Rev: e.rev, Bells: []bellState{}}
	track, _, paused, _, _ := e.pl.status()
	if c := e.cur; c != nil {
		s.Playing, s.Paused, s.Name, s.Ending, s.Manual, s.List = true, paused, c.bell.Name, c.ending, c.manual, c.list
		s.From, s.To = c.start.Format("15:04"), c.end.Format("15:04")
		s.Left, s.Total = int(c.end.Sub(t).Seconds()+0.999), int(c.end.Sub(c.start).Seconds())
		if m, ok := e.lib.get(track); ok {
			s.Title, s.Artist = m.Title, m.Artist
		}
	}
	for _, b := range e.cfg.Days[weekday(t)] {
		st := bellTime(t, b.Start)
		en := st.Add(time.Duration(b.Dur) * time.Second)
		if e.cur != nil && !e.cur.manual && e.cur.bell.ID == b.ID && !e.cur.ending {
			en = e.cur.end
		}
		x := bellState{Bell: b, EndT: en.Format("15:04"), State: ""}
		if e.cur != nil && !e.cur.manual && e.cur.bell.ID == b.ID {
			x.State = "now"
		} else if !t.Before(st) {
			x.State = "done"
		}
		s.Bells = append(s.Bells, x)
	}
	if e.cfg.Enabled {
	find:
		for d := 0; d < 120; d++ {
			q := t.AddDate(0, 0, d)
			if e.cfg.offReason(q) != "" {
				continue
			}
			for _, b := range e.cfg.Days[weekday(q)] {
				if bt := bellTime(q, b.Start); bt.After(t) {
					s.Next = &nextBell{b.Name, b.Start, q.Format("2006-01-02"), int(bt.Sub(t).Seconds())}
					break find
				}
			}
		}
	}
	e.lib.mu.Lock()
	s.LibRev, s.Scanning = e.lib.rev, e.lib.busy
	e.lib.mu.Unlock()
	return s
}

func (e *engine) command(do, arg string, val int) string {
	e.mu.Lock()
	defer e.mu.Unlock()
	t := e.now()
	key := t.Format("2006-01-02")
	switch do {
	case "ring":
		e.play(Bell{Name: "Κουδούνι τώρα", Music: "melody:kampanaki", Vol: 85}, t, t.Add(15*time.Second), true, 0.05)
	case "preview":
		dur := 30 * time.Second
		e.play(Bell{Name: "Δοκιμή", Music: arg, Vol: 70}, t, t.Add(dur), true, 0.1)
	case "break":
		if val < 1 || val > 240 {
			return "Η διάρκεια δεν είναι σωστή."
		}
		e.play(Bell{Name: "Έκτακτο διάλειμμα", Music: "season", End: "melody:kampanaki", Vol: 70}, t, t.Add(time.Duration(val)*time.Minute), true, 2)
	case "stop":
		if e.cur != nil {
			e.pl.fadeOut(1)
			e.cur = nil
		}
	case "pause", "resume":
		if e.cur != nil {
			e.pl.setPaused(do == "pause")
		}
	case "skip":
		e.pl.skip()
	case "extend":
		if e.cur == nil || e.cur.ending {
			return "Δεν παίζει κάτι αυτή τη στιγμή."
		}
		if e.cur.fading {
			return "Το διάλειμμα μόλις τελειώνει. Ξεκινήστε έκτακτο διάλειμμα."
		}
		e.cur.end = e.cur.end.Add(time.Duration(val) * time.Minute)
	case "mute":
		if e.cfg.Muted == key {
			e.cfg.Muted = ""
			for _, b := range e.cfg.Days[weekday(t)] { // όσα πέρασαν στη σίγαση δεν χτυπούν καθυστερημένα
				if !bellTime(t, b.Start).After(t) {
					e.fired[key+b.ID+b.Start] = true
				}
			}
		} else {
			e.cfg.Muted = key
			e.pl.fadeOut(1)
			e.cur = nil
		}
	case "rain":
		if e.cfg.Rain == key {
			e.cfg.Rain = ""
		} else {
			e.cfg.Rain = key
		}
	case "vol":
		if val < 0 || val > 100 {
			return "Η ένταση δεν είναι σωστή."
		}
		e.cfg.Vol = val
	case "enable":
		e.cfg.Enabled = val == 1
		if !e.cfg.Enabled {
			e.pl.fadeOut(1)
			e.cur = nil
		}
	default:
		return "Άγνωστη εντολή."
	}
	if e.cur != nil && (do == "vol" || do == "rain") {
		e.pl.setVol(e.volume(e.cur.bell.Vol, t))
	}
	switch do {
	case "vol", "rain", "mute", "enable":
		if err := e.save(); err != nil {
			return "Δεν αποθηκεύτηκε: " + err.Error()
		}
	}
	return ""
}
