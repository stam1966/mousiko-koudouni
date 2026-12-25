package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode/utf16"
	"unicode/utf8"
)

type Track struct {
	Path   string  `json:"path"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Secs   float64 `json:"secs"`
	Gain   float64 `json:"gain"`
	Err    string  `json:"err,omitempty"`
	Size   int64   `json:"size"`
	Mod    int64   `json:"mod"`
	Done   bool    `json:"done"`
	sk     string
}

var melodies = []Track{
	{Path: "melody:kampanaki", Title: "Καμπανάκι", Secs: 10},
	{Path: "melody:ding_dong", Title: "Μεγάλο ρολόι", Secs: 18},
	{Path: "melody:odi", Title: "Ωδή στη χαρά", Artist: "Μπετόβεν", Secs: 89},
	{Path: "melody:anoixi", Title: "Άνοιξη", Artist: "Βιβάλντι", Secs: 45},
	{Path: "melody:proino", Title: "Πρωινό", Artist: "Γκριγκ", Secs: 59},
	{Path: "melody:nyxterini", Title: "Μικρή νυχτερινή μουσική", Artist: "Μότσαρτ", Secs: 45},
	{Path: "melody:menoueto", Title: "Μενουέτο", Artist: "Πέτσολντ", Secs: 46},
	{Path: "melody:cancan", Title: "Καν καν", Artist: "Όφενμπαχ", Secs: 40},
	{Path: "melody:eliza", Title: "Για την Ελίζα", Artist: "Μπετόβεν", Secs: 20},
	{Path: "melody:feggaraki", Title: "Φεγγαράκι μου λαμπρό", Artist: "Παραδοσιακό", Secs: 76},
	{Path: "melody:iakovos", Title: "Αδελφέ Ιάκωβε", Artist: "Παραδοσιακό", Secs: 49},
	{Path: "melody:jingle", Title: "Τρίγωνα κάλαντα", Artist: "Πίερποντ", Secs: 62},
	{Path: "melody:agia_nyxta", Title: "Άγια νύχτα", Artist: "Γκρούμπερ", Secs: 84},
	{Path: "melody:elato", Title: "Ω έλατο", Artist: "Παραδοσιακό", Secs: 41},
}

type library struct {
	mu     sync.Mutex
	dir    string
	cache  string
	tracks map[string]*Track
	busy   bool
	again  bool
	rev    int64
}

func newLibrary(dir, cache string) *library {
	l := &library{dir: dir, cache: cache, tracks: map[string]*Track{}}
	if b, err := os.ReadFile(cache); err == nil {
		var a []*Track
		if json.Unmarshal(b, &a) == nil {
			for _, t := range a {
				if t != nil {
					t.sk = skeleton(t.Title + " " + t.Artist + " " + t.Path)
					l.tracks[t.Path] = t
				}
			}
		}
	}
	return l
}

func (l *library) scan() {
	l.mu.Lock()
	if l.busy {
		l.again = true
		l.mu.Unlock()
		return
	}
	l.busy = true
	l.mu.Unlock()
	for {
		l.scanOnce()
		l.mu.Lock()
		if !l.again {
			l.busy = false
			l.rev++
			l.mu.Unlock()
			return
		}
		l.again = false
		l.mu.Unlock()
	}
}

func (l *library) scanOnce() {
	seen := map[string]bool{}
	var todo []string
	filepath.WalkDir(l.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !supported(p) || strings.HasSuffix(p, ".part") {
			return nil
		}
		rel, err := filepath.Rel(l.dir, p)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		seen[rel] = true
		l.mu.Lock()
		t := l.tracks[rel]
		if t == nil || t.Size != fi.Size() || t.Mod != fi.ModTime().Unix() {
			title, artist := readTags(p)
			if title == "" {
				title = strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
			}
			t = &Track{Path: rel, Title: title, Artist: artist, Gain: 0.6, Size: fi.Size(), Mod: fi.ModTime().Unix()}
			t.sk = skeleton(title + " " + artist + " " + rel)
			l.tracks[rel] = t
			l.rev++
		}
		if !t.Done {
			todo = append(todo, rel)
		}
		l.mu.Unlock()
		return nil
	})
	l.mu.Lock()
	for k := range l.tracks {
		if !seen[k] {
			delete(l.tracks, k)
			l.rev++
		}
	}
	l.mu.Unlock()
	for _, r := range todo {
		secs, gain, err := analyse(r, l.dir)
		l.mu.Lock()
		if t := l.tracks[r]; t != nil {
			t.Secs, t.Gain, t.Done = secs, gain, true
			if err != nil {
				t.Err = "Δεν διαβάζεται"
			}
			l.rev++
		}
		l.mu.Unlock()
	}
	saveJSON(l.cache, l.all())
}

func (l *library) all() []Track {
	l.mu.Lock()
	defer l.mu.Unlock()
	a := make([]Track, 0, len(l.tracks))
	for _, t := range l.tracks {
		a = append(a, *t)
	}
	sort.Slice(a, func(i, j int) bool { return strings.ToLower(a[i].Title) < strings.ToLower(a[j].Title) })
	return a
}

func (l *library) get(p string) (Track, bool) {
	if strings.HasPrefix(p, "melody:") {
		for _, m := range melodies {
			if m.Path == p {
				m.Gain, m.Done = 0.8, true
				return m, true
			}
		}
		return Track{}, false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if t := l.tracks[p]; t != nil && t.Err == "" {
		return *t, true
	}
	return Track{}, false
}

// resolve: όσα κομμάτια της λίστας υπάρχουν πραγματικά (δικά μας + έτοιμοι τίτλοι που βρέθηκαν).
func (l *library) resolve(li *List) []string {
	var out []string
	have := map[string]bool{}
	add := func(p string) {
		if _, ok := l.get(p); ok && !have[p] {
			have[p] = true
			out = append(out, p)
		}
	}
	for _, p := range li.Tracks {
		add(p)
	}
	for _, p := range l.wishHits(li) {
		if p != "" {
			add(p)
		}
	}
	return out
}

func (l *library) wishHits(li *List) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	keys := make([]string, 0, len(l.tracks))
	for k := range l.tracks {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, len(li.Wishes))
	for i, w := range li.Wishes {
		for _, k := range keys {
			if l.tracks[k].Err == "" && w.matches(l.tracks[k].sk) {
				out[i] = k
				break
			}
		}
	}
	return out
}

// ---- ετικέτες MP3 (ID3v2) ----

func readTags(p string) (title, artist string) {
	f, err := os.Open(p)
	if err != nil {
		return
	}
	defer f.Close()
	h := make([]byte, 10)
	if n, _ := f.Read(h); n < 10 || string(h[:3]) != "ID3" || h[3] < 3 || h[3] > 4 {
		return
	}
	syn := func(b []byte) int { return int(b[0]&127)<<21 | int(b[1]&127)<<14 | int(b[2]&127)<<7 | int(b[3]&127) }
	size := syn(h[6:])
	if size > 1<<20 {
		size = 1 << 20
	}
	b := make([]byte, size)
	n, _ := f.Read(b)
	b = b[:n]
	for len(b) > 10 && b[0] != 0 {
		id := string(b[:4])
		s := int(b[4])<<24 | int(b[5])<<16 | int(b[6])<<8 | int(b[7])
		if h[3] == 4 {
			s = syn(b[4:])
		}
		if s <= 0 || s > len(b)-10 {
			return
		}
		if id == "TIT2" {
			title = decodeText(b[10 : 10+s])
		} else if id == "TPE1" {
			artist = decodeText(b[10 : 10+s])
		}
		b = b[10+s:]
	}
	return
}

func decodeText(b []byte) string {
	if len(b) < 2 {
		return ""
	}
	enc, b := b[0], b[1:]
	var s string
	switch enc {
	case 1, 2:
		be := enc == 2
		if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
			b = b[2:]
		} else if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
			b, be = b[2:], true
		}
		u := make([]uint16, len(b)/2)
		for i := range u {
			if be {
				u[i] = uint16(b[i*2])<<8 | uint16(b[i*2+1])
			} else {
				u[i] = uint16(b[i*2+1])<<8 | uint16(b[i*2])
			}
		}
		s = string(utf16.Decode(u))
	case 3:
		s = string(b)
	default:
		if utf8.Valid(b) {
			s = string(b)
		} else { // παλιές ελληνικές ετικέτες: Windows-1253
			r := make([]rune, 0, len(b))
			for _, c := range b {
				switch {
				case c < 0x80 || c == 0xA0 || c == 0xB7 || c == 0xBB || c == 0xBD:
					r = append(r, rune(c))
				case c == 0xA2:
					r = append(r, 'Ά')
				case c >= 0xB8:
					r = append(r, rune(c)-0xB8+0x388)
				default:
					r = append(r, ' ')
				}
			}
			s = string(r)
		}
	}
	if i := strings.IndexByte(s, 0); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}
