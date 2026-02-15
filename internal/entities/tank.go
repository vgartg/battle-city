package entities

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	"battlecity/internal/engine"
)

// Dir is where a tank looks: up, right, down, left.
type Dir int

const (
	Up Dir = iota
	Right
	Down
	Left
)

func (d Dir) vec() (x, y float64) {
	return [4]float64{0, 1, 0, -1}[d], [4]float64{-1, 0, 1, 0}[d]
}

// Tank is a player or an enemy.
type Tank struct {
	X, Y   float64 // top left corner
	px, py float64 // the same one step ago, for smooth drawing
	Dir    Dir
	Speed  float64
	Shell  float64 // speed of its bullets
	Mag    int     // bullets in the air at once
	Pierce bool    // breaks steel
	Dead   bool

	Enemy  bool
	Kind   Kind
	HP     int
	Player int // 0 or 1
	Shield int // steps of protection left
	Stars  int
	Stun   int  // steps it cannot move after a shot by the other player
	Flash  bool // carries a power-up

	held   engine.Buttons
	slide  int  // steps left to glide on ice
	hunter bool // never loses interest in the players
	born   int  // steps until it is really there
	age    int
	tread  float64
	reload int
	shots  int
}

func (t *Tank) box() engine.Rect { return engine.Rect{X: t.X, Y: t.Y, W: Tank16, H: Tank16} }

// face turns a tank. A turn to the side lines it up with the grid, otherwise
// it would never fit between walls.
func (w *World) face(t *Tank, d Dir) {
	if (t.Dir-d)%2 != 0 {
		if d == Up || d == Down {
			t.X = w.lineUp(t, t.X, func(v float64) engine.Rect { return engine.Rect{X: v, Y: t.Y, W: Tank16, H: Tank16} })
		} else {
			t.Y = w.lineUp(t, t.Y, func(v float64) engine.Rect { return engine.Rect{X: t.X, Y: v, W: Tank16, H: Tank16} })
		}
	}
	t.Dir = d
}

func (w *World) lineUp(t *Tank, v float64, at func(float64) engine.Rect) float64 {
	near := math.Round(v/Cell) * Cell
	if w.free(t, at(near)) {
		return near
	}
	return v
}

// free reports whether a tank may stand in a box.
func (w *World) free(t *Tank, r engine.Rect) bool {
	if w.Field.solid(r, true) || r.Overlaps(eagle) {
		return false
	}
	for _, o := range w.tanks() {
		if o == t || !r.Overlaps(o.box()) {
			continue
		}
		// Tanks that got stuck in each other may still drive apart.
		if t.box().Overlaps(o.box()) && apart(r, o) >= apart(t.box(), o) {
			continue
		}
		return false
	}
	return true
}

func apart(r engine.Rect, o *Tank) float64 { return math.Abs(r.X-o.X) + math.Abs(r.Y-o.Y) }

// drive moves a tank forward and reports whether it got anywhere.
func (w *World) drive(t *Tank, speed float64) bool {
	dx, dy := t.Dir.vec()
	r := t.box()
	r.X += dx * speed
	r.Y += dy * speed
	if !w.free(t, r) {
		// Close the last bit of the gap.
		r.X, r.Y = math.Round(r.X/piece)*piece, math.Round(r.Y/piece)*piece
		if math.Abs(r.X-t.X)+math.Abs(r.Y-t.Y) > speed || !w.free(t, r) || r == t.box() {
			return false
		}
	}
	t.X, t.Y = r.X, r.Y
	t.tread += speed
	return true
}

func (w *World) fire(t *Tank) bool {
	if t.shots >= t.Mag || t.reload > 0 {
		return false
	}
	t.reload = 10
	t.shots++
	dx, dy := t.Dir.vec()
	// The barrel sits on the grid even if the tank does not.
	x, y := t.X+Tank16/2, t.Y+Tank16/2
	if dx == 0 {
		x = math.Round(x/Cell) * Cell
	} else {
		y = math.Round(y/Cell) * Cell
	}
	if t.Kind == Boss && t.Enemy {
		return w.fan(t, x+dx*6, y+dy*6)
	}
	b := &Bullet{X: x + dx*6, Y: y + dy*6, Dir: t.Dir, Speed: t.Shell, Pierce: t.Pierce, from: t}
	b.px, b.py = b.X, b.Y
	w.Bullets = append(w.Bullets, b)
	if !t.Enemy {
		w.sound("shot")
	}
	return true
}

// fan fires three bullets at once, the outer two drift aside.
func (w *World) fan(t *Tank, x, y float64) bool {
	for i := -1; i <= 1; i++ {
		b := &Bullet{X: x, Y: y, Dir: t.Dir, Speed: t.Shell, Drift: float64(i) * t.Shell * 0.35, from: t}
		b.px, b.py = x, y
		w.Bullets = append(w.Bullets, b)
	}
	t.shots += 2 // one is counted already
	return true
}

// tick runs the clocks every tank has. It reports whether the tank may act.
func (t *Tank) tick() bool {
	t.px, t.py = t.X, t.Y
	t.age++
	t.reload = max(0, t.reload-1)
	t.Shield = max(0, t.Shield-1)
	if t.born > 0 {
		t.born--
		return false
	}
	return !t.Dead
}

func (t *Tank) sprite() string {
	if !t.Enemy {
		return "p" + strconv.Itoa(t.Stars+1) + "/" + [2]string{"yellow", "green"}[t.Player]
	}
	name := specs[t.Kind].name
	if t.Flash && t.Kind != Boss && t.age/8%2 == 0 {
		return name + "/red"
	}
	if t.Kind == Boss {
		if t.HP <= 3 && t.age/6%2 == 0 {
			return name + "/silver"
		}
		return name + "/boss"
	}
	if t.Kind == Armor {
		// The paint shows how much it can still take.
		return name + "/" + [...]string{"silver", "silver", "brown", "blue", "teal"}[t.HP]
	}
	return name + "/silver"
}

func (t *Tank) draw(c engine.Canvas, blend float64) {
	if t.Stun/8%2 == 1 {
		return
	}
	x, y := t.px+(t.X-t.px)*blend, t.py+(t.Y-t.py)*blend
	if t.born > 0 {
		c.Sprite("fx/spawn"+strconv.Itoa([...]int{0, 1, 2, 3, 2, 1}[t.born/3%6]), x, y)
		return
	}
	c.Sprite(fmt.Sprintf("tank/%s/%d%d", t.sprite(), t.Dir, int(t.tread/2)%2), x, y)
	if t.Kind == Boss {
		full := float64(specs[Boss].hp)
		c.Rect(x, y-3, Tank16, 2, color.RGBA{99, 99, 99, 255})
		c.Rect(x, y-3, Tank16*float64(t.HP)/full, 2, color.RGBA{216, 40, 0, 255})
	}
	if t.Shield > 0 {
		c.Sprite("fx/shield"+strconv.Itoa(t.Shield/4%2), x, y)
	}
}
