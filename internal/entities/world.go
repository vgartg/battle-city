package entities

import (
	"battlecity/internal/engine"
	"battlecity/internal/level"
)

// World is one stage being played.
type World struct {
	Field   *Field
	Players []*Tank
	Bullets []*Bullet
	Tick    int
}

func NewWorld(l *level.Level) *World {
	w := &World{Field: newField(l)}
	p := l.Start[0]
	t := &Tank{X: float64(p[0] * Cell), Y: float64(p[1] * Cell), Speed: 0.75, Shell: 2, Mag: 1, sprite: "p1/yellow"}
	t.px, t.py = t.X, t.Y
	w.Players = append(w.Players, t)
	return w
}

func (w *World) tanks() []*Tank { return w.Players }

var dirButtons = [4]engine.Buttons{engine.BtnUp, engine.BtnRight, engine.BtnDown, engine.BtnLeft}

// Update moves everything by one step.
func (w *World) Update(held [2]engine.Buttons) {
	w.Tick++
	for i, t := range w.Players {
		t.px, t.py = t.X, t.Y
		t.reload = max(0, t.reload-1)
		for d, btn := range dirButtons {
			if held[i].Has(btn) {
				w.face(t, Dir(d))
				w.drive(t, t.Speed)
				break
			}
		}
		if held[i].Has(engine.BtnFire) {
			w.fire(t)
		}
	}
	w.moveBullets()
}

// Draw paints the field with its corner at 0,0.
func (w *World) Draw(c engine.Canvas, blend float64) {
	w.Field.draw(c, w.Tick)
	for _, t := range w.Players {
		t.draw(c, blend)
	}
	for _, b := range w.Bullets {
		b.draw(c, blend)
	}
}
