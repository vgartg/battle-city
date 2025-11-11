package synth

import (
	"math"
	"strings"
)

// Hz returns the frequency of a note such as "c4", "f#5" or "bb3".
func Hz(note string) float64 {
	if note == "" || note[0] == 'r' {
		return 0
	}
	n := strings.IndexByte("c d ef g a b", note[0])
	i := 1
	switch note[i] {
	case '#':
		n, i = n+1, i+1
	case 'b':
		n, i = n-1, i+1
	}
	octave := int(note[i] - '0')
	return 440 * math.Pow(2, float64(n-9+12*(octave-4))/12)
}

// run turns note names into equally long tones.
func run(w Wave, dur, vol float64, notes string) []float64 {
	var ts []Tone
	for _, n := range strings.Fields(notes) {
		f := Hz(n)
		t := Tone{Wave: w, From: f, To: f, Dur: dur, Vol: vol, Hold: 0.5}
		if f == 0 {
			t.Vol = 0
		}
		ts = append(ts, t)
	}
	return Seq(ts...)
}

func slide(w Wave, from, to, dur, vol float64) Tone {
	return Tone{Wave: w, From: from, To: to, Dur: dur, Vol: vol, Hold: 0.3}
}

// SFX renders every sound effect by name.
func SFX() map[string][]float64 {
	hiss := func(from, to, dur, vol float64) []float64 {
		return Seq(slide(Noise, from, to, dur, vol))
	}
	return map[string][]float64{
		// The engine loops, so both parts end where they start.
		"idle":    Seq(Tone{Triangle, 55, 55, 0.12, 0.3, 1}, Tone{Triangle, 49, 49, 0.12, 0.3, 1}),
		"drive":   Layer(Seq(Tone{Pulse25, 65, 65, 0.06, 0.12, 1}, Tone{Pulse25, 78, 78, 0.06, 0.12, 1}), hiss(900, 900, 0.12, 0.03)),
		"shot":    Layer(Seq(slide(Pulse50, 900, 180, 0.12, 0.2)), hiss(5000, 1200, 0.08, 0.12)),
		"brick":   hiss(4200, 900, 0.09, 0.22),
		"steel":   Seq(slide(Pulse12, 1900, 1500, 0.05, 0.22)),
		"hit":     Seq(slide(Pulse25, 520, 900, 0.05, 0.22), slide(Pulse25, 900, 420, 0.06, 0.22)),
		"boom":    Layer(hiss(3200, 250, 0.4, 0.34), Seq(slide(Triangle, 180, 40, 0.25, 0.5))),
		"bigboom": Layer(hiss(2200, 120, 0.95, 0.4), Seq(slide(Triangle, 130, 25, 0.8, 0.55))),
		"base":    Layer(hiss(1500, 90, 1.3, 0.4), Seq(slide(Pulse50, 400, 60, 0.5, 0.2), slide(Pulse50, 240, 40, 0.7, 0.2))),
		"item":    run(Pulse50, 0.05, 0.18, "c5 e5 g5 c6 g5 c6 e6 g6"),
		"pickup":  run(Pulse50, 0.045, 0.2, "g5 c6 e6 g6 e6 g6 c7"),
		"1up":     run(Pulse50, 0.09, 0.2, "e5 g5 e6 c6 d6 g6 r g6"),
		"slide":   hiss(9000, 12000, 0.16, 0.07),
		"pause":   run(Pulse50, 0.06, 0.2, "e6 c6 e6 c6"),
		"tick":    Seq(slide(Pulse50, 1500, 1500, 0.03, 0.15)),
		"select":  Seq(slide(Pulse50, 660, 880, 0.05, 0.15)),
		"start": Layer(run(Pulse50, 0.105, 0.17, "c4 e4 g4 c5 r c5 bb3 d4 f4 bb4 r bb4 ab3 c4 eb4 ab4 r ab4 g4 b4 d5 g5 r g4 g5 r g5 g5 g5 r"),
			run(Pulse25, 0.105, 0.1, "e4 g4 c5 e5 r e5 d4 f4 bb4 d5 r d5 c4 eb4 ab4 c5 r c5 b4 d5 g5 b5 r b4 b5 r b5 b5 b5 r"),
			run(Triangle, 0.21, 0.4, "c3 g3 c3 bb2 f3 bb2 ab2 eb3 ab2 g2 d3 g2 g2 g2 g2")),
		"gameover": Layer(run(Pulse50, 0.17, 0.18, "g4 r g4 f4 eb4 r eb4 d4 c4 r b3 r c4 c4"), run(Triangle, 0.34, 0.4, "c3 g2 ab2 f2 g2 g2 c2")),
	}
}
