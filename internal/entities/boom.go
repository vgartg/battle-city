package entities

import (
	"fmt"
	"strconv"

	"battlecity/internal/engine"
)

// boom is an explosion around a point, or the points floating where a tank
// used to be.
type boom struct {
	x, y   float64
	big    bool
	points int
	age    int
}

const boomFrame = 4

func (w *World) explode(x, y float64, big bool, points int) {
	w.booms = append(w.booms, &boom{x: x, y: y, big: big, points: points})
}

// explodePoints shows points without the blast.
func (w *World) explodePoints(x, y float64, points int) {
	w.booms = append(w.booms, &boom{x: x, y: y, big: true, points: points, age: boomFrame * len(bigFrames)})
}

func (w *World) ageBooms() {
	w.booms = sweep(w.booms, func(b *boom) bool {
		b.age++
		switch {
		case b.points > 0:
			return b.age > boomFrame*7+30
		case b.big:
			return b.age >= boomFrame*7
		}
		return b.age >= boomFrame*3
	})
}

var bigFrames = [...]int{0, 1, 2, 3, 4, 3, 1}

func (b *boom) draw(c engine.Canvas) {
	f := b.age / boomFrame
	if b.big {
		if f >= len(bigFrames) {
			drawPoints(c, b.points, b.x, b.y)
			return
		}
		f = bigFrames[f]
	}
	half := 8.0
	if f > 2 {
		half = 16
	}
	c.Sprite("fx/boom"+strconv.Itoa(f), b.x-half, b.y-half)
}

func drawPoints(c engine.Canvas, n int, x, y float64) {
	s := fmt.Sprint(n)
	for i, r := range s {
		c.Sprite("mini/"+string(r), x-float64(len(s)*2)+float64(i*4), y-3)
	}
}
