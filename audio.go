package main

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"bytes"

	mp3 "github.com/hajimehoshi/go-mp3"
	"github.com/jfreymuth/oggvorbis"
)

const outRate = 44100

// source δίνει στερεοφωνικά δείγματα (L,R,L,R…) στα 44100 Hz.
type source interface {
	Read(p []float32) (int, error)
	Close()
}

type rawDecoder interface {
	// readFrames γεμίζει το p με δείγματα του αρχείου (ch κανάλια)
	readFrames(p []float32) (int, error)
}

type fileSource struct {
	dec      rawDecoder
	ch       int
	step     float64
	pos      float64
	buf      []float32 // στερεοφωνικά πλαίσια από το αρχείο
	tmp      []float32
	eof      bool
	closer   io.Closer
	needRate bool
}

type mp3Dec struct {
	d *mp3.Decoder
	b []byte
}

func (m *mp3Dec) readFrames(p []float32) (int, error) {
	if len(m.b) < len(p)*2 {
		m.b = make([]byte, len(p)*2)
	}
	n, err := io.ReadFull(m.d, m.b[:len(p)*2])
	n = n / 2
	for i := 0; i < n; i++ {
		p[i] = float32(int16(binary.LittleEndian.Uint16(m.b[i*2:]))) / 32768
	}
	if n > 0 {
		return n, nil
	}
	if err == nil || err == io.ErrUnexpectedEOF {
		err = io.EOF
	}
	return 0, err
}

type oggDec struct{ d *oggvorbis.Reader }

func (o *oggDec) readFrames(p []float32) (int, error) { return o.d.Read(p) }

type wavDec struct {
	r    io.Reader
	bits int
	fl   bool
	b    []byte
}

func (w *wavDec) readFrames(p []float32) (int, error) {
	bs := w.bits / 8
	if len(w.b) < len(p)*bs {
		w.b = make([]byte, len(p)*bs)
	}
	n, err := io.ReadFull(w.r, w.b[:len(p)*bs])
	n = n / bs
	for i := 0; i < n; i++ {
		q := w.b[i*bs:]
		switch {
		case w.fl:
			p[i] = math.Float32frombits(binary.LittleEndian.Uint32(q))
		case w.bits == 8:
			p[i] = (float32(q[0]) - 128) / 128
		case w.bits == 16:
			p[i] = float32(int16(binary.LittleEndian.Uint16(q))) / 32768
		case w.bits == 24:
			p[i] = float32(int32(uint32(q[0])<<8|uint32(q[1])<<16|uint32(q[2])<<24)>>8) / 8388608
		default:
			p[i] = float32(int32(binary.LittleEndian.Uint32(q))) / 2147483648
		}
	}
	if n > 0 {
		return n, nil
	}
	if err == nil || err == io.ErrUnexpectedEOF {
		err = io.EOF
	}
	return 0, err
}

func openWav(r io.ReadSeeker) (*wavDec, int, int, error) {
	var h [12]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return nil, 0, 0, err
	}
	if string(h[:4]) != "RIFF" || string(h[8:]) != "WAVE" {
		return nil, 0, 0, errors.New("δεν είναι αρχείο WAV")
	}
	var ch, rate, bits, format int
	for {
		var c [8]byte
		if _, err := io.ReadFull(r, c[:]); err != nil {
			return nil, 0, 0, err
		}
		size := int64(binary.LittleEndian.Uint32(c[4:]))
		switch string(c[:4]) {
		case "fmt ":
			if size < 16 || size > 4096 {
				return nil, 0, 0, errors.New("μη έγκυρο WAV")
			}
			b := make([]byte, size)
			if _, err := io.ReadFull(r, b); err != nil {
				return nil, 0, 0, err
			}
			format = int(binary.LittleEndian.Uint16(b))
			ch = int(binary.LittleEndian.Uint16(b[2:]))
			rate = int(binary.LittleEndian.Uint32(b[4:]))
			bits = int(binary.LittleEndian.Uint16(b[14:]))
			if format == 0xFFFE && size >= 26 {
				format = int(binary.LittleEndian.Uint16(b[24:]))
			}
			if size%2 == 1 {
				r.Seek(1, io.SeekCurrent)
			}
		case "data":
			ok := (format == 1 && (bits == 8 || bits == 16 || bits == 24 || bits == 32)) || (format == 3 && bits == 32)
			if !ok || ch == 0 || rate == 0 {
				return nil, 0, 0, errors.New("αυτή η μορφή WAV δεν υποστηρίζεται")
			}
			return &wavDec{r: io.LimitReader(r, size), bits: bits, fl: format == 3}, ch, rate, nil
		default:
			if _, err := r.Seek(size+size%2, io.SeekCurrent); err != nil {
				return nil, 0, 0, err
			}
		}
	}
}

type nopSeekCloser struct{ *bytes.Reader }

func (nopSeekCloser) Close() error { return nil }

func supported(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp3", ".wav", ".ogg":
		return true
	}
	return false
}

func openSource(track string, dir string) (src source, err error) {
	defer func() {
		if r := recover(); r != nil { // κατεστραμμένο αρχείο
			src, err = nil, errors.New("το αρχείο δεν διαβάζεται")
		}
	}()
	var f interface {
		io.ReadSeeker
		io.Closer
	}
	if strings.HasPrefix(track, "melody:") {
		b, e := melodyFS.ReadFile("melodies/" + strings.TrimPrefix(track, "melody:") + ".mp3")
		if e != nil {
			return nil, e
		}
		f = nopSeekCloser{bytes.NewReader(b)}
		track = "x.mp3"
	} else {
		p, e := safeJoin(dir, track)
		if e != nil {
			return nil, e
		}
		of, e := os.Open(p)
		if e != nil {
			return nil, e
		}
		f = of
	}
	s := &fileSource{closer: f}
	rate := 0
	switch strings.ToLower(filepath.Ext(track)) {
	case ".mp3":
		d, e := mp3.NewDecoder(struct{ io.Reader }{f}) // χωρίς Seek: ανοίγει αμέσως
		if e != nil {
			f.Close()
			return nil, e
		}
		s.dec, s.ch, rate = &mp3Dec{d: d}, 2, d.SampleRate()
	case ".ogg":
		d, e := oggvorbis.NewReader(f)
		if e != nil {
			f.Close()
			return nil, e
		}
		s.dec, s.ch, rate = &oggDec{d}, d.Channels(), d.SampleRate()
	case ".wav":
		d, c, r, e := openWav(f)
		if e != nil {
			f.Close()
			return nil, e
		}
		s.dec, s.ch, rate = d, c, r
	default:
		f.Close()
		return nil, errors.New("μη υποστηριζόμενη μορφή")
	}
	if rate <= 0 || s.ch <= 0 {
		f.Close()
		return nil, errors.New("το αρχείο δεν διαβάζεται")
	}
	s.step = float64(rate) / outRate
	s.tmp = make([]float32, 4096*s.ch)
	return s, nil
}

func (s *fileSource) fill() {
	n, err := s.dec.readFrames(s.tmp)
	n -= n % s.ch
	for i := 0; i < n; i += s.ch {
		l := s.tmp[i]
		r := l
		if s.ch > 1 {
			r = s.tmp[i+1]
		}
		s.buf = append(s.buf, l, r)
	}
	if n == 0 || err != nil {
		s.eof = true
	}
}

func (s *fileSource) Read(p []float32) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			n, err = 0, io.EOF
		}
	}()
	for n+1 < len(p) {
		i := int(s.pos)
		for (i+1)*2+1 >= len(s.buf) && !s.eof {
			s.fill()
		}
		if (i+1)*2+1 >= len(s.buf) {
			break
		}
		f := float32(s.pos - float64(i))
		p[n] = s.buf[i*2]*(1-f) + s.buf[i*2+2]*f
		p[n+1] = s.buf[i*2+1]*(1-f) + s.buf[i*2+3]*f
		n += 2
		s.pos += s.step
		if s.pos > 8192 {
			k := int(s.pos)
			if k*2 > len(s.buf) {
				k = len(s.buf) / 2
			}
			s.buf = append(s.buf[:0], s.buf[k*2:]...)
			s.pos -= float64(k)
		}
	}
	if n == 0 {
		return 0, io.EOF
	}
	return n, nil
}

func (s *fileSource) Close() { s.closer.Close() }

// analyse μετρά διάρκεια και ένταση, ώστε όλα τα κομμάτια να ακούγονται το ίδιο δυνατά.
func analyse(track, dir string) (secs float64, gain float64, err error) {
	s, err := openSource(track, dir)
	if err != nil {
		return 0, 1, err
	}
	defer s.Close()
	buf := make([]float32, outRate*2/2) // μισό δευτερόλεπτο
	var blocks []float64
	peak := 0.0
	total := 0
	for {
		n, e := s.Read(buf)
		if e != nil {
			break
		}
		sum := 0.0
		for _, v := range buf[:n] {
			x := float64(v)
			sum += x * x
			if a := math.Abs(x); a > peak {
				peak = a
			}
		}
		total += n / 2
		if r := math.Sqrt(sum / float64(n)); r > 0.01 { // αγνόησε τις παύσεις
			blocks = append(blocks, r*r)
		}
	}
	secs = float64(total) / outRate
	if secs < 0.3 {
		return secs, 1, errors.New("το αρχείο δεν έχει ήχο ή δεν διαβάζεται")
	}
	gain = 1
	if len(blocks) > 0 {
		m := 0.0
		for _, b := range blocks {
			m += b
		}
		rms := math.Sqrt(m / float64(len(blocks)))
		gain = 0.13 / rms
		if gain > 3 {
			gain = 3
		}
		if gain < 0.2 {
			gain = 0.2
		}
		if peak*gain > 0.98 {
			gain = 0.98 / peak
		}
	}
	return secs, gain, nil
}

// player: ένα κομμάτι τη φορά, με απαλό σβήσιμο και παύση.
type player struct {
	mu       sync.Mutex
	src      source
	track    string
	next     func() (source, string, float64)
	gain     float64 // εξίσωση κομματιού
	vol      float64 // ένταση κουδουνιού x γενική
	cur      float64 // τρέχουσα τιμή (0..1) για το σβήσιμο
	target   float64
	step     float64
	stopping bool
	paused   bool
	frames   int64
	gen      int64
	pull     int64 // πόσα δείγματα ζήτησε η κάρτα ήχου
	fb       []float32
}

func (p *player) start(next func() (source, string, float64), vol float64, fadeIn float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.src != nil {
		p.src.Close()
	}
	p.gen++
	p.next, p.vol, p.stopping, p.paused = next, vol, false, false
	p.cur, p.target = 0, 1
	if fadeIn <= 0 {
		fadeIn = 0.02
	}
	p.step = 1 / (fadeIn * outRate)
	p.advance()
}

func (p *player) advance() {
	p.src, p.track, p.frames = nil, "", 0
	if p.next == nil {
		return
	}
	p.src, p.track, p.gain = p.next()
	if p.src == nil {
		p.next = nil
	}
}

func (p *player) fadeOut(sec float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.src == nil {
		return
	}
	if p.paused || sec <= 0 {
		p.clear()
		return
	}
	if p.stopping {
		return
	}
	p.stopping, p.target = true, 0
	p.step = 1 / (sec * outRate)
}

func (p *player) clear() {
	if p.src != nil {
		p.src.Close()
	}
	p.src, p.next, p.track, p.stopping, p.paused = nil, nil, "", false, false
}

func (p *player) skip() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.src != nil {
		p.src.Close()
		p.advance()
	}
}

func (p *player) setPaused(v bool) {
	p.mu.Lock()
	p.paused = v
	p.mu.Unlock()
}

func (p *player) setVol(v float64) {
	p.mu.Lock()
	p.vol = v
	p.mu.Unlock()
}

func (p *player) status() (track string, pos float64, paused, stopping bool, pull int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.track, float64(p.frames) / outRate, p.paused, p.stopping, p.pull
}

// Read δίνει float32 LE στερεοφωνικά στην κάρτα ήχου.
func (p *player) Read(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := len(b) / 8 * 2
	p.pull += int64(n / 2)
	if cap(p.fb) < n {
		p.fb = make([]float32, n)
	}
	f := p.fb[:n]
	i, empty := 0, 0
	for i < n && p.src != nil && !p.paused {
		k, err := p.src.Read(f[i:])
		if err != nil {
			if empty++; empty > 20 { // μόνο χαλασμένα αρχεία: σταμάτα, μην κολλήσεις
				p.clear()
				break
			}
			p.src.Close()
			p.advance()
			continue
		}
		for j := i; j < i+k; j += 2 {
			if p.cur < p.target {
				p.cur = math.Min(p.target, p.cur+p.step)
			} else if p.cur > p.target {
				p.cur = math.Max(p.target, p.cur-p.step)
			}
			g := float32(p.cur * p.cur * p.gain * p.vol)
			f[j] *= g
			f[j+1] *= g
		}
		p.frames += int64(k / 2)
		i += k
		if p.stopping && p.cur <= 0 {
			p.clear()
		}
	}
	for ; i < n; i++ {
		f[i] = 0
	}
	for j, v := range f {
		if v > 1 {
			v = 1
		} else if v < -1 {
			v = -1
		}
		binary.LittleEndian.PutUint32(b[j*4:], math.Float32bits(v))
	}
	return n * 4, nil
}
