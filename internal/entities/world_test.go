package entities

import (
	"testing"

	"battlecity/internal/engine"
	"battlecity/internal/level"
)

func empty() *level.Level {
	l := level.New()
	for _, p := range level.Fence {
		l.Set(p[0], p[1], level.Empty)
	}
	return l
}

func run(w *World, n int, b engine.Buttons) {
	for range n {
		w.Update([2]engine.Buttons{b})
	}
}

func TestTankStopsAtWalls(t *testing.T) {
	l := empty()
	l.Set(8, 20, level.Steel)
	w := NewWorld(l)
	run(w, 200, engine.BtnUp)
	if p := w.Players[0]; p.Y != 21*Cell {
		t.Errorf("stopped at %v, the wall ends at %v", p.Y, 21*Cell)
	}
	run(w, 400, engine.BtnLeft)
	if p := w.Players[0]; p.X != 0 {
		t.Errorf("edge of the field: x = %v", p.X)
	}
}

func TestTurnLinesUp(t *testing.T) {
	w := NewWorld(empty())
	run(w, 6, engine.BtnRight) // 4.5 pixels
	run(w, 1, engine.BtnUp)
	if p := w.Players[0]; p.X != 9*Cell {
		t.Errorf("x = %v, want %v", p.X, 9*Cell)
	}
}

func TestBrickFallsApart(t *testing.T) {
	l := empty()
	for x := 8; x < 10; x++ {
		l.Set(x, 10, level.Brick)
	}
	w := NewWorld(l)
	run(w, 1, engine.BtnUp|engine.BtnFire)
	run(w, 120, 0)
	if got := w.Field.bricks[10][8]; got != 0b0011 {
		t.Errorf("pieces left after one shot: %04b", got)
	}
	run(w, 1, engine.BtnFire)
	run(w, 120, 0)
	if w.Field.At(8, 10) != level.Empty || w.Field.At(9, 10) != level.Empty {
		t.Error("two shots should clear the wall")
	}
}

func TestOneBulletAtATime(t *testing.T) {
	w := NewWorld(empty())
	run(w, 30, engine.BtnFire)
	if len(w.Bullets) != 1 {
		t.Errorf("%d bullets in the air", len(w.Bullets))
	}
}
