package entities

import (
	"battlecity/internal/engine"
	"battlecity/internal/level"
)

// Item is a power-up lying on the field.
type Item struct {
	X, Y float64
	Name string
}

// ItemNames are all the power-ups there are.
var ItemNames = []string{"helmet", "clock", "shovel", "star", "grenade", "tank"}

const (
	helmetTime = 10 * 60
	clockTime  = 10 * 60
	shovelTime = 20 * 60
	itemPoints = 500
)

// flashing tells which enemies of a stage carry something.
func flashing(n int) bool { return n%7 == 3 }

// drop puts a random power-up somewhere a tank can get to.
func (w *World) drop() {
	name := ItemNames[w.rng.IntN(len(ItemNames))]
	for range 200 {
		x, y := float64(w.rng.IntN(level.Size-1)*Cell), float64(w.rng.IntN(level.Size-3)*Cell)
		if !w.blockedForever(x, y) {
			w.Item = &Item{x, y, name}
			w.sound("item")
			return
		}
	}
}

// blockedForever checks for steel and water, bricks can be shot away.
func (w *World) blockedForever(x, y float64) bool {
	for i := range 4 {
		switch w.Field.At(int(x)/Cell+i%2, int(y)/Cell+i/2) {
		case level.Steel, level.Water:
			return true
		}
	}
	return false
}

func (w *World) collect() {
	for _, t := range w.Players {
		if w.Item == nil || t.Dead || t.born > 0 {
			continue
		}
		if (engine.Rect{X: w.Item.X, Y: w.Item.Y, W: Tank16, H: Tank16}).Overlaps(t.box()) {
			it := w.Item
			w.Item = nil
			w.score(t, itemPoints)
			w.explodePoints(it.X+8, it.Y+8, itemPoints)
			w.sound("pickup")
			w.use(it.Name, t)
		}
	}
}

func (w *World) use(name string, t *Tank) {
	switch name {
	case "helmet":
		t.Shield = helmetTime
	case "clock":
		w.Freeze = clockTime
	case "shovel":
		w.shovel = shovelTime
		w.fence(level.Steel)
	case "star":
		t.Stars = min(3, t.Stars+1)
		w.Crew[t.Player].Stars = t.Stars
		t.arm()
	case "grenade":
		for _, e := range w.Enemies {
			if e.born == 0 && !e.Dead {
				w.destroy(e, 0)
			}
		}
	case "tank":
		w.Crew[t.Player].Lives++
		w.sound("1up")
	}
}

// arm sets up the gun by the number of stars: faster bullets, then two at
// once, then shells that go through steel.
func (t *Tank) arm() {
	t.Shell, t.Mag, t.Pierce = 2, 1, false
	if t.Stars >= 1 {
		t.Shell = 4
	}
	if t.Stars >= 2 {
		t.Mag = 2
	}
	if t.Stars >= 3 {
		t.Pierce = true
	}
}

func (w *World) fence(c byte) {
	for _, p := range level.Fence {
		w.Field.set(p[0], p[1], c)
	}
}

// ageShovel blinks the steel wall before it turns back into bricks.
func (w *World) ageShovel() {
	if w.shovel == 0 {
		return
	}
	w.shovel--
	switch {
	case w.shovel == 0:
		w.fence(level.Brick)
	case w.shovel < 4*60 && w.shovel%16 == 0:
		if w.shovel/16%2 == 0 {
			w.fence(level.Steel)
		} else {
			w.fence(level.Brick)
		}
	}
}
