// Package game puts the scenes together.
package game

import (
	"image/color"
	"math/rand/v2"

	"battlecity/internal/assets"
	"battlecity/internal/engine"
	"battlecity/internal/entities"
	"battlecity/internal/level"
	"battlecity/levels"
)

// App is what every scene can reach.
type App struct {
	Loop  *engine.Loop
	Input *engine.Input
	Atlas *assets.Atlas
}

// New loads the assets and opens the first stage.
func New() (*App, error) {
	atlas, err := assets.Load()
	if err != nil {
		return nil, err
	}
	l, err := level.Load(levels.FS, 1)
	if err != nil {
		return nil, err
	}
	a := &App{Input: engine.NewInput(), Atlas: atlas}
	a.Loop = engine.NewLoop(&play{app: a, world: entities.NewWorld(l, []*entities.Crew{entities.NewCrew()}, rand.Uint64())})
	return a, nil
}

var (
	gray  = color.RGBA{99, 99, 99, 255}
	black = color.RGBA{0, 0, 0, 255}
)

// The field on the page.
const fieldX, fieldY = 16, 16

type play struct {
	app   *App
	world *entities.World
}

func (p *play) Update(float64) {
	p.app.Input.Poll()
	p.world.Update(p.app.Input.Held)
}

func (p *play) Draw(f engine.Frame) {
	c := assets.NewCanvas(p.app.Atlas, f)
	c.Fill(gray)
	c.Rect(fieldX, fieldY, entities.Side, entities.Side, black)
	p.world.Draw(c.At(fieldX, fieldY), f.Blend)
}
