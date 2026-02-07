package game

import (
	"fmt"

	"battlecity/internal/engine"
	"battlecity/internal/ui"
)

// title is the first screen. It slides in from below like the original did.
type title struct {
	app  *App
	menu ui.Menu
	tick int
	y    float64
}

func (a *App) title() {
	t := &title{app: a, y: engine.ScreenH}
	items := []ui.Item{
		{Label: "NEW GAME", Pick: func() { a.campaign(1, 1) }},
		{Label: "2 PLAYERS", Pick: func() { a.campaign(1, 2) }},
		{Label: "LEVEL SELECT", Pick: func() { a.pickStage() }},
		{Label: "SURVIVAL", Pick: func() { a.lobby() }},
		{Label: "STAGE EDITOR", Pick: func() { a.editor() }},
		{Label: "SETTINGS", Pick: func() { a.settings() }},
	}
	if n := a.Save.Unlocked; n > 1 {
		items = append([]ui.Item{{Label: fmt.Sprintf("CONTINUE STAGE %d", n), Pick: func() { a.campaign(n, 1) }}}, items...)
	}
	t.menu = ui.Menu{Items: items, X: 80, Y: 114, Gap: 13, Beep: a.Audio.Play}
	a.show(t)
}

func (t *title) Update(float64) {
	t.app.poll()
	t.app.Audio.Music("title")
	t.tick++
	if t.y > 0 {
		t.y -= 2
		if t.app.Input.Pressed(^engine.Buttons(0)) || t.app.Input.Point.Clicked {
			t.y = 0
		}
		return
	}
	t.menu.Update(t.app.Input)
}

func (t *title) Draw(f engine.Frame) {
	c := t.app.canvas(f)
	c.Fill(ui.Black)
	c = c.At(0, t.y)
	ui.Center(c, fmt.Sprintf("HI-SCORE %6d", t.app.Save.Best), 16, ui.White)
	c.Sprite("ui/logo", 34, 36)
	t.menu.Draw(c, t.tick)
	if t.y == 0 && t.tick/30%2 == 0 {
		hint := "PRESS ENTER"
		if engine.Touch() {
			hint = "TAP TO PLAY"
		}
		ui.Center(c, hint, 227, ui.Dim)
	}
}
