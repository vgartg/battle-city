// Package synth renders NES-like sounds: pulse waves, a triangle and noise.
package synth

import (
	"bytes"
	"encoding/binary"
	"math"

	"battlecity/internal/audio/coop"
)

// Rate is the sample rate of everything produced here.
const Rate = 44100

// Wave selects an oscillator.
type Wave int

const (
	Pulse12 Wave = iota // 12.5% duty, thin and nasal
	Pulse25
	Pulse50
	Triangle
	Noise
)

// Tone is one sound with a frequency slide and a linear fade.
type Tone struct {
	Wave     Wave
	From, To float64 // Hz
	Dur      float64 // seconds
	Vol      float64
	Hold     float64 // part of Dur before the fade starts
}

func osc(w Wave, phase float64, lfsr *uint16, stepped bool) float64 {
	p := phase - math.Floor(phase)
	duty := 0.5
	switch w {
	case Pulse12:
		duty = 0.125
	case Pulse25:
		duty = 0.25
	case Triangle:
		// The console has only 16 steps here, which gives the bass its buzz.
		return math.Round((4*math.Abs(p-0.5)-1)*7.5) / 7.5
	case Noise:
		if stepped {
			bit := (*lfsr ^ *lfsr>>1) & 1
			*lfsr = *lfsr>>1 | bit<<14
		}
		if *lfsr&1 == 1 {
			return 1
		}
		return -1
	}
	if p < duty {
		return 1
	}
	return -1
}

// Mix adds a tone to buf starting at a sample offset.
func Mix(buf []float64, at int, t Tone) {
	n := int(t.Dur * Rate)
	lfsr := uint16(0x5A5A)
	phase := 0.0
	coop.Yield()
	for i := 0; i < n && at+i < len(buf); i++ {
		k := float64(i) / float64(n)
		f := t.From + (t.To-t.From)*k
		before := math.Floor(phase)
		phase += f / Rate
		v := t.Vol
		if k > t.Hold {
			v *= 1 - (k-t.Hold)/(1-t.Hold)
		}
		if i < 40 {
			v *= float64(i) / 40 // no click at the start
		}
		buf[at+i] += v * osc(t.Wave, phase, &lfsr, math.Floor(phase) != before)
	}
}

// Seq plays tones one after another.
func Seq(tones ...Tone) []float64 {
	total := 0.0
	for _, t := range tones {
		total += t.Dur
	}
	buf := make([]float64, int(total*Rate)+1)
	at := 0.0
	for _, t := range tones {
		if t.Vol > 0 {
			Mix(buf, int(at*Rate), t)
		}
		at += t.Dur
	}
	return buf
}

// Layer plays several buffers together.
func Layer(bufs ...[]float64) []float64 {
	n := 0
	for _, b := range bufs {
		n = max(n, len(b))
	}
	out := make([]float64, n)
	for _, b := range bufs {
		for i, v := range b {
			out[i] += v
		}
	}
	return out
}

// PCM converts samples to 16-bit stereo, the format the player wants.
func PCM(buf []float64) []byte {
	out := make([]byte, len(buf)*4)
	for i, v := range buf {
		s := uint16(int16(math.Max(-1, math.Min(1, v)) * 32000))
		binary.LittleEndian.PutUint16(out[i*4:], s)
		binary.LittleEndian.PutUint16(out[i*4+2:], s)
	}
	return out
}

// WAV wraps samples into a mono file, halving the rate to keep it small.
func WAV(buf []float64) []byte {
	const rate = Rate / 2
	n := len(buf) / 2
	var b bytes.Buffer
	put := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	b.WriteString("RIFF")
	put(uint32(36 + n*2))
	b.WriteString("WAVEfmt ")
	put(uint32(16))
	put(uint16(1))
	put(uint16(1))
	put(uint32(rate))
	put(uint32(rate * 2))
	put(uint16(2))
	put(uint16(16))
	b.WriteString("data")
	put(uint32(n * 2))
	for i := range n {
		v := (buf[i*2] + buf[i*2+1]) / 2
		put(int16(math.Max(-1, math.Min(1, v)) * 32000))
	}
	return b.Bytes()
}
