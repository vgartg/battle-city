// Package assets loads the generated sprite sheets and draws from them.
package assets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	data "battlecity/assets"
	"battlecity/internal/engine"
)

type frame struct {
	Sheet string `json:"s"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	W     int    `json:"w"`
	H     int    `json:"h"`
}

// Atlas holds every sprite by name.
type Atlas struct {
	img map[string]*ebiten.Image
}

// Load decodes the embedded sheets. It fails only on a broken build.
func Load() (*Atlas, error) {
	raw, err := data.FS.ReadFile("atlas.json")
	if err != nil {
		return nil, err
	}
	frames := map[string]frame{}
	if err := json.Unmarshal(raw, &frames); err != nil {
		return nil, fmt.Errorf("atlas: %w", err)
	}
	a := &Atlas{img: make(map[string]*ebiten.Image, len(frames))}
	sheets := map[string]*ebiten.Image{}
	for name, f := range frames {
		sheet, ok := sheets[f.Sheet]
		if !ok {
			b, err := data.FS.ReadFile(f.Sheet + ".png")
			if err != nil {
				return nil, err
			}
			img, err := png.Decode(bytes.NewReader(b))
			if err != nil {
				return nil, fmt.Errorf("sheet %s: %w", f.Sheet, err)
			}
			sheet = ebiten.NewImageFromImage(img)
			sheets[f.Sheet] = sheet
		}
		a.img[name] = sheet.SubImage(image.Rect(f.X, f.Y, f.X+f.W, f.Y+f.H)).(*ebiten.Image)
	}
	return a, nil
}

// Sounds returns the embedded WAV files by name.
func Sounds() (map[string][]byte, error) {
	files, err := data.FS.ReadDir("sfx")
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(files))
	for _, f := range files {
		b, err := data.FS.ReadFile("sfx/" + f.Name())
		if err != nil {
			return nil, err
		}
		out[strings.TrimSuffix(f.Name(), ".wav")] = b
	}
	return out, nil
}

// Canvas draws atlas sprites on a frame, shifted by an offset.
type Canvas struct {
	Atlas  *Atlas
	Frame  engine.Frame
	OX, OY float64
	op     ebiten.DrawImageOptions
}

var _ engine.Canvas = (*Canvas)(nil)

// NewCanvas is a page the size of the original screen in the middle of a
// frame. Everything is laid out on it, whatever the window looks like.
func NewCanvas(a *Atlas, f engine.Frame) *Canvas {
	return &Canvas{Atlas: a, Frame: f, OX: -math.Floor((f.View - engine.ScreenW) / 2)}
}

// At is the same canvas with its corner moved to a point of the page.
func (c *Canvas) At(x, y float64) *Canvas {
	return &Canvas{Atlas: c.Atlas, Frame: c.Frame, OX: c.OX - x, OY: c.OY - y}
}

// snap rounds a position to real pixels, so that art stays sharp while it
// moves by less than a game pixel.
func (c *Canvas) snap(v float64) float64 { return math.Floor(v*c.Frame.Zoom + 0.5) }

// Sprite draws an image by name.
func (c *Canvas) Sprite(name string, x, y float64) {
	c.draw(name, x, y, color.RGBA{255, 255, 255, 255})
}

func (c *Canvas) draw(name string, x, y float64, tint color.RGBA) {
	img := c.Atlas.img[name]
	if img == nil {
		return
	}
	op := &c.op
	op.GeoM.Reset()
	op.ColorScale.Reset()
	op.GeoM.Scale(c.Frame.Zoom, c.Frame.Zoom)
	op.GeoM.Translate(c.snap(x-c.OX), c.snap(y-c.OY))
	op.ColorScale.ScaleWithColor(tint)
	c.Frame.DrawImage(img, op)
}

// Rect fills a box.
func (c *Canvas) Rect(x, y, w, h float64, col color.RGBA) {
	x0, y0 := c.snap(x-c.OX), c.snap(y-c.OY)
	x1, y1 := c.snap(x+w-c.OX), c.snap(y+h-c.OY)
	vector.FillRect(c.Frame.Image, float32(x0), float32(y0), float32(x1-x0), float32(y1-y0), col, false)
}

// Fill covers the whole frame, outside of the page too.
func (c *Canvas) Fill(col color.RGBA) {
	b := c.Frame.Bounds()
	vector.FillRect(c.Frame.Image, 0, 0, float32(b.Dx()), float32(b.Dy()), col, false)
}

// Text draws upper-cased text with the 8x8 font.
func (c *Canvas) Text(s string, x, y float64) {
	c.TextTint(s, x, y, color.RGBA{255, 255, 255, 255})
}

// TextTint is Text in another colour.
func (c *Canvas) TextTint(s string, x, y float64, col color.RGBA) {
	for i, r := range strings.ToUpper(s) {
		if r != ' ' {
			c.draw("font/"+string(r), x+float64(i*8), y, col)
		}
	}
}
