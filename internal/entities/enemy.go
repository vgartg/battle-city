package entities

import "battlecity/internal/engine"

// Kind tells enemies apart.
type Kind int

const (
	Basic Kind = iota
	Fast
	Power
	Armor
	Boss
	Kinds // how many there are
)

type spec struct {
	name   string
	hp     int
	speed  float64
	shell  float64
	reload int
	points int
}

var specs = [Kinds]spec{
	Basic: {"basic", 1, 0.5, 2, 30, 100},
	Fast:  {"fast", 2, 1, 2, 24, 200},
	Power: {"power", 3, 0.5, 4, 16, 300},
	Armor: {"armor", 4, 0.5, 2, 24, 400},
	Boss:  {"boss", 8, 0.5, 3, 70, 2000},
}

// Points are given for a wreck.
func (k Kind) Points() int { return specs[k].points }

// Sprite is the tank in its usual paint.
func (k Kind) Sprite() string {
	if k == Boss {
		return "boss/boss"
	}
	return specs[k].name + "/silver"
}

func kindOf(name string) Kind {
	for k, s := range specs {
		if s.name == name {
			return Kind(k)
		}
	}
	return Basic
}

const (
	maxEnemies = 4
	maxForTwo  = 6
	spawnTime  = 48 // the star blinks this long before a tank appears
)

// spawn sends in the next enemy when it is time and there is room.
func (w *World) spawn() {
	if w.wait > 0 {
		w.wait--
		return
	}
	if len(w.Queue) == 0 || len(w.Enemies) >= w.room() {
		return
	}
	for range w.spawns {
		p := w.spawns[w.nextSpawn%len(w.spawns)]
		w.nextSpawn++
		t := newEnemy(w.Queue[0], float64(p[0]*Cell), float64(p[1]*Cell))
		if !w.clearOfTanks(t) {
			continue
		}
		w.Queue = w.Queue[1:]
		t.Flash = flashing(w.sent) || t.Kind == Boss
		t.hunter = w.sent%2 == 1
		w.sent++
		if t.Flash {
			w.Item = nil // the old one is gone when the next carrier comes
		}
		w.Enemies = append(w.Enemies, t)
		w.wait = w.pause
		return
	}
}

// room is how many enemies fight at once.
func (w *World) room() int {
	if len(w.Players) == 2 {
		return maxForTwo
	}
	return maxEnemies
}

func newEnemy(k Kind, x, y float64) *Tank {
	s := specs[k]
	return &Tank{
		X: x, Y: y, px: x, py: y, Dir: Down, Enemy: true, Kind: k, HP: s.hp,
		Speed: s.speed, Shell: s.shell, Mag: 1, born: spawnTime,
	}
}

func (w *World) clearOfTanks(t *Tank) bool {
	for _, o := range w.tanks() {
		if o.box().Overlaps(t.box()) {
			return false
		}
	}
	return true
}

// think is the whole mind of an enemy. It wanders at first, then hunts the
// player, and in the end every other one goes for the base.
func (w *World) think(t *Tank) {
	aligned := int(t.X*4)%(Cell*4) == 0 && int(t.Y*4)%(Cell*4) == 0
	if aligned && w.rng.IntN(16) == 0 {
		w.face(t, w.course(t))
	}
	if !w.drive(t, t.Speed) && w.rng.IntN(4) == 0 {
		if w.rng.IntN(2) == 0 {
			w.face(t, w.course(t))
		} else {
			w.face(t, Dir(w.rng.IntN(4)))
		}
	}
	if w.rng.IntN(32) == 0 && w.fire(t) {
		t.reload = specs[t.Kind].reload
	}
}

// course picks the next direction.
func (w *World) course(t *Tank) Dir {
	target := engine.Rect{X: baseX, Y: baseY}
	switch age := w.Tick / w.mood; {
	case age == 0 || w.rng.IntN(2) == 0:
		return Dir(w.rng.IntN(4))
	case age == 1 || t.hunter:
		if p := w.prey(t); p != nil {
			target = p.box()
		}
	}
	dx, dy := target.X-t.X, target.Y-t.Y
	sideways, along := Right, Down
	if dx < 0 {
		sideways = Left
	}
	if dy < 0 {
		along = Up
	}
	if dy == 0 || dx != 0 && w.rng.IntN(2) == 0 {
		return sideways
	}
	return along
}

// prey is the closest player.
func (w *World) prey(t *Tank) (best *Tank) {
	for _, p := range w.Players {
		if !p.Dead && (best == nil || apart(t.box(), p) < apart(t.box(), best)) {
			best = p
		}
	}
	return best
}

// pauseOf is the time between two enemies. The original stages come faster and
// faster, the ones after them have bigger armies and give some air.
func pauseOf(stage int) int {
	if stage > 35 {
		return 150 - stage
	}
	return 190 - 4*stage
}
