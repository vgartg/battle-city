package game

import (
	"fmt"
	"math"

	"battlecity/internal/assets"
	"battlecity/internal/engine"
	"battlecity/internal/save"
	"battlecity/internal/ui"
)

// bigText is made of bricks, like the logo.
func bigText(c *assets.Canvas, s string, x, y float64) {
	for i, r := range s {
		c.Sprite("big/"+string(r), x+float64(i*32), y)
	}
}

// picker is a grid with all the stages.
type picker struct {
	app    *App
	cursor int // 0 is the first stage, save.Stages is the way back
	tick   int
}

const (
	cols  = 10
	cellW = 22.0
	cellH = 24.0
	gridX = 18.0
	gridY = 48.0
	backY = gridY + save.Stages/cols*cellH + 14
)

func (a *App) pickStage() {
	a.show(&picker{app: a, cursor: a.Save.Unlocked - 1})
}

func (p *picker) Update(float64) {
	p.app.poll()
	p.app.Audio.Music("title")
	p.tick++
	in := p.app.Input
	was := p.cursor
	const back = save.Stages
	switch {
	case in.Pressed(engine.BtnBack):
		p.app.title()
		return
	case in.Pressed(engine.BtnRight):
		p.cursor = (p.cursor + 1) % (back + 1)
	case in.Pressed(engine.BtnLeft):
		p.cursor = (p.cursor + back) % (back + 1)
	case in.Pressed(engine.BtnDown):
		if p.cursor == back {
			p.cursor = 0
		} else {
			p.cursor = min(p.cursor+cols, back)
		}
	case in.Pressed(engine.BtnUp):
		if p.cursor == back {
			p.cursor = back - cols
		} else if p.cursor -= cols; p.cursor < 0 {
			p.cursor = back
		}
	}
	pick := in.Pressed(engine.BtnFire | engine.BtnStart)
	if pt := in.Point; pt.Moved || pt.Clicked {
		x, y := int(math.Floor((pt.X-gridX)/cellW)), int(math.Floor((pt.Y-gridY)/cellH))
		if x >= 0 && x < cols && y >= 0 && y < back/cols {
			p.cursor = y*cols + x
			pick = pick || pt.Clicked
		} else if math.Abs(pt.Y-backY-4) < 14 && math.Abs(pt.X-128) < 50 {
			p.cursor = back
			pick = pick || pt.Clicked
		}
	}
	if p.cursor != was {
		p.app.Audio.Play("tick")
	}
	if !pick {
		return
	}
	if p.cursor == back {
		p.app.Audio.Play("select")
		p.app.title()
	} else if p.cursor < p.app.Save.Unlocked {
		p.app.campaign(p.cursor+1, 1)
	} else {
		p.app.Audio.Play("steel")
	}
}

func (p *picker) Draw(f engine.Frame) {
	c := p.app.canvas(f)
	c.Fill(ui.Black)
	ui.Center(c, "SELECT A STAGE", 20, ui.White)
	for i := range save.Stages {
		x, y := gridX+float64(i%cols)*cellW, gridY+float64(i/cols)*cellH
		if i == p.cursor {
			c.Rect(x-1, y-1, cellW, cellH-2, ui.Amber)
		}
		bg, fg := ui.Gray, ui.White
		if i >= p.app.Save.Unlocked {
			bg, fg = ui.Black, ui.Dim
		}
		c.Rect(x+1, y+1, cellW-4, cellH-6, bg)
		c.TextTint(fmt.Sprintf("%2d", i+1), x+2, y+6, fg)
	}
	c.TextTint("BACK", 112, backY, ui.White)
	if p.cursor == save.Stages {
		c.Sprite([2]string{"tank/p1/yellow/10", "tank/p1/yellow/11"}[p.tick/4%2], 90, backY-4)
	}
}
