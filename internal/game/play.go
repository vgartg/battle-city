package game

import (
	"fmt"

	"battlecity/internal/assets"
	"battlecity/internal/engine"
	"battlecity/internal/entities"
	"battlecity/internal/level"
	"battlecity/internal/save"
	"battlecity/internal/ui"
)

// The field on the page.
const fieldX, fieldY = 16, 16

const (
	curtainTime = 24  // the gray doors close and open this long
	introTime   = 130 // the number of the stage stays this long
	clearTime   = 150 // a pause after the last enemy
	overTime    = 200 // GAME OVER crawls up and stands for a while
)

// play is a stage from the curtain to the last explosion.
type play struct {
	app   *App
	level *level.Level
	crew  []*entities.Crew
	world *entities.World
	intro int
	end   int // steps since the stage was won or lost
	pause *ui.Menu
	tick  int

	restart func()
	quit    func()
	won     func()
	lost    func()
}

// campaign starts a new game at a stage.
func (a *App) campaign(stage, players int) {
	var crew []*entities.Crew
	for range players {
		crew = append(crew, entities.NewCrew())
	}
	a.stage(stage, crew)
}

func (a *App) stage(n int, crew []*entities.Crew) {
	a.Save.Unlock(n)
	a.store()
	p := a.start(a.load(n), crew)
	p.restart = func() { a.campaign(n, len(crew)) }
	p.won = func() {
		a.tally(p, func() {
			if n >= save.Stages {
				a.Save.Finished = true
				a.store()
				a.victory(crew)
				return
			}
			a.stage(n+1, crew)
		})
	}
	p.lost = func() { a.tally(p, func() { a.gameOver(p.restart) }) }
}

// start opens the curtain over a stage. The caller decides what comes after.
func (a *App) start(l *level.Level, crew []*entities.Crew) *play {
	a.Input.Two = len(crew) == 2
	p := &play{app: a, level: l, crew: crew, world: entities.NewWorld(l, crew, a.seed()), quit: a.title}
	a.show(p)
	a.Audio.Music("")
	a.Audio.Play("start")
	return p
}

func (p *play) Update(float64) {
	in, au := p.app.Input, p.app.Audio
	p.app.poll()
	p.tick++
	if p.pause != nil {
		if in.Pressed(engine.BtnBack) || in.Pressed(engine.BtnStart) && p.pause.Cursor == 0 {
			p.resume()
			return
		}
		p.pause.Update(in)
		return
	}
	if p.intro++; p.intro < introTime {
		return
	}
	if p.end == 0 && in.Pressed(engine.BtnStart|engine.BtnBack) {
		p.stop()
		return
	}
	w := p.world
	w.Update(in.Held)
	for _, s := range w.Sounds {
		au.Play(s)
	}
	switch {
	case p.end > 0:
		p.end++
	case w.Over():
		p.end = 1
		au.Music("")
		au.Play("gameover")
	case w.Clear():
		p.end = 1
	default:
		au.Music("battle")
	}
	au.Engine(p.motor())
	won := !w.Over()
	if won && p.end > clearTime || !won && p.end > overTime {
		au.Music("")
		for _, c := range p.crew {
			p.app.Save.Best = max(p.app.Save.Best, c.Score)
		}
		p.app.store()
		if won {
			p.won()
		} else {
			p.lost()
		}
	}
}

// motor picks the noise of the engine.
func (p *play) motor() string {
	if p.world.Over() {
		return ""
	}
	for i := range p.crew {
		if p.app.Input.Held[i]&engine.BtnDirs != 0 {
			return "drive"
		}
	}
	return "idle"
}

func (p *play) stop() {
	p.app.pad(false, p)
	p.app.Audio.Pause(true)
	p.app.Audio.Engine("")
	p.app.Audio.Play("pause")
	leave := func(f func()) func() {
		return func() {
			p.app.Audio.Pause(false)
			f()
		}
	}
	p.pause = &ui.Menu{X: 96, Y: 104, Gap: 18, Beep: p.app.Audio.Play, Items: []ui.Item{
		{Label: "RESUME", Pick: p.resume},
		{Label: "RESTART", Pick: leave(p.restart)},
		{Label: "QUIT", Pick: leave(p.quit)},
	}}
}

func (p *play) resume() {
	p.pause = nil
	p.app.pad(true, p)
	p.app.Audio.Pause(false)
	p.app.Input.Forget()
}

func (p *play) Draw(f engine.Frame) {
	c := p.app.canvas(f)
	c.Fill(ui.Gray)
	if p.intro < introTime-curtainTime {
		p.drawIntro(c)
		return
	}
	c.Rect(fieldX, fieldY, entities.Side, entities.Side, ui.Black)
	blend := f.Blend
	if p.pause != nil {
		blend = 1
	}
	field := c.At(fieldX, fieldY)
	p.world.Draw(field, blend)
	p.hud(c)
	if p.world.Calm() && p.world.Tick/16%4 != 3 && !p.world.Over() {
		c.TextTint(fmt.Sprintf("WAVE %d", p.world.Wave), fieldX+80, 104, ui.White)
	}
	if p.world.Over() {
		y := max(104, 224-float64(p.end))
		c.TextTint("GAME", fieldX+88, y, ui.Red)
		c.TextTint("OVER", fieldX+88, y+9, ui.Red)
	}
	if left := introTime - p.intro; left > 0 {
		p.curtain(c, float64(left)/curtainTime)
	}
	if p.pause != nil {
		ui.Box(c, 56, 72, 128, 88)
		if p.tick/16%2 == 0 {
			c.TextTint("PAUSE", 100, 84, ui.Red)
		}
		p.pause.Draw(c, p.tick)
	}
}

func (p *play) drawIntro(c *assets.Canvas) {
	if p.intro < curtainTime {
		c.Fill(ui.Black)
		p.curtain(c, float64(p.intro)/curtainTime)
		return
	}
	ui.Center(c, p.title(), 108, ui.Black)
	if p.level.Name != fmt.Sprintf("stage %d", p.level.Number) && p.level.Number > 0 {
		ui.Center(c, p.level.Name, 124, ui.Black)
	}
}

func (p *play) title() string {
	if p.level.Number == 0 {
		return p.level.Name
	}
	return fmt.Sprintf("STAGE %2d", p.level.Number)
}

// curtain covers a part of the screen from the top and the bottom.
func (p *play) curtain(c *assets.Canvas, part float64) {
	h := engine.ScreenH / 2 * part
	c.Rect(c.OX, 0, c.Frame.View+1, h, ui.Gray)
	c.Rect(c.OX, engine.ScreenH-h, c.Frame.View+1, h, ui.Gray)
}

// hud fills the column to the right of the field, and the scores above it.
func (p *play) hud(c *assets.Canvas) {
	w := p.world
	for i := range min(len(w.Queue), 20) {
		c.Sprite("ui/enemy", 232+float64(i%2*8), 20+float64(i/2*8))
	}
	for i, crew := range p.crew {
		y := 128 + float64(i*24)
		c.TextTint([2]string{"1P", "2P"}[i], 232, y, ui.Black)
		c.Sprite([2]string{"ui/life", "ui/life2"}[i], 232, y+8)
		c.TextTint(fmt.Sprint(max(0, crew.Lives-1)), 240, y+8, ui.Black)
	}
	n := p.level.Number
	if w.Wave > 0 {
		n = w.Wave
	}
	c.Sprite("ui/flag", 232, 184)
	if n > 0 {
		ui.Right(c, fmt.Sprint(n), 248, 200, ui.Black)
	}

	c.TextTint(fmt.Sprintf("1P %06d", p.crew[0].Score), 16, 5, ui.Black)
	if len(p.crew) == 2 {
		ui.Right(c, fmt.Sprintf("2P %06d", p.crew[1].Score), 224, 5, ui.Black)
	} else {
		ui.Right(c, fmt.Sprintf("HI %06d", max(p.app.Save.Best, p.crew[0].Score)), 224, 5, ui.Black)
	}
}
