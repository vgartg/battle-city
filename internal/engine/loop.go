package engine

import (
	"math"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Frame is what a scene draws on: a picture View x ScreenH game pixels big,
// every game pixel being Zoom real ones wide.
type Frame struct {
	*ebiten.Image
	View float64
	Zoom float64
	// Blend tells how far the picture is between the last two steps of the
	// simulation, from 0 to 1.
	Blend float64
}

// Scene is one state of the game: title, playing, game over and so on.
type Scene interface {
	Update(dt float64)
	Draw(f Frame)
}

// Loop runs the current scene at a steady pace of TPS steps per second,
// whatever the refresh rate of the screen is.
type Loop struct {
	scene Scene
	quit  bool

	last   time.Time
	period float64 // smoothed time between two frames, in seconds
	debt   float64 // time not simulated yet, in steps

	outW, outH int // the window in real pixels
	view       float64
	zoom       int
	canvas     *ebiten.Image

	scale, ox, oy float64 // from the canvas to the window
}

func NewLoop(first Scene) *Loop { return &Loop{scene: first, view: ScreenW} }

// Switch replaces the current scene.
func (l *Loop) Switch(s Scene) { l.scene = s }

// Scene returns the current scene.
func (l *Loop) Scene() Scene { return l.scene }

// Quit closes the window at the end of the current frame.
func (l *Loop) Quit() { l.quit = true }

// View is how many game pixels fit on the screen across.
func (l *Loop) View() float64 { return l.view }

// Step advances the game by one tick.
func (l *Loop) Step() error {
	if l.quit {
		return ebiten.Termination
	}
	if l.scene != nil {
		l.scene.Update(1)
	}
	return nil
}

// maxSteps limits catching up after a hiccup: a short pause is better than a
// bullet nobody has seen.
const maxSteps = 4

// Update is called once per displayed frame.
func (l *Loop) Update() error {
	if runtime.GOOS != "js" && inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	now := time.Now()
	if l.last.IsZero() {
		l.last = now.Add(-time.Second / TPS)
	}
	for l.debt += l.pass(now.Sub(l.last).Seconds()) * TPS; l.debt >= 1; l.debt-- {
		if err := l.Step(); err != nil {
			return err
		}
	}
	l.last = now
	if l.quit {
		return ebiten.Termination
	}
	return nil
}

// pass evens out the time between frames. Clocks are noisy, in browsers on
// purpose, and that noise would be visible as trembling.
func (l *Loop) pass(dt float64) float64 {
	dt = math.Min(dt, float64(maxSteps)/TPS)
	if l.period == 0 || math.Abs(dt-l.period) > 0.004 {
		l.period = dt
		return dt
	}
	l.period += (dt - l.period) * 0.05
	return l.period
}

// Limits of the visible width. The narrow one is the original screen, the wide
// one covers phones held sideways.
const (
	minView = ScreenW
	maxView = 620
)

// Fit picks the visible width and the whole-number zoom for a window.
func Fit(w, h int) (view float64, zoom int) {
	if w <= 0 || h <= 0 {
		return ScreenW, 1
	}
	view = math.Max(minView, math.Min(maxView, math.Round(ScreenH*float64(w)/float64(h))))
	scale := math.Min(float64(w)/view, float64(h)/ScreenH)
	limit := 5
	if runtime.GOOS == "js" {
		limit = 4
	}
	return view, max(1, min(limit, int(math.Ceil(scale-0.05))))
}

func (l *Loop) Layout(w, h int) (int, int) {
	scale := ebiten.Monitor().DeviceScaleFactor()
	return l.LayoutPixels(int(float64(w)*scale), int(float64(h)*scale))
}

// LayoutPixels fits the picture in a window measured in real pixels.
func (l *Loop) LayoutPixels(w, h int) (int, int) {
	l.outW, l.outH = max(1, w), max(1, h)
	l.view, l.zoom = Fit(l.outW, l.outH)
	return l.outW, l.outH
}

func (l *Loop) Draw(screen *ebiten.Image) {
	if l.scene == nil {
		return
	}
	w, h := int(l.view)*l.zoom, ScreenH*l.zoom
	if l.canvas == nil || l.canvas.Bounds().Dx() != w || l.canvas.Bounds().Dy() != h {
		if l.canvas != nil {
			l.canvas.Deallocate()
		}
		l.canvas = ebiten.NewImage(w, h)
	}
	l.scene.Draw(Frame{Image: l.canvas, View: l.view, Zoom: float64(l.zoom), Blend: math.Min(l.debt, 1)})

	scale := math.Min(float64(l.outW)/float64(w), float64(l.outH)/float64(h))
	op := &ebiten.DrawImageOptions{}
	if math.Abs(scale-1) < 0.004 {
		scale = 1
	} else {
		op.Filter = ebiten.FilterLinear
	}
	l.scale = scale * float64(l.zoom)
	l.ox = math.Round((float64(l.outW) - float64(w)*scale) / 2)
	l.oy = math.Round((float64(l.outH) - float64(h)*scale) / 2)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(l.ox, l.oy)
	screen.DrawImage(l.canvas, op)
}

// ToPage turns a point of the window into game pixels, counted from the corner
// of the original screen.
func (l *Loop) ToPage(x, y int) (float64, float64) {
	if l.scale == 0 {
		return -1, -1
	}
	return (float64(x)-l.ox)/l.scale - math.Floor((l.view-ScreenW)/2), (float64(y) - l.oy) / l.scale
}

// Run opens the window and blocks until the player leaves.
func Run(l *Loop, title string) error {
	w, h := 800, 600
	if mw, mh := ebiten.Monitor().Size(); mw > 0 && (mw < w*5/4 || mh < h*5/4) {
		w, h = mw*3/4, mh*3/4
	}
	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(ebiten.SyncWithFPS)
	return ebiten.RunGame(l)
}
