package game

import (
	"fmt"

	"battlecity/internal/engine"
	"battlecity/internal/entities"
	"battlecity/internal/ui"
)

// tally counts the wrecks after a stage, one by one.
type tally struct {
	app   *App
	play  *play
	next  func()
	tick  int
	row   int
	shown [2]int
	done  int // steps since everything is counted
}

const teamBonus = 1000 // for the better of two players

func (a *App) tally(p *play, next func()) {
	a.show(&tally{app: a, play: p, next: next})
}

func (t *tally) Update(float64) {
	t.app.poll()
	t.tick++
	in := t.app.Input
	if in.Pressed(engine.BtnStart|engine.BtnFire|engine.BtnBack) || in.Point.Clicked {
		t.finish()
		if t.done > 20 {
			t.next()
			return
		}
	}
	if t.row >= int(entities.Kinds) {
		if t.done == 0 {
			t.bonus()
		}
		if t.done++; t.done > 180 {
			t.next()
		}
		return
	}
	if t.tick < 30 || t.tick%8 != 0 {
		return
	}
	more := false
	for i, c := range t.play.crew {
		if t.shown[i] < c.Kills[t.row] {
			t.shown[i]++
			more = true
		}
	}
	if more {
		t.app.Audio.Play("tick")
		return
	}
	t.row++
	t.shown = [2]int{}
	t.tick = 14
}

func (t *tally) finish() { t.row = int(entities.Kinds) }

// leader is the player who gets the bonus, -1 if nobody does.
func (t *tally) leader() int {
	if len(t.play.crew) < 2 || t.play.world.Over() {
		return -1
	}
	a, b := total(t.play.crew[0]), total(t.play.crew[1])
	switch {
	case a > b:
		return 0
	case b > a:
		return 1
	}
	return -1
}

func (t *tally) bonus() {
	if i := t.leader(); i >= 0 {
		t.play.crew[i].Score += teamBonus
		t.app.Audio.Play("pickup")
	}
}

func total(c *entities.Crew) (n int) {
	for _, k := range c.Kills {
		n += k
	}
	return n
}

func (t *tally) Draw(f engine.Frame) {
	c := t.app.canvas(f)
	c.Fill(ui.Black)
	ui.Center(c, fmt.Sprintf("HI-SCORE %6d", t.app.Save.Best), 16, ui.Red)
	ui.Center(c, t.play.title(), 32, ui.White)
	sides := [2]float64{24, 168}
	for i, crew := range t.play.crew {
		c.TextTint(fmt.Sprintf("%dP", i+1), sides[i], 48, ui.Red)
		c.TextTint(fmt.Sprintf("%8d", crew.Score), sides[i], 60, ui.Amber)
	}
	for k := entities.Kind(0); k < entities.Kinds; k++ {
		y := 80 + float64(k)*21
		if int(k) > t.row {
			break
		}
		c.Sprite("tank/"+k.Sprite()+"/00", 120, y-4)
		for i, crew := range t.play.crew {
			n := crew.Kills[k]
			if int(k) == t.row {
				n = t.shown[i]
			}
			c.TextTint(fmt.Sprintf("%2d", n), [2]float64{96, 144}[i], y, ui.White)
			c.TextTint(fmt.Sprintf("%5d", n*k.Points()), [2]float64{32, 176}[i], y, ui.White)
		}
	}
	y := 80 + float64(entities.Kinds)*21
	c.Rect(96, y-6, 64, 2, ui.White)
	if t.row >= int(entities.Kinds) {
		c.TextTint("TOTAL", 40, y, ui.White)
		for i, crew := range t.play.crew {
			c.TextTint(fmt.Sprintf("%2d", total(crew)), [2]float64{96, 144}[i], y, ui.White)
		}
		if i := t.leader(); i >= 0 {
			c.TextTint("BONUS", sides[i]+8, y+16, ui.Red)
			c.TextTint(fmt.Sprint(teamBonus), sides[i]+16, y+26, ui.White)
		}
	}
}

// board is a full screen message with a menu under it.
type board struct {
	app  *App
	menu ui.Menu
	song string
	back func() // what Esc does
	draw func(b *board, f engine.Frame)
	tick int
}

func (b *board) Update(float64) {
	b.app.poll()
	b.app.Audio.Music(b.song)
	b.tick++
	if b.back != nil && b.app.Input.Pressed(engine.BtnBack) {
		b.back()
		return
	}
	b.menu.Update(b.app.Input)
}

func (b *board) Draw(f engine.Frame) { b.draw(b, f) }

func (a *App) gameOver(again func()) {
	a.show(&board{app: a, back: a.title, menu: ui.Menu{X: 96, Y: 160, Gap: 18, Beep: a.Audio.Play, Items: []ui.Item{
		{Label: "CONTINUE", Pick: again},
		{Label: "MENU", Pick: a.title},
	}}, draw: func(b *board, f engine.Frame) {
		c := a.canvas(f)
		c.Fill(ui.Black)
		bigText(c, "GAME", 64, 40)
		bigText(c, "OVER", 64, 84)
		b.menu.Draw(c, b.tick)
	}})
}

func (a *App) victory(crew []*entities.Crew) {
	a.show(&board{app: a, song: "victory", back: a.title, menu: ui.Menu{X: 104, Y: 208, Gap: 18, Beep: a.Audio.Play, Items: []ui.Item{
		{Label: "MENU", Pick: a.title},
	}}, draw: func(b *board, f engine.Frame) {
		c := a.canvas(f)
		c.Fill(ui.Black)
		bigText(c, "VICTORY", 16, 32)
		ui.Center(c, "THE BASE IS SAFE", 84, ui.White)
		ui.Center(c, "AFTER 50 STAGES", 98, ui.White)
		c.Sprite("eagle", 120, 118)
		for i, crew := range crew {
			ui.Center(c, fmt.Sprintf("%dP %6d", i+1, crew.Score), 148+float64(i*14), ui.Amber)
		}
		// A parade under the eagle.
		for i, name := range []string{"p4/yellow", "p3/yellow", "p2/green", "p1/green"} {
			x := float64((b.tick/2+i*24)%288) - 16
			c.Sprite(fmt.Sprintf("tank/%s/1%d", name, b.tick/4%2), x, 184)
		}
		b.menu.Draw(c, b.tick)
	}})
}
