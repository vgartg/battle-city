// Package ui draws menus and text screens.
package ui

import (
	"image/color"
	"math"
	"strings"

	"battlecity/internal/assets"
	"battlecity/internal/engine"
)

// Colours of the screens.
var (
	White = color.RGBA{252, 252, 252, 255}
	Gray  = color.RGBA{99, 99, 99, 255}
	Dim   = color.RGBA{140, 140, 140, 255}
	Red   = color.RGBA{216, 40, 0, 255}
	Amber = color.RGBA{252, 152, 56, 255}
	Black = color.RGBA{0, 0, 0, 255}
)

// Center draws a line in the middle of the page.
func Center(c *assets.Canvas, s string, y float64, col color.RGBA) {
	c.TextTint(s, math.Floor(float64(engine.ScreenW-len(s)*8)/2), y, col)
}

// Right draws a line that ends at x.
func Right(c *assets.Canvas, s string, x, y float64, col color.RGBA) {
	c.TextTint(s, x-float64(len(s)*8), y, col)
}

// Box draws a framed panel.
func Box(c *assets.Canvas, x, y, w, h float64) {
	c.Rect(x, y, w, h, White)
	c.Rect(x+2, y+2, w-4, h-4, Black)
}

// Bar shows a 0..n value.
func Bar(v, n int) string { return strings.Repeat("=", v) + strings.Repeat("-", n-v) }

// Item is a menu line. Left and Right react to the arrows if Adjust is set.
type Item struct {
	Label  string
	Value  func() string
	Pick   func()
	Adjust func(d int)
}

func (it *Item) text() string {
	if it.Value != nil {
		return it.Label + it.Value()
	}
	return it.Label
}

// Menu is a vertical list with a tank for a cursor.
type Menu struct {
	Items     []Item
	Cursor    int
	X, Y, Gap float64
	Beep      func(name string)
}

// Update moves the cursor and runs the chosen item. Lines can be clicked too.
func (m *Menu) Update(in *engine.Input) {
	n := len(m.Items)
	if in.Pressed(engine.BtnDown) {
		m.Cursor = (m.Cursor + 1) % n
		m.Beep("tick")
	} else if in.Pressed(engine.BtnUp) {
		m.Cursor = (m.Cursor + n - 1) % n
		m.Beep("tick")
	}
	p := in.Point
	row := int(math.Floor((p.Y - m.Y + (m.Gap-8)/2) / m.Gap))
	over := row >= 0 && row < n && p.X > m.X-24 && p.X < math.Max(m.X+136, m.X+float64(len(m.Items[max(0, min(row, n-1))].text())*8+8))
	if over && (p.Moved || p.Clicked) {
		m.Cursor = row
	}
	it := &m.Items[m.Cursor]
	click := over && p.Clicked
	if it.Adjust != nil {
		d := 0
		switch {
		case in.Pressed(engine.BtnLeft):
			d = -1
		case in.Pressed(engine.BtnRight), it.Pick == nil && in.Pressed(engine.BtnFire|engine.BtnStart):
			d = 1
		case click && p.X < m.X+float64(len(it.Label)*8):
			d = -1
		case click:
			d = 1
		}
		if d != 0 {
			it.Adjust(d)
			m.Beep("tick")
		}
		return
	}
	if it.Pick != nil && (click || in.Pressed(engine.BtnStart|engine.BtnFire)) {
		in.Forget()
		m.Beep("select")
		it.Pick()
	}
}

// Draw prints the items from X, Y down.
func (m *Menu) Draw(c *assets.Canvas, tick int) {
	for i := range m.Items {
		y := m.Y + float64(i)*m.Gap
		c.TextTint(m.Items[i].text(), m.X, y, White)
		if i == m.Cursor {
			c.Sprite([2]string{"tank/p1/yellow/10", "tank/p1/yellow/11"}[tick/4%2], m.X-22, y-4)
		}
	}
}
