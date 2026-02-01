package entities

import "battlecity/internal/engine"

// Bullet flies straight until it meets something. X, Y is its middle.
type Bullet struct {
	X, Y   float64
	px, py float64
	Dir    Dir
	Speed  float64
	Drift  float64 // sideways, for the fan of the boss
	Pierce bool

	from *Tank
	gone bool
}

func (b *Bullet) box() engine.Rect { return engine.Rect{X: b.X - 2, Y: b.Y - 2, W: 4, H: 4} }

// kill removes a bullet and frees its place in the magazine.
func (b *Bullet) kill() {
	if !b.gone {
		b.gone = true
		b.from.shots--
	}
}

// Bullets move in small steps, two fast ones could fly through each other
// otherwise.
const hops = 2

func (w *World) moveBullets() {
	for _, b := range w.Bullets {
		b.px, b.py = b.X, b.Y
	}
	for range hops {
		for _, b := range w.Bullets {
			if b.gone {
				continue
			}
			dx, dy := b.Dir.vec()
			b.X += (dx*b.Speed - dy*b.Drift) / hops
			b.Y += (dy*b.Speed + dx*b.Drift) / hops
			w.hitWall(b)
			w.hitBase(b)
			w.hitTanks(b)
		}
		w.hitBullets()
	}
	w.Bullets = sweep(w.Bullets, func(b *Bullet) bool { return b.gone })
}

// hitWall takes a slice as wide as a tank and one piece deep out of the wall.
func (w *World) hitWall(b *Bullet) {
	if !w.Field.solid(b.box(), false) {
		return
	}
	depth := float64(piece)
	if b.Pierce {
		depth *= 2
	}
	r := engine.Rect{X: b.X - 8, Y: b.Y - 8, W: 16, H: 16}
	// Start at the piece the tip of the bullet is in.
	switch b.Dir {
	case Up:
		r.Y, r.H = floor4(b.Y-2)+piece-depth, depth
	case Down:
		r.Y, r.H = floor4(b.Y+1.99), depth
	case Left:
		r.X, r.W = floor4(b.X-2)+piece-depth, depth
	case Right:
		r.X, r.W = floor4(b.X+1.99), depth
	}
	if _, hard := w.Field.smash(r, b.Pierce); !b.from.Enemy {
		if hard && !b.Pierce {
			w.sound("steel")
		} else {
			w.sound("brick")
		}
	}
	b.pop(w)
}

// pop ends a bullet with a small explosion.
func (b *Bullet) pop(w *World) {
	b.kill()
	w.explode(b.X, b.Y, false, 0)
}

func (w *World) hitBase(b *Bullet) {
	if b.gone || w.BaseDead || !b.box().Overlaps(eagle) {
		return
	}
	b.pop(w)
	w.BaseDead = true
	w.sound("base")
	w.explode(baseX+8, baseY+8, true, 0)
}

func (w *World) hitTanks(b *Bullet) {
	for _, t := range w.tanks() {
		if b.gone || t == b.from || t.born > 0 || t.Enemy && b.from.Enemy || !b.box().Overlaps(t.box()) {
			continue
		}
		if t.Shield > 0 {
			b.kill()
			return
		}
		b.pop(w)
		w.damage(t, b.from)
	}
}

// stunTime is how long a hit by a friend hurts.
const stunTime = 180

// damage takes one hit point.
func (w *World) damage(t, by *Tank) {
	if !t.Enemy && !by.Enemy {
		t.Stun = stunTime
		return
	}
	if t.Flash {
		t.Flash = false
		w.drop()
	}
	if t.HP--; t.HP > 0 {
		w.sound("hit")
		return
	}
	points := 0
	if t.Enemy {
		points = specs[t.Kind].points
		w.Crew[by.Player].Kills[t.Kind]++
		w.score(by, points)
	}
	w.destroy(t, points)
}

func (w *World) destroy(t *Tank, points int) {
	t.Dead = true
	if t.Enemy {
		w.sound("boom")
	} else {
		w.sound("bigboom")
		w.Crew[t.Player].Stars = 0
		if w.Crew[t.Player].Lives == 1 {
			w.Crew[t.Player].Lives = 0
		}
	}
	w.explode(t.X+8, t.Y+8, true, points)
}

// hitBullets lets bullets of the two sides cancel each other.
func (w *World) hitBullets() {
	for i, a := range w.Bullets {
		for _, b := range w.Bullets[i+1:] {
			if a.gone || b.gone || a.from.Enemy == b.from.Enemy {
				continue
			}
			if dx, dy := a.X-b.X, a.Y-b.Y; dx*dx < 36 && dy*dy < 36 {
				a.kill()
				b.kill()
			}
		}
	}
}

func floor4(v float64) float64 { return float64(int(v+piece)/piece*piece - piece) }

// sweep drops the elements that are over.
func sweep[T any](list []T, over func(T) bool) []T {
	kept := list[:0]
	for _, v := range list {
		if !over(v) {
			kept = append(kept, v)
		}
	}
	clear(list[len(kept):])
	return kept
}

func (b *Bullet) draw(c engine.Canvas, blend float64) {
	c.Sprite("bullet", b.px+(b.X-b.px)*blend-2, b.py+(b.Y-b.py)*blend-2)
}

// Hostile reports whether an enemy fired it.
func (b *Bullet) Hostile() bool { return b.from.Enemy }
