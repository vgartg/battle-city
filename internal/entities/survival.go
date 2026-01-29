package entities

import "battlecity/internal/level"

// waveBreak is the calm between two waves.
const waveBreak = 180

// NewSurvival starts endless waves on a stage.
func NewSurvival(l *level.Level, crew []*Crew, seed uint64) *World {
	w := NewWorld(l, crew, seed)
	w.nextWave()
	return w
}

// nextWave calls a bigger and better army.
func (w *World) nextWave() {
	w.Wave++
	w.Queue = w.Queue[:0]
	n := w.Wave
	for range min(6+2*n, 40) {
		// The better a tank, the later it shows up and the more often it comes.
		weights := [Boss]int{Basic: max(1, 10-n), Fast: 2 + n/2, Power: max(0, n-1), Armor: max(0, n-2)}
		sum := 0
		for _, v := range weights {
			sum += v
		}
		k, pick := Basic, w.rng.IntN(sum)
		for pick >= weights[k] {
			pick -= weights[k]
			k++
		}
		w.Queue = append(w.Queue, k)
	}
	if n%5 == 0 {
		w.Queue = append(w.Queue, Boss)
	}
	w.sent = 0
	w.pause = max(50, 180-8*n)
	w.wait = waveBreak
	if n > 1 {
		// Time to patch the wall. The steel one falls apart by itself.
		if w.shovel == 0 {
			w.fence(level.Brick)
		}
		w.drop()
	}
}

// Calm reports that a new wave is about to come.
func (w *World) Calm() bool { return w.Wave > 0 && w.sent == 0 }
