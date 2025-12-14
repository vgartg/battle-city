package synth

import (
	"math"
	"testing"
)

func TestSongsFitTheirBars(t *testing.T) {
	for name, s := range Songs {
		if err := s.Check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestNotes(t *testing.T) {
	for note, want := range map[string]float64{"a4": 440, "c4": 261.63, "f#5": 739.99, "bb3": 233.08, "g#4": 415.30} {
		if got := Hz(note); math.Abs(got-want) > 0.01 {
			t.Errorf("%s = %.2f, want %.2f", note, got, want)
		}
	}
}

func TestNothingClips(t *testing.T) {
	check := func(name string, buf []float64) {
		peak := 0.0
		for _, v := range buf {
			peak = math.Max(peak, math.Abs(v))
		}
		if peak == 0 || peak > 1 {
			t.Errorf("%s: peak %.2f", name, peak)
		}
	}
	for n, b := range SFX() {
		check(n, b)
	}
	for n, s := range Songs {
		check(n, s.Render())
	}
}
