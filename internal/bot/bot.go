// Package bot plays the game by itself. Tests use it to see whether stages can
// be won, and the screenshot tool to have something going on.
package bot

import (
	"container/heap"
	"math"

	"battlecity/internal/engine"
	"battlecity/internal/entities"
	"battlecity/internal/level"
)

var steps = [4]level.Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

var buttons = [4]engine.Buttons{engine.BtnUp, engine.BtnRight, engine.BtnDown, engine.BtnLeft}

// Bot drives one player.
type Bot struct {
	Player int
	Reach  float64 // how far from the base it goes
	last   [2]float64
	stuck  int
	shake  int
	firing bool // held fire last step
}

// Next returns the buttons for the next step. The gun fires on a press, so the
// bot lets go of fire every other step to keep shooting.
func (b *Bot) Next(w *entities.World) engine.Buttons {
	out := b.decide(w)
	if out.Has(engine.BtnFire) && b.firing {
		out &^= engine.BtnFire
	}
	b.firing = out.Has(engine.BtnFire)
	return out
}

func (b *Bot) decide(w *entities.World) engine.Buttons {
	t := w.Players[b.Player]
	if t.Dead {
		return 0
	}
	if d, ok := b.threat(w, t); ok {
		return b.shoot(w, t, d)
	}
	// Of those in the line of fire, the one closest to the base.
	best, dir := math.Inf(1), -1
	for _, e := range w.Enemies {
		home := math.Hypot(e.X-96, e.Y-192)
		if d, ok := aim(w, t, e.X+8, e.Y+8); ok && !e.Dead && home < best {
			best, dir = home, d
		}
	}
	if dir >= 0 {
		return b.shoot(w, t, dir)
	}
	return b.travel(w, t)
}

// shoot faces a direction and fires. Moving is a side effect of turning.
func (b *Bot) shoot(w *entities.World, t *entities.Tank, d int) engine.Buttons {
	if int(t.Dir) != d {
		return buttons[d]
	}
	return engine.BtnFire
}

// threat looks for a bullet that is about to hit.
func (b *Bot) threat(w *entities.World, t *entities.Tank) (int, bool) {
	for _, s := range w.Bullets {
		if !s.Hostile() {
			continue
		}
		dx, dy := s.X-t.X-8, s.Y-t.Y-8
		d := (int(s.Dir) + 2) % 4
		ahead := dx*float64(steps[d][0]) + dy*float64(steps[d][1])
		side := math.Abs(dx*float64(steps[d][1])) + math.Abs(dy*float64(steps[d][0]))
		if side < 8 && ahead > 0 && ahead < 72 && safe(t, d) {
			return d, true
		}
	}
	return 0, false
}

// safe keeps the bot from shooting its own base.
func safe(t *entities.Tank, d int) bool {
	bx, by := float64(level.Eagle[0]*8+8)-t.X-8, float64(level.Eagle[1]*8+8)-t.Y-8
	ahead := bx*float64(steps[d][0]) + by*float64(steps[d][1])
	side := math.Abs(bx*float64(steps[d][1])) + math.Abs(by*float64(steps[d][0]))
	return ahead <= 0 || side > 11
}

// aim tells which way to shoot at a point, if there is a line of fire.
func aim(w *entities.World, t *entities.Tank, x, y float64) (int, bool) {
	dx, dy := x-t.X-8, y-t.Y-8
	d := -1
	switch {
	case math.Abs(dx) < 7 && dy < 0:
		d = 0
	case math.Abs(dx) < 7:
		d = 2
	case math.Abs(dy) < 7 && dx > 0:
		d = 1
	case math.Abs(dy) < 7:
		d = 3
	default:
		return 0, false
	}
	if !safe(t, d) {
		return 0, false
	}
	n := int((math.Abs(dx) + math.Abs(dy)) / 8)
	bricks := 0
	cx, cy := int(t.X+8)/8, int(t.Y+8)/8
	for i := 1; i < n; i++ {
		px, py := cx+steps[d][0]*i, cy+steps[d][1]*i
		for k := range 2 {
			x, y := px-k*(1-abs(steps[d][0])), py-k*(1-abs(steps[d][1]))
			switch c := w.Field.At(x, y); {
			case c == level.Steel && !t.Pierce:
				return 0, false
			case c == level.Brick:
				bricks++
			}
		}
	}
	return d, bricks < 4
}

func abs(v int) int { return max(v, -v) }

func (b *Bot) travel(w *entities.World, t *entities.Tank) engine.Buttons {
	if at := [2]float64{t.X, t.Y}; at == b.last {
		b.stuck++
	} else {
		b.last, b.stuck = at, 0
	}
	if b.stuck > 90 {
		b.shake, b.stuck = 20, 0
	}
	if b.shake > 0 {
		b.shake--
		return buttons[(w.Tick/20)%4]
	}
	from := level.Point{int(math.Round(t.X / 8)), int(math.Round(t.Y / 8))}
	goal, ok := b.goal(w, t)
	if !ok {
		return 0
	}
	d, ok := route(w, t, from, goal)
	if !ok {
		return 0
	}
	out := buttons[d]
	// Bricks in the way are shot, unless the base is behind them.
	if blocked(w, from, d) == level.Brick && int(t.Dir) == d && safe(t, d) {
		out |= engine.BtnFire
	}
	return out
}

func (b *Bot) goal(w *entities.World, t *entities.Tank) (level.Point, bool) {
	if w.Item != nil && math.Hypot(w.Item.X-96, w.Item.Y-192) < b.Reach {
		return level.Point{int(w.Item.X) / 8, int(w.Item.Y) / 8}, true
	}
	best := math.Inf(1)
	var p level.Point
	for _, e := range w.Enemies {
		// The one closest to the base first. Those far away can wait, chasing
		// them leaves the base alone.
		home := math.Hypot(e.X-96, e.Y-192)
		d := home + 0.3*math.Hypot(e.X-t.X, e.Y-t.Y)
		if !e.Dead && home < b.Reach && d < best {
			best = d
			p = level.Point{int(math.Round(e.X / 8)), int(math.Round(e.Y / 8))}
		}
	}
	if best < math.Inf(1) {
		return p, true
	}
	return level.Point{12, 19}, true
}

// blocked returns the hardest tile in front of a tank.
func blocked(w *entities.World, p level.Point, d int) byte {
	worst := byte(level.Empty)
	for k := range 2 {
		x, y := p[0]+k, p[1]+k
		switch d {
		case 0:
			y = p[1] - 1
		case 1:
			x = p[0] + 2
		case 2:
			y = p[1] + 2
		case 3:
			x = p[0] - 1
		}
		switch c := w.Field.At(x, y); {
		case c == level.Steel, c == level.Water, x-level.Eagle[0] >= 0 && x-level.Eagle[0] < 2 && y >= level.Eagle[1]:
			return level.Steel
		case c == level.Brick:
			worst = c
		}
	}
	return worst
}

type node struct {
	p    level.Point
	cost int
	dir  int // the first step
}

type queue []node

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].cost < q[j].cost }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any)        { *q = append(*q, v.(node)) }
func (q *queue) Pop() any {
	old := *q
	v := old[len(old)-1]
	*q = old[:len(old)-1]
	return v
}

// route finds the first step of the cheapest way.
func route(w *entities.World, t *entities.Tank, from, to level.Point) (int, bool) {
	var seen [level.Size][level.Size]bool
	q := &queue{{p: from, dir: -1}}
	for q.Len() > 0 {
		n := heap.Pop(q).(node)
		if seen[n.p[1]][n.p[0]] {
			continue
		}
		seen[n.p[1]][n.p[0]] = true
		if n.p == to {
			return n.dir, n.dir >= 0
		}
		for d, s := range steps {
			p := level.Point{n.p[0] + s[0], n.p[1] + s[1]}
			if p[0] < 0 || p[1] < 0 || p[0] > level.Size-2 || p[1] > level.Size-2 || seen[p[1]][p[0]] {
				continue
			}
			cost := n.cost + 1
			switch blocked(w, n.p, d) {
			case level.Steel:
				if !t.Pierce {
					continue
				}
				cost += 8
			case level.Brick:
				cost += 4
			}
			dir := n.dir
			if dir < 0 {
				dir = d
			}
			heap.Push(q, node{p, cost, dir})
		}
	}
	return 0, false
}
