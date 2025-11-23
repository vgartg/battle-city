package entities

import (
	"math/rand/v2"

	"battlecity/internal/engine"
	"battlecity/internal/level"
)

const (
	baseX = 12 * Cell
	baseY = 24 * Cell
)

// World is one stage being played.
type World struct {
	Field    *Field
	Players  []*Tank
	Enemies  []*Tank
	Queue    []Kind // enemies that have not come yet
	Bullets  []*Bullet
	Tick     int
	BaseDead bool
	Lives    int

	rng       *rand.Rand
	booms     []*boom
	spawns    []level.Point
	start     level.Point
	nextSpawn int
	wait      int // until the next enemy
	pause     int // between two enemies
	mood      int // how long enemies stay in one mood
}

func NewWorld(l *level.Level, seed uint64) *World {
	w := &World{
		Field: newField(l), Lives: 3, spawns: l.Spawns, start: l.Start[0],
		rng: rand.New(rand.NewPCG(seed, seed)), pause: 190 - 4*l.Number,
	}
	w.mood = w.pause * 8
	for _, name := range l.Enemies {
		w.Queue = append(w.Queue, kindOf(name))
	}
	w.Players = append(w.Players, w.newPlayer())
	return w
}

func (w *World) newPlayer() *Tank {
	t := &Tank{X: float64(w.start[0] * Cell), Y: float64(w.start[1] * Cell), HP: 1, Speed: 0.75, Shell: 2, Mag: 1, born: spawnTime, Shield: spawnTime + 180}
	t.px, t.py = t.X, t.Y
	return t
}

// Over reports that the battle is lost.
func (w *World) Over() bool { return w.BaseDead || w.Lives <= 0 }

// Clear reports that nobody is left to fight.
func (w *World) Clear() bool { return len(w.Queue) == 0 && len(w.Enemies) == 0 }

func (w *World) tanks() []*Tank {
	all := make([]*Tank, 0, len(w.Players)+len(w.Enemies))
	for _, t := range w.Players {
		if !t.Dead {
			all = append(all, t)
		}
	}
	for _, t := range w.Enemies {
		if !t.Dead {
			all = append(all, t)
		}
	}
	return all
}

var dirButtons = [4]engine.Buttons{engine.BtnUp, engine.BtnRight, engine.BtnDown, engine.BtnLeft}

// Update moves everything by one step.
func (w *World) Update(held [2]engine.Buttons) {
	w.Tick++
	for i, t := range w.Players {
		if t.Dead {
			if t.born++; t.born > 60 && w.Lives > 1 {
				w.Lives--
				w.Players[i] = w.newPlayer()
			} else if t.born > 60 {
				w.Lives = 0
			}
			continue
		}
		if !t.tick() || w.Over() {
			continue
		}
		w.steer(t, held[i])
	}
	w.spawn()
	for _, t := range w.Enemies {
		if t.tick() {
			w.think(t)
		}
	}
	w.moveBullets()
	w.Enemies = sweep(w.Enemies, func(t *Tank) bool { return t.Dead })
	w.ageBooms()
}

func (w *World) steer(t *Tank, held engine.Buttons) {
	moving := false
	for d, btn := range dirButtons {
		if held.Has(btn) {
			w.face(t, Dir(d))
			w.drive(t, t.Speed)
			moving = true
			break
		}
	}
	switch {
	case !w.Field.icy(t):
		t.slide = 0
	case moving:
		t.slide = 28
	case t.slide > 0:
		t.slide--
		w.drive(t, t.Speed)
	}
	if held.Has(engine.BtnFire) {
		w.fire(t)
	}
}

// Draw paints the field with its corner at 0,0.
func (w *World) Draw(c engine.Canvas, blend float64) {
	w.Field.draw(c, w.Tick)
	if w.BaseDead {
		c.Sprite("eagle_dead", baseX, baseY)
	} else {
		c.Sprite("eagle", baseX, baseY)
	}
	for _, t := range w.tanks() {
		t.draw(c, blend)
	}
	for _, b := range w.Bullets {
		b.draw(c, blend)
	}
	w.Field.drawTrees(c)
	for _, b := range w.booms {
		b.draw(c)
	}
}
