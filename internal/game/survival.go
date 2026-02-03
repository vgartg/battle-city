package game

import (
	"fmt"
	"time"

	"battlecity/internal/engine"
	"battlecity/internal/entities"
	"battlecity/internal/ui"
)

// arenas are the stages that make good battlefields for endless waves.
var arenas = []int{1, 5, 8, 11, 16, 23, 26, 33, 36, 39, 45}

func (a *App) survival(players int) {
	var crew []*entities.Crew
	for range players {
		crew = append(crew, entities.NewCrew())
	}
	l := a.load(arenas[a.seed()%uint64(len(arenas))])
	l.Name, l.Number = "survival", 0
	p := a.start(l, crew)
	p.world = entities.NewSurvival(l, crew, a.seed())
	p.restart = func() { a.survival(players) }
	p.lost = func() {
		score := 0
		for _, c := range crew {
			score += c.Score
		}
		place := a.Save.AddRecord(p.world.Wave, score, time.Now())
		a.store()
		a.records(place, p.restart)
	}
}

// lobby is where a run starts from.
func (a *App) lobby() {
	a.table(-1, []ui.Item{
		{Label: "1 PLAYER", Pick: func() { a.survival(1) }},
		{Label: "2 PLAYERS", Pick: func() { a.survival(2) }},
		{Label: "BACK", Pick: a.title},
	})
}

// records shows how a run ended.
func (a *App) records(place int, again func()) {
	a.table(place, []ui.Item{{Label: "PLAY AGAIN", Pick: again}, {Label: "MENU", Pick: a.title}})
}

// table lists the ten best runs. The new one, if any, blinks.
func (a *App) table(place int, items []ui.Item) {
	a.show(&board{app: a, song: "title", back: a.title, menu: ui.Menu{X: 96, Y: 200, Gap: 14, Beep: a.Audio.Play, Items: items},
		draw: func(b *board, f engine.Frame) {
			c := a.canvas(f)
			c.Fill(ui.Black)
			ui.Center(c, "SURVIVAL", 14, ui.Amber)
			c.TextTint("   WAVE   SCORE  DATE", 24, 34, ui.Dim)
			for i, r := range a.Save.Survival {
				col := ui.White
				if i+1 == place && b.tick/16%2 == 0 {
					col = ui.Red
				}
				c.TextTint(fmt.Sprintf("%2d %4d  %6d  %s", i+1, r.Wave, r.Score, r.Date), 24, 50+float64(i*14), col)
			}
			if len(a.Save.Survival) == 0 {
				ui.Center(c, "NO RECORDS YET", 100, ui.Dim)
			}
			if place == 0 {
				ui.Center(c, "NOT IN THE TOP TEN THIS TIME", 184, ui.Dim)
			}
			b.menu.Draw(c, b.tick)
		}})
}
