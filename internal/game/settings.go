package game

import (
	"runtime"

	"battlecity/internal/engine"
	"battlecity/internal/ui"
)

func onOff(v bool) string {
	if v {
		return "ON"
	}
	return "OFF"
}

func (a *App) settings() {
	s := &a.Save.Settings
	number := func(v *int, lo, hi int) func(int) {
		return func(d int) {
			*v = max(lo, min(hi, *v+d))
			a.applySettings()
		}
	}
	toggle := func(v *bool) func(int) {
		return func(int) {
			*v = !*v
			a.applySettings()
		}
	}
	leave := func() {
		a.store()
		a.title()
	}
	items := []ui.Item{
		{Label: "SOUND  ", Value: func() string { return ui.Bar(s.Sound, 10) }, Adjust: number(&s.Sound, 0, 10)},
		{Label: "MUSIC  ", Value: func() string { return ui.Bar(s.Music, 10) }, Adjust: number(&s.Music, 0, 10)},
		{Label: "MUTE   ", Value: func() string { return onOff(s.Mute) }, Adjust: toggle(&s.Mute)},
		{Label: "STICK  ", Value: func() string { return ui.Bar(s.Stick, 5) }, Adjust: number(&s.Stick, 1, 5)},
		{Label: "2P KEYS ", Value: func() string {
			if s.SwapKeys {
				return "1P WASD"
			}
			return "1P ARROWS"
		}, Adjust: toggle(&s.SwapKeys)},
	}
	if runtime.GOOS != "js" {
		items = append(items, ui.Item{Label: "FULLSCREEN ", Value: func() string { return onOff(s.Fullscreen) }, Adjust: toggle(&s.Fullscreen)})
	}
	items = append(items, ui.Item{Label: "BACK", Pick: leave})
	a.show(&board{app: a, song: "title", back: leave, menu: ui.Menu{X: 56, Y: 48, Gap: 18, Beep: a.Audio.Play, Items: items},
		draw: func(b *board, f engine.Frame) {
			c := a.canvas(f)
			c.Fill(ui.Black)
			ui.Center(c, "SETTINGS", 20, ui.Amber)
			b.menu.Draw(c, b.tick)
			lines := []string{"MOVE   ARROWS OR WASD", "FIRE   SPACE J F", "PAUSE  ENTER    MENU  ESC"}
			if engine.Touch() {
				lines = []string{"CROSS TO DRIVE, HOLD FIRE", "II FOR PAUSE", ""}
			}
			for i, l := range lines {
				ui.Center(c, l, 188+float64(i*14), ui.Dim)
			}
		}})
}
