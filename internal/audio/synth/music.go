package synth

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Song is a loop described compactly: a melody, one chord per bar and a drum
// pattern. Bass and accompaniment are worked out from the chords.
type Song struct {
	BPM    float64
	Bar    int    // sixteenths in a bar
	Lead   string // notes as "name/length", length in sixteenths
	Wave   Wave
	Chords string // chord names, "Am" or "C", one per bar
	Bass   string // one character per sixteenth: r root, f fifth, o octave, . rest
	Comp   string // 1 3 5 pick a chord tone, . rest
	Drums  string // k kick, s snare, h hat, . rest
	Low    bool   // accompaniment an octave lower
}

// Songs are the background tracks by name.
var Songs = map[string]Song{
	"title": {
		BPM: 112, Bar: 16, Wave: Pulse25,
		Lead: `e4/3 e4/1 e4/2 g4/2 b4/4 a4/2 g4/2   f#4/3 g4/1 a4/2 f#4/2 e4/8
		       e4/3 e4/1 e4/2 g4/2 b4/4 d5/2 c5/2   b4/3 a4/1 g4/2 a4/2 b4/8
		       c5/3 c5/1 c5/2 b4/2 a4/4 a4/2 b4/2   g4/3 g4/1 g4/2 f#4/2 e4/4 g4/4
		       f#4/3 g4/1 a4/2 b4/2 c5/4 b4/2 a4/2   b4/6 d#5/2 e5/4 r/4`,
		Chords: "Em D Em G Am Em D B",
		Bass:   "r..rr.f.r..rr.o.", Comp: "..3...5...3.5.3.", Drums: "k..ks.ssk..ks.s.",
	},
	"battle": {
		BPM: 132, Bar: 16, Wave: Pulse12,
		Lead: `a4/2 r/2 a4/1 b4/1 c5/2 b4/2 a4/2 e4/4   a4/2 r/2 a4/1 b4/1 c5/2 d5/2 c5/2 b4/4
		       f4/2 r/2 f4/1 g4/1 a4/2 g4/2 f4/2 c5/4   e4/2 g#4/2 b4/2 d5/2 c5/2 b4/2 g#4/4
		       a4/2 r/2 a4/1 b4/1 c5/2 e5/2 d5/2 c5/4   d5/2 r/2 d5/1 c5/1 a4/2 f4/2 a4/2 d5/4
		       e5/2 d5/1 c5/1 b4/2 a4/2 g#4/2 b4/2 e4/4   a4/4 e4/2 e4/2 a4/4 r/4
		       r/8 e4/2 g4/2 a4/4   r/8 g4/2 a4/2 b4/4   r/8 a4/2 b4/2 c5/4   b4/2 a4/2 g#4/2 f4/2 e4/4 r/4`,
		Chords: "Am Am F E Am Dm E Am Am G F E",
		Bass:   "r.rro.r.r.rro.f.", Comp: "....3.......5...", Drums: "k.hhs.h.k.khs.hh", Low: true,
	},
	"victory": {
		BPM: 126, Bar: 16, Wave: Pulse50,
		Lead: `c5/2 c5/1 c5/1 c5/2 e5/2 g5/4 e5/4   f5/2 f5/1 f5/1 a5/2 g5/2 f5/4 d5/4
		       g5/2 g5/1 g5/1 e5/2 g5/2 c6/4 b5/2 a5/2   g5/2 f5/2 e5/2 d5/2 c5/4 g4/4
		       a5/3 a5/1 g5/2 f5/2 a5/4 c6/4   g5/3 g5/1 e5/2 c5/2 g5/8
		       f5/2 e5/2 d5/2 e5/2 f5/2 a5/2 g5/2 b4/2   c5/4 g5/2 g5/2 c6/4 r/4`,
		Chords: "C F C G F C G C",
		Bass:   "r.r.f.r.r.r.o.f.", Comp: "..3.5.3...3.5.3.", Drums: "k.hks.hhk.hks.ss",
	},
}

func chord(name string) (root string, tones [3]float64) {
	minor := strings.HasSuffix(name, "m")
	root = strings.ToLower(strings.TrimSuffix(name, "m"))
	third := 4.0
	if minor {
		third = 3
	}
	base := Hz(root + "4")
	for i, semis := range []float64{0, third, 7} {
		tones[i] = base * math.Pow(2, semis/12)
	}
	return root, tones
}

// Check reports a melody that does not fit its chords.
func (s Song) Check() error {
	total := 0
	for _, n := range strings.Fields(s.Lead) {
		_, l, ok := strings.Cut(n, "/")
		v, err := strconv.Atoi(l)
		if !ok || err != nil {
			return fmt.Errorf("bad note %q", n)
		}
		total += v
	}
	if want := len(strings.Fields(s.Chords)) * s.Bar; total != want {
		return fmt.Errorf("melody lasts %d sixteenths, chords %d", total, want)
	}
	for _, p := range []string{s.Bass, s.Comp, s.Drums} {
		if len(p) != s.Bar {
			return fmt.Errorf("pattern %q is not one bar long", p)
		}
	}
	return nil
}

// Render plays the song once.
func (s Song) Render() []float64 {
	step := 60 / s.BPM / 4
	chords := strings.Fields(s.Chords)
	buf := make([]float64, int(float64(len(chords)*s.Bar)*step*Rate))
	at := func(i int) int { return int(float64(i) * step * Rate) }
	pos := 0
	for _, n := range strings.Fields(s.Lead) {
		name, l, _ := strings.Cut(n, "/")
		length, _ := strconv.Atoi(l)
		if f := Hz(name); f > 0 {
			Mix(buf, at(pos), Tone{s.Wave, f, f, float64(length) * step * 0.92, 0.16, 0.35})
		}
		pos += length
	}
	for bar, name := range chords {
		root, tones := chord(name)
		for i := range s.Bar {
			p := bar*s.Bar + i
			low := Hz(root + "2")
			switch s.Bass[i] {
			case 'r':
				Mix(buf, at(p), Tone{Triangle, low, low, step * 1.8, 0.34, 0.6})
			case 'f':
				Mix(buf, at(p), Tone{Triangle, low * 1.4983, low * 1.4983, step * 1.8, 0.34, 0.6})
			case 'o':
				Mix(buf, at(p), Tone{Triangle, low * 2, low * 2, step * 1.8, 0.34, 0.6})
			}
			if t := strings.IndexByte("135", s.Comp[i]); t >= 0 {
				f := tones[t]
				if s.Low {
					f /= 2
				}
				Mix(buf, at(p), Tone{Pulse25, f, f, step * 1.3, 0.07, 0.2})
			}
			switch s.Drums[i] {
			case 'k':
				Mix(buf, at(p), Tone{Triangle, 160, 45, 0.09, 0.45, 0.2})
			case 's':
				Mix(buf, at(p), Tone{Noise, 7000, 3000, 0.09, 0.13, 0.1})
			case 'h':
				Mix(buf, at(p), Tone{Noise, 16000, 14000, 0.03, 0.07, 0.1})
			}
		}
	}
	for i := range buf {
		buf[i] *= 0.8 // headroom for effects on top
	}
	return buf
}
