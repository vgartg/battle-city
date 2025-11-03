// Package engine contains the pieces that know nothing about tanks: the loop,
// the input and a few drawing types.
package engine

import "image/color"

const (
	ScreenW = 256 // width of the original screen, the visible part can be wider
	ScreenH = 240
	TPS     = 60
)

// Rect is an axis-aligned box in pixels.
type Rect struct{ X, Y, W, H float64 }

func (r Rect) Right() float64  { return r.X + r.W }
func (r Rect) Bottom() float64 { return r.Y + r.H }

// Overlaps reports whether two boxes share any area.
func (r Rect) Overlaps(o Rect) bool {
	return r.X < o.Right() && o.X < r.Right() && r.Y < o.Bottom() && o.Y < r.Bottom()
}

// Has reports whether a point is inside.
func (r Rect) Has(x, y float64) bool {
	return x >= r.X && x < r.Right() && y >= r.Y && y < r.Bottom()
}

// Canvas is the only drawing API the simulation sees, so it can run without a
// window. Coordinates are game pixels.
type Canvas interface {
	Sprite(name string, x, y float64)
	Rect(x, y, w, h float64, c color.RGBA)
	Text(s string, x, y float64)
}
