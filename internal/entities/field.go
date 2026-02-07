// Package entities simulates a battle: the field, tanks, bullets and
// everything that blows up. It does not need a window.
package entities

import (
	"math"

	"battlecity/internal/engine"
	"battlecity/internal/level"
)

const (
	Cell   = 8 // half a tile, the size of a map letter
	Tank16 = 16
	Side   = level.Size * Cell // the field is 208x208
	piece  = 4                 // bricks fall apart in pieces this big
)

const whole = 0b1111 // all four pieces of a brick cell

// Field is the ground with the walls.
type Field struct {
	tiles  [level.Size][level.Size]byte
	bricks [level.Size][level.Size]byte // pieces left: 1 2 on top, 4 8 below
}

func newField(l *level.Level) *Field {
	f := &Field{}
	for y := range level.Size {
		for x := range level.Size {
			f.set(x, y, l.At(x, y))
		}
	}
	return f
}

func (f *Field) set(x, y int, c byte) {
	if c == level.Base {
		c = level.Empty
	}
	f.tiles[y][x], f.bricks[y][x] = c, 0
	if c == level.Brick {
		f.bricks[y][x] = whole
	}
}

// At returns the letter in a cell, steel outside of the field.
func (f *Field) At(x, y int) byte {
	if x < 0 || y < 0 || x >= level.Size || y >= level.Size {
		return level.Steel
	}
	return f.tiles[y][x]
}

func cells(r engine.Rect, size float64) (x0, y0, x1, y1 int) {
	return int(math.Floor(r.X / size)), int(math.Floor(r.Y / size)),
		int(math.Ceil(r.Right()/size)) - 1, int(math.Ceil(r.Bottom()/size)) - 1
}

// solid checks a box piece by piece. Water stops tanks but not bullets.
func (f *Field) solid(r engine.Rect, water bool) bool {
	x0, y0, x1, y1 := cells(r, piece)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			switch f.At(x>>1, y>>1) {
			case level.Steel:
				return true
			case level.Water:
				if water {
					return true
				}
			case level.Brick:
				if f.bricks[y>>1][x>>1]&pieceBit(x, y) != 0 {
					return true
				}
			}
		}
	}
	return false
}

func pieceBit(x, y int) byte { return 1 << (x&1 + y&1*2) }

// smash breaks the walls inside a box. It tells whether anything was hit and
// whether that was steel or the edge of the field.
func (f *Field) smash(r engine.Rect, steel bool) (hit, hard bool) {
	x0, y0, x1, y1 := cells(r, piece)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			cx, cy := x>>1, y>>1
			switch f.At(cx, cy) {
			case level.Steel:
				hit, hard = true, true
				if steel && cx >= 0 && cy >= 0 && cx < level.Size && cy < level.Size {
					f.set(cx, cy, level.Empty)
				}
			case level.Brick:
				if f.bricks[cy][cx]&pieceBit(x, y) == 0 {
					continue
				}
				hit = true
				f.bricks[cy][cx] &^= pieceBit(x, y)
				if f.bricks[cy][cx] == 0 {
					f.set(cx, cy, level.Empty)
				}
			}
		}
	}
	return hit, hard
}

var pieceNames = [4]string{"tile/brick0", "tile/brick1", "tile/brick2", "tile/brick3"}

func (f *Field) draw(c engine.Canvas, tick int) {
	f.each(func(x, y int, t byte) {
		px, py := float64(x*Cell), float64(y*Cell)
		switch t {
		case level.Brick:
			if f.bricks[y][x] == whole {
				c.Sprite("tile/brick", px, py)
				return
			}
			for i, name := range pieceNames {
				if f.bricks[y][x]>>i&1 == 1 {
					c.Sprite(name, px+float64(i%2*piece), py+float64(i/2*piece))
				}
			}
		case level.Steel:
			c.Sprite("tile/steel", px, py)
		case level.Ice:
			c.Sprite("tile/ice", px, py)
		case level.Water:
			c.Sprite(waterNames[tick/32%2], px, py)
		}
	})
}

var waterNames = [2]string{"tile/water0", "tile/water1"}

// drawTrees goes on top of the tanks.
func (f *Field) drawTrees(c engine.Canvas) {
	f.each(func(x, y int, t byte) {
		if t == level.Trees {
			c.Sprite("tile/trees", float64(x*Cell), float64(y*Cell))
		}
	})
}

// icy reports whether the middle of a tank is on ice.
func (f *Field) icy(t *Tank) bool {
	return f.At(int(t.X+8)/Cell, int(t.Y+8)/Cell) == level.Ice
}

func (f *Field) each(do func(x, y int, t byte)) {
	for y := range f.tiles {
		for x, t := range f.tiles[y] {
			if t != level.Empty {
				do(x, y, t)
			}
		}
	}
}

// DrawLevel paints a stage nobody has played yet, for the editor.
func DrawLevel(c engine.Canvas, l *level.Level) {
	f := newField(l)
	f.draw(c, 0)
	c.Sprite("eagle", baseX, baseY)
	f.drawTrees(c)
}
