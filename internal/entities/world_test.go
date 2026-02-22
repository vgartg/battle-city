package entities

import (
	"testing"

	"battlecity/internal/engine"
	"battlecity/internal/level"
)

func empty() *level.Level {
	l := level.New()
	for _, p := range level.Fence {
		l.Set(p[0], p[1], level.Empty)
	}
	return l
}

// ready is a field without enemies where the player has already appeared.
func ready(l *level.Level) *World {
	w := NewWorld(l, []*Crew{NewCrew()}, 1)
	w.Queue = nil
	run(w, spawnTime, 0)
	return w
}

func run(w *World, n int, b engine.Buttons) {
	for range n {
		w.Update([2]engine.Buttons{b})
	}
}

func TestTankStopsAtWalls(t *testing.T) {
	l := empty()
	l.Set(8, 20, level.Steel)
	w := ready(l)
	run(w, 200, engine.BtnUp)
	if p := w.Players[0]; p.Y != 21*Cell {
		t.Errorf("stopped at %v, the wall ends at %v", p.Y, 21*Cell)
	}
	run(w, 400, engine.BtnLeft)
	if p := w.Players[0]; p.X != 0 {
		t.Errorf("edge of the field: x = %v", p.X)
	}
}

func TestTurnLinesUp(t *testing.T) {
	w := ready(empty())
	run(w, 6, engine.BtnRight) // 4.5 pixels
	run(w, 1, engine.BtnUp)
	if p := w.Players[0]; p.X != 9*Cell {
		t.Errorf("x = %v, want %v", p.X, 9*Cell)
	}
}

func TestBrickFallsApart(t *testing.T) {
	l := empty()
	for x := 8; x < 10; x++ {
		l.Set(x, 10, level.Brick)
	}
	w := ready(l)
	run(w, 1, engine.BtnUp|engine.BtnFire)
	run(w, 120, 0)
	if got := w.Field.bricks[10][8]; got != 0b0011 {
		t.Errorf("pieces left after one shot: %04b", got)
	}
	run(w, 1, engine.BtnFire)
	run(w, 120, 0)
	if w.Field.At(8, 10) != level.Empty || w.Field.At(9, 10) != level.Empty {
		t.Error("two shots should clear the wall")
	}
}

// A key stuck down (a keyup the browser dropped) must not keep the gun going.
func TestHoldingFireShootsOnce(t *testing.T) {
	w := ready(empty())
	shots, air := 0, 0
	for range 90 { // long enough for the first bullet to fly off and clear
		w.Update([2]engine.Buttons{engine.BtnFire})
		if air == 0 && len(w.Bullets) > 0 {
			shots++ // a new bullet appeared this step
		}
		air = len(w.Bullets)
	}
	if shots != 1 {
		t.Errorf("held fire made %d shots, want 1", shots)
	}
	for len(w.Bullets) > 0 {
		w.Update([2]engine.Buttons{engine.BtnFire})
	}
	w.Update([2]engine.Buttons{0})              // let go
	w.Update([2]engine.Buttons{engine.BtnFire}) // press again
	if len(w.Bullets) == 0 {
		t.Error("a fresh press after release did not fire")
	}
}

func TestOneBulletAtATime(t *testing.T) {
	w := ready(empty())
	run(w, 30, engine.BtnFire)
	if len(w.Bullets) != 1 {
		t.Errorf("%d bullets in the air", len(w.Bullets))
	}
}

func TestArmorTakesFourHits(t *testing.T) {
	w := ready(empty())
	e := newEnemy(Armor, 64, 100)
	e.born = 0
	w.Enemies = append(w.Enemies, e)
	for hit := 1; hit <= 4; hit++ {
		if e.Dead {
			t.Fatalf("dead after %d hits", hit-1)
		}
		w.hitTanks(&Bullet{X: 72, Y: 108, from: w.Players[0]})
	}
	if !e.Dead {
		t.Error("still alive")
	}
}

func TestBaseFalls(t *testing.T) {
	w := ready(empty())
	run(w, 1, engine.BtnRight|engine.BtnFire)
	run(w, 30, 0)
	if !w.BaseDead || !w.Over() {
		t.Error("the player can shoot the base too")
	}
}

func TestBulletsCancel(t *testing.T) {
	w := ready(empty())
	e := newEnemy(Basic, 64, 20)
	mine := &Bullet{X: 72, Y: 100, Dir: Up, Speed: 4, from: w.Players[0]}
	theirs := &Bullet{X: 72, Y: 60, Dir: Down, Speed: 4, from: e}
	w.Bullets = append(w.Bullets, mine, theirs)
	run(w, 20, 0)
	if !mine.gone || !theirs.gone {
		t.Error("bullets flew through each other")
	}
}

func TestEnemiesKeepMoving(t *testing.T) {
	w := NewWorld(empty(), []*Crew{NewCrew()}, 7)
	w.Players[0].Shield = 1 << 30
	seen := map[[2]int]bool{}
	for range 3000 {
		run(w, 1, 0)
		if len(w.Enemies) > maxEnemies {
			t.Fatalf("%d enemies at once", len(w.Enemies))
		}
		for _, e := range w.Enemies {
			seen[[2]int{int(e.X) / 16, int(e.Y) / 16}] = true
		}
	}
	if len(seen) < 60 {
		t.Errorf("enemies visited only %d tiles out of 169", len(seen))
	}
}

func TestIceSlides(t *testing.T) {
	l := empty()
	for x := range level.Size {
		for y := 16; y < 24; y++ {
			l.Set(x, y, level.Ice)
		}
	}
	w := ready(l)
	run(w, 40, engine.BtnUp)
	y := w.Players[0].Y
	run(w, 60, 0)
	if got := y - w.Players[0].Y; got != 21 {
		t.Errorf("glided %v pixels", got)
	}
}

func TestWaterStopsTanksOnly(t *testing.T) {
	l := empty()
	for x := range level.Size {
		l.Set(x, 12, level.Water)
	}
	l.Set(8, 4, level.Brick)
	w := ready(l)
	for i := range 200 {
		b := engine.BtnUp
		if i%12 == 0 { // a tap with a gap, so each is a fresh press
			b |= engine.BtnFire
		}
		w.Update([2]engine.Buttons{b})
	}
	if w.Players[0].Y != 13*Cell {
		t.Errorf("tank at %v", w.Players[0].Y)
	}
	if w.Field.At(8, 4) != level.Empty {
		t.Error("the bullet did not cross the water")
	}
}

func TestPowerUps(t *testing.T) {
	l := level.New()
	w := ready(l)
	p := w.Players[0]
	enemy := func() *Tank {
		e := newEnemy(Armor, 0, 0)
		e.born = 0
		w.Enemies = append(w.Enemies, e)
		return e
	}
	take := func(name string) {
		w.Item = &Item{p.X, p.Y, name}
		run(w, 1, 0)
		if w.Item != nil {
			t.Fatalf("%s was not picked up", name)
		}
	}

	take("helmet")
	if p.Shield < helmetTime-1 {
		t.Error("no shield")
	}
	take("tank")
	if w.Crew[0].Lives != 4 {
		t.Errorf("%d lives", w.Crew[0].Lives)
	}
	for range 4 {
		take("star")
	}
	if p.Stars != 3 || !p.Pierce || p.Mag != 2 || p.Shell != 4 {
		t.Errorf("gun after the stars: %+v", p)
	}

	e := enemy()
	take("clock")
	x, y := e.X, e.Y
	run(w, clockTime-1, 0)
	if e.X != x || e.Y != y {
		t.Error("the clock did not stop the enemy")
	}
	run(w, 300, 0)
	if e.X == x && e.Y == y {
		t.Error("the enemy stands still for good")
	}

	take("grenade")
	if !e.Dead {
		t.Error("the enemy survived a grenade")
	}

	take("shovel")
	if w.Field.At(11, 23) != level.Steel {
		t.Error("no steel around the base")
	}
	run(w, shovelTime, 0)
	if w.Field.At(11, 23) != level.Brick {
		t.Error("the steel stayed")
	}
}

func TestLives(t *testing.T) {
	w := ready(empty())
	killer := newEnemy(Basic, 0, 0)
	for left := 2; left >= 0; left-- {
		p := w.Players[0]
		p.Shield = 0
		w.damage(p, killer)
		run(w, 60, 0)
		if w.Crew[0].Lives != left {
			t.Fatalf("%d lives, want %d", w.Crew[0].Lives, left)
		}
	}
	if !w.Over() {
		t.Error("no lives, still playing")
	}
}

func TestBossFiresAFan(t *testing.T) {
	w := ready(empty())
	b := newEnemy(Boss, 96, 40)
	b.born = 0
	w.Enemies = append(w.Enemies, b)
	if !w.fire(b) || len(w.Bullets) != 3 {
		t.Fatalf("%d bullets", len(w.Bullets))
	}
	b.reload = 0
	if w.fire(b) {
		t.Error("fired again before the first volley landed")
	}
	w.moveBullets()
	if l, m, r := w.Bullets[0], w.Bullets[1], w.Bullets[2]; !(l.X > m.X && m.X > r.X) || m.X != 104 {
		t.Errorf("bullets at %v %v %v", l.X, m.X, r.X)
	}
	for range 8 {
		w.hitTanks(&Bullet{X: 104, Y: 48, from: w.Players[0]})
	}
	if !b.Dead || w.Crew[0].Score < 2000 {
		t.Errorf("dead %v, score %d", b.Dead, w.Crew[0].Score)
	}
}

func TestNobodyDrivesOverTheBase(t *testing.T) {
	w := ready(empty())
	run(w, 200, engine.BtnRight)
	if x := w.Players[0].X; x != baseX-Tank16 {
		t.Errorf("stopped at %v", x)
	}
}

func TestWavesGrow(t *testing.T) {
	w := NewSurvival(level.New(), []*Crew{NewCrew()}, 3)
	size := 0
	for wave := 1; wave <= 12; wave++ {
		if w.Wave != wave {
			t.Fatalf("wave %d, want %d", w.Wave, wave)
		}
		if len(w.Queue) < size {
			t.Errorf("wave %d is smaller than the one before", wave)
		}
		size = min(len(w.Queue), 30)
		if boss := w.Queue[len(w.Queue)-1] == Boss; boss != (wave%5 == 0) {
			t.Errorf("wave %d: boss %v", wave, boss)
		}
		w.Queue, w.Enemies = nil, nil
		w.Players[0].Shield = 1000
		run(w, 1, 0)
	}
}

func TestFriendlyFireStuns(t *testing.T) {
	w := NewWorld(empty(), []*Crew{NewCrew(), NewCrew()}, 1)
	w.Queue = nil
	run(w, spawnTime, 0)
	a, b := w.Players[0], w.Players[1]
	b.Shield = 0
	w.hitTanks(&Bullet{X: b.X + 8, Y: b.Y + 8, from: a})
	x := b.X
	w.Update([2]engine.Buttons{0, engine.BtnRight})
	if b.Dead || b.X != x {
		t.Errorf("dead %v, moved %v", b.Dead, b.X-x)
	}
	for range stunTime {
		w.Update([2]engine.Buttons{0, engine.BtnRight})
	}
	if b.X == x {
		t.Error("still stunned")
	}
}

func TestTwoPlayersShareTheBase(t *testing.T) {
	w := NewWorld(empty(), []*Crew{NewCrew(), NewCrew()}, 1)
	w.Crew[0].Lives = 0
	if w.Over() {
		t.Error("the second player is still there")
	}
	w.Crew[1].Lives = 0
	if !w.Over() {
		t.Error("nobody is left")
	}
}

func TestLastDirectionWins(t *testing.T) {
	w := ready(empty())
	p := w.Players[0]
	for i, step := range []struct {
		held engine.Buttons
		want Dir
	}{
		{engine.BtnLeft, Left},
		{engine.BtnLeft | engine.BtnUp, Up},
		{engine.BtnLeft | engine.BtnUp, Up},
		{engine.BtnLeft | engine.BtnUp | engine.BtnRight, Right},
		{engine.BtnLeft | engine.BtnUp, Up},
		{engine.BtnLeft, Left},
	} {
		run(w, 1, step.held)
		if p.Dir != step.want {
			t.Errorf("step %d: looks %d, want %d", i, p.Dir, step.want)
		}
	}
}
