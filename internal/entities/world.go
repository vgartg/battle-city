package entities

import (
	"math/rand/v2"

	"battlecity/internal/engine"
	"battlecity/internal/level"
)

const (
	baseX = 12 * Cell
	baseY = 24 * Cell
)

var eagle = engine.Rect{X: baseX, Y: baseY, W: Tank16, H: Tank16}

// Crew is what a player keeps between stages.
type Crew struct {
	Score int
	Lives int // the tank on the field included
	Stars int
	Kills [Kinds]int // on this stage
	bonus bool
}

// NewCrew is a fresh start.
func NewCrew() *Crew { return &Crew{Lives: 3} }

const bonusLife = 20000

// World is one stage being played.
type World struct {
	Field    *Field
	Players  []*Tank
	Enemies  []*Tank
	Queue    []Kind // enemies that have not come yet
	Bullets  []*Bullet
	Tick     int
	BaseDead bool
	Crew     []*Crew
	Item     *Item
	Wave     int      // counts in survival, 0 on usual stages
	Freeze   int      // steps the enemies stand still
	Sounds   []string // what to play after this step

	rng       *rand.Rand
	booms     []*boom
	spawns    []level.Point
	start     []level.Point
	nextSpawn int
	wait      int // until the next enemy
	pause     int // between two enemies
	sent      int // enemies that have come so far
	shovel    int // steps the base stays behind steel
	mood      int // how long enemies stay in one mood
}

// NewWorld starts a stage for one or two players.
func NewWorld(l *level.Level, crew []*Crew, seed uint64) *World {
	w := &World{
		Field: newField(l), Crew: crew, spawns: l.Spawns, start: l.Start,
		rng: rand.New(rand.NewPCG(seed, seed)), pause: pauseOf(l.Number),
	}
	w.mood = max(900, w.pause*8)
	for _, name := range l.Enemies {
		w.Queue = append(w.Queue, kindOf(name))
	}
	for i, c := range crew {
		c.Kills = [Kinds]int{}
		w.Players = append(w.Players, w.newPlayer(i))
	}
	return w
}

func (w *World) newPlayer(i int) *Tank {
	p := w.start[i]
	t := &Tank{
		X: float64(p[0] * Cell), Y: float64(p[1] * Cell), Player: i, HP: 1, Speed: 0.75,
		Stars: w.Crew[i].Stars, born: spawnTime, Shield: spawnTime + 180,
	}
	t.px, t.py = t.X, t.Y
	t.arm()
	if w.Crew[i].Lives <= 0 {
		t.Dead = true
	}
	return t
}

// Over reports that the battle is lost.
func (w *World) Over() bool {
	for _, c := range w.Crew {
		if c.Lives > 0 {
			return w.BaseDead
		}
	}
	return true
}

func (w *World) sound(name string) { w.Sounds = append(w.Sounds, name) }

// score gives points to the player of a tank.
func (w *World) score(t *Tank, n int) {
	c := w.Crew[t.Player]
	c.Score += n
	if !c.bonus && c.Score >= bonusLife {
		c.bonus = true
		c.Lives++
		w.sound("1up")
	}
}

// Clear reports that nobody is left to fight.
func (w *World) Clear() bool { return len(w.Queue) == 0 && len(w.Enemies) == 0 }

func (w *World) tanks() []*Tank {
	all := make([]*Tank, 0, len(w.Players)+len(w.Enemies))
	for _, t := range w.Players {
		if !t.Dead {
			all = append(all, t)
		}
	}
	for _, t := range w.Enemies {
		if !t.Dead {
			all = append(all, t)
		}
	}
	return all
}

const slideTime = 28

var dirButtons = [4]engine.Buttons{engine.BtnUp, engine.BtnRight, engine.BtnDown, engine.BtnLeft}

// Update moves everything by one step.
func (w *World) Update(held [2]engine.Buttons) {
	w.Tick++
	w.Sounds = w.Sounds[:0]
	w.ageShovel()
	w.Freeze = max(0, w.Freeze-1)
	for i, t := range w.Players {
		if t.Dead {
			if t.born++; t.born == 60 && w.Crew[i].Lives > 0 {
				w.Crew[i].Lives--
				w.Players[i] = w.newPlayer(i)
			}
			continue
		}
		if !t.tick() || w.Over() {
			continue
		}
		w.steer(t, held[i])
	}
	w.spawn()
	for _, t := range w.Enemies {
		if t.tick() && w.Freeze == 0 {
			w.think(t)
		}
	}
	if w.Wave > 0 && w.Clear() && !w.Over() {
		w.nextWave()
	}
	w.collect()
	w.moveBullets()
	w.Enemies = sweep(w.Enemies, func(t *Tank) bool { return t.Dead })
	w.ageBooms()
}

// choose picks one direction when several are held: the one pushed last.
func (t *Tank) choose(held engine.Buttons) (Dir, bool) {
	fresh := held &^ t.held
	t.held = held
	for d, btn := range dirButtons {
		if fresh.Has(btn) {
			return Dir(d), true
		}
	}
	if held.Has(dirButtons[t.Dir]) {
		return t.Dir, true
	}
	for d, btn := range dirButtons {
		if held.Has(btn) {
			return Dir(d), true
		}
	}
	return 0, false
}

func (w *World) steer(t *Tank, held engine.Buttons) {
	if t.Stun > 0 {
		t.Stun--
		t.held = held
		return
	}
	// Fire on the press, not while the key is down: a browser that loses the
	// keyup must not leave the tank shooting on its own.
	fire := held&^t.held&engine.BtnFire != 0
	moving := false
	if d, ok := t.choose(held); ok {
		w.face(t, d)
		w.drive(t, t.Speed)
		moving = true
	}
	switch {
	case !w.Field.icy(t):
		t.slide = 0
	case moving:
		t.slide = slideTime
	case t.slide > 0:
		if t.slide == slideTime {
			w.sound("slide")
		}
		t.slide--
		w.drive(t, t.Speed)
	}
	if fire {
		w.fire(t)
	}
}

// Draw paints the field with its corner at 0,0.
func (w *World) Draw(c engine.Canvas, blend float64) {
	w.Field.draw(c, w.Tick)
	if w.BaseDead {
		c.Sprite("eagle_dead", baseX, baseY)
	} else {
		c.Sprite("eagle", baseX, baseY)
	}
	for _, t := range w.tanks() {
		t.draw(c, blend)
	}
	for _, b := range w.Bullets {
		b.draw(c, blend)
	}
	w.Field.drawTrees(c)
	for _, b := range w.booms {
		b.draw(c)
	}
	if w.Item != nil && w.Tick/8%2 == 0 {
		c.Sprite("pow/"+w.Item.Name, w.Item.X, w.Item.Y)
	}
}
