package game

import (
	"path/filepath"
	"testing"

	"battlecity/internal/engine"
	"battlecity/internal/level"
)

// table is an app without a window whose buttons are pushed by a test.
type table struct {
	*App
	t    *testing.T
	held [2]engine.Buttons
}

func newTable(t *testing.T) *table {
	a, err := New(Options{Mute: true, Seed: 1, Save: filepath.Join(t.TempDir(), "save.json")})
	if err != nil {
		t.Fatal(err)
	}
	tb := &table{App: a, t: t}
	a.Input.Source = func() [2]engine.Buttons { return tb.held }
	return tb
}

func (tb *table) wait(n int) {
	for range n {
		if err := tb.Loop.Step(); err != nil {
			tb.t.Fatal(err)
		}
	}
}

func (tb *table) push(list ...engine.Buttons) {
	for _, b := range list {
		tb.held[0] = b
		tb.wait(1)
		tb.held[0] = 0
		tb.wait(1)
	}
}

func scene[T engine.Scene](tb *table) T {
	tb.t.Helper()
	s, ok := tb.Loop.Scene().(T)
	if !ok {
		tb.t.Fatalf("scene is %T", tb.Loop.Scene())
	}
	return s
}

func TestWinningGoesToTheNextStage(t *testing.T) {
	tb := newTable(t)
	tb.push(engine.BtnStart, engine.BtnStart) // stop the slide, new game
	p := scene[*play](tb)
	tb.wait(introTime)
	p.world.Queue, p.world.Enemies = nil, nil
	tb.wait(clearTime + 2)
	scene[*tally](tb)
	tb.push(engine.BtnStart)
	tb.wait(200)
	if p := scene[*play](tb); p.level.Number != 2 || tb.Save.Unlocked != 2 {
		t.Errorf("stage %d, unlocked %d", p.level.Number, tb.Save.Unlocked)
	}
}

func TestLosingOffersToContinue(t *testing.T) {
	tb := newTable(t)
	tb.campaign(7, 1)
	tb.wait(introTime)
	scene[*play](tb).world.BaseDead = true
	tb.wait(overTime + 2)
	scene[*tally](tb)
	tb.wait(400)
	scene[*board](tb)
	tb.push(engine.BtnStart)
	if p := scene[*play](tb); p.level.Number != 7 || p.crew[0].Lives != 3 {
		t.Errorf("stage %d with %d lives", p.level.Number, p.crew[0].Lives)
	}
}

func TestLastStageIsTheEnd(t *testing.T) {
	tb := newTable(t)
	tb.campaign(50, 1)
	tb.wait(introTime)
	p := scene[*play](tb)
	p.world.Queue, p.world.Enemies = nil, nil
	tb.wait(clearTime + 400)
	scene[*board](tb)
	if !tb.Save.Finished {
		t.Error("the victory is not saved")
	}
}

func TestPauseStopsTheWorld(t *testing.T) {
	tb := newTable(t)
	tb.campaign(1, 1)
	tb.wait(introTime + 50)
	tb.push(engine.BtnStart)
	p := scene[*play](tb)
	tick := p.world.Tick
	tb.wait(50)
	if p.world.Tick != tick {
		t.Error("the world goes on")
	}
	tb.push(engine.BtnStart)
	tb.wait(10)
	if p.world.Tick == tick {
		t.Error("the world did not wake up")
	}
	tb.push(engine.BtnBack, engine.BtnDown, engine.BtnDown, engine.BtnFire)
	scene[*title](tb)
}

func TestMenus(t *testing.T) {
	tb := newTable(t)
	tb.pickStage()
	tb.push(engine.BtnRight, engine.BtnFire) // stage 2 is locked
	scene[*picker](tb)
	tb.push(engine.BtnLeft, engine.BtnFire)
	scene[*play](tb)

	tb.settings()
	tb.push(engine.BtnRight, engine.BtnDown, engine.BtnDown, engine.BtnFire, engine.BtnBack)
	scene[*title](tb)
	if s := tb.Save.Settings; s.Sound != 8 || !s.Mute {
		t.Errorf("settings: %+v", s)
	}
}

func TestSurvivalKeepsRecords(t *testing.T) {
	tb := newTable(t)
	tb.survival(1)
	tb.wait(introTime + 1)
	p := scene[*play](tb)
	p.world.Queue, p.world.Enemies = nil, nil
	tb.wait(2)
	if p.world.Wave != 2 {
		t.Fatalf("wave %d", p.world.Wave)
	}
	p.crew[0].Score = 777
	p.world.BaseDead = true
	tb.wait(overTime + 2)
	scene[*board](tb)
	if r := tb.Save.Survival; len(r) != 1 || r[0].Score != 777 || r[0].Wave != 2 {
		t.Errorf("records: %+v", r)
	}
}

func TestTwoPlayers(t *testing.T) {
	tb := newTable(t)
	tb.campaign(1, 2)
	tb.wait(introTime + 60)
	p := scene[*play](tb)
	tb.held = [2]engine.Buttons{engine.BtnUp, engine.BtnUp}
	tb.wait(40)
	for i, pl := range p.world.Players {
		if pl.Y >= 24*8 {
			t.Errorf("player %d did not move", i+1)
		}
	}
	p.crew[0].Kills[0], p.crew[1].Kills[0] = 3, 5
	before := p.crew[1].Score
	p.world.Queue, p.world.Enemies = nil, nil
	tb.held = [2]engine.Buttons{}
	tb.wait(clearTime + 200)
	if got := p.crew[1].Score - before; got != teamBonus {
		t.Errorf("bonus %d", got)
	}
}

func TestEditor(t *testing.T) {
	tb := newTable(t)
	tb.editor()
	e := scene[*editor](tb)
	tb.push(engine.BtnFire) // a brick tile in the middle
	if e.level.At(12, 12) != level.Brick || e.level.At(13, 13) != level.Brick {
		t.Error("nothing is painted")
	}

	// Steel must not lock in a tank, and nothing replaces the base.
	e.brush = 2
	e.x, e.y = 0, 0
	e.paint()
	e.x, e.y = 12, 24
	e.paint()
	if err := e.level.Check(); err != nil {
		t.Error(err)
	}

	// A new spawn, then away with it.
	e.brush = 6
	e.x, e.y = 6, 6
	tb.push(engine.BtnFire)
	if len(e.level.Spawns) != 4 {
		t.Errorf("%d spawns", len(e.level.Spawns))
	}
	tb.push(engine.BtnFire)
	if len(e.level.Spawns) != 3 {
		t.Errorf("%d spawns", len(e.level.Spawns))
	}

	pick := func(label string) {
		t.Helper()
		for i, it := range e.menu.Items {
			if it.Label == label {
				e.menu.Cursor = i
				tb.push(engine.BtnFire)
				return
			}
		}
		t.Fatalf("no %q in the menu", label)
	}
	tb.push(engine.BtnStart)
	pick("SAVE")
	if tb.Save.Own[0] == nil || tb.Save.Own[0].At(12, 12) != level.Brick {
		t.Fatal("the slot is empty")
	}
	tb.push(engine.BtnStart)
	pick("CLEAR ALL")
	tb.push(engine.BtnStart)
	pick("LOAD")
	if e.level.At(12, 12) != level.Brick {
		t.Error("the stage did not come back")
	}
	tb.push(engine.BtnStart)
	pick("ENEMIES...")
	e.menu.Cursor = 4
	tb.push(engine.BtnRight, engine.BtnRight)
	pick("DONE")
	if n := len(e.level.Enemies); n != 22 || e.level.Enemies[21] != "boss" {
		t.Errorf("%d enemies", n)
	}

	tb.push(engine.BtnStart)
	pick("TEST PLAY")
	tb.wait(introTime)
	scene[*play](tb).world.BaseDead = true
	tb.wait(overTime + 2)
	if scene[*editor](tb) != e {
		t.Error("another editor")
	}
}

func TestEditorIgnoresTheTapThatOpenedIt(t *testing.T) {
	tb := newTable(t)
	tb.Input.Point = engine.Pointer{X: 100, Y: 100, Down: true}
	tb.editor()
	tb.wait(5)
	e := scene[*editor](tb)
	if e.level.At(10, 10) != level.Empty {
		t.Error("painted without asking")
	}
	tb.Input.Point.Down = false
	tb.wait(1)
	tb.Input.Point.Down = true
	tb.wait(1)
	if e.level.At(10, 10) != level.Brick {
		t.Error("does not paint any more")
	}
}
