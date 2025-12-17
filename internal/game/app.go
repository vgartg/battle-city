// Package game puts the scenes together.
package game

import (
	"fmt"
	"io/fs"
	"log"
	"math/rand/v2"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"battlecity/internal/assets"
	"battlecity/internal/audio"
	"battlecity/internal/engine"
	"battlecity/internal/entities"
	"battlecity/internal/level"
	"battlecity/internal/save"
	"battlecity/levels"
)

// Options come from the command line.
type Options struct {
	Levels string // directory with stages, the built-in ones if empty
	Start  int    // stage to start at right away
	Mute   bool
	Save   string // file to keep progress in
	Seed   uint64 // makes games repeat themselves, for tests
}

// App is what every scene can reach.
type App struct {
	Loop  *engine.Loop
	Input *engine.Input
	Atlas *assets.Atlas
	Audio *audio.Player
	Save  *save.Data

	levels fs.FS
	seed   func() uint64
}

// New loads everything and opens the title screen.
func New(o Options) (*App, error) {
	atlas, err := assets.Load()
	if err != nil {
		return nil, err
	}
	a := &App{Input: engine.NewInput(), Atlas: atlas, levels: levels.FS, seed: rand.Uint64}
	if o.Seed != 0 {
		a.seed = func() uint64 { return o.Seed }
	}
	if o.Levels != "" {
		a.levels = os.DirFS(o.Levels)
	}
	if a.Save, err = save.Load(o.Save); err != nil {
		log.Println("save:", err)
	}
	if !o.Mute {
		files, err := assets.Sounds()
		if err != nil {
			return nil, err
		}
		if a.Audio, err = audio.New(files); err != nil {
			log.Println("no sound:", err)
		}
	}
	a.applySettings()
	a.Loop = engine.NewLoop(nil)
	if o.Start > 0 {
		a.campaign(o.Start, 1)
	} else {
		a.title()
	}
	return a, nil
}

func (a *App) applySettings() {
	s := a.Save.Settings
	sound, music := float64(s.Sound)/10, float64(s.Music)/10
	if s.Mute {
		sound, music = 0, 0
	}
	a.Audio.SetVolume(sound, music)
	a.Input.Swap = s.SwapKeys
	if a.Loop != nil && ebiten.IsFullscreen() != s.Fullscreen {
		ebiten.SetFullscreen(s.Fullscreen)
	}
}

func (a *App) store() {
	if err := a.Save.Write(); err != nil {
		log.Println("save:", err)
	}
}

// load reads a stage. A broken file is replaced by an empty field, that is
// better than a crash in the middle of a game.
func (a *App) load(n int) *level.Level {
	l, err := level.Load(a.levels, n)
	if err != nil {
		log.Println("stage:", err)
		l = level.New()
		l.Number, l.Name = n, fmt.Sprintf("stage %d", n)
	}
	return l
}

// show switches to another scene.
func (a *App) show(s engine.Scene) {
	a.Input.Forget()
	a.Audio.Engine("")
	a.Loop.Switch(s)
	p, ok := s.(*play)
	a.pad(ok, p)
}

// pad shows the on-screen buttons during a battle. Menus are tapped directly.
func (a *App) pad(on bool, p *play) {
	engine.ShowPad(on, on && len(p.crew) == 2, a.Save.Settings.Stick)
}

// World is the battle going on, nil in the menus.
func (a *App) World() *entities.World {
	if p, ok := a.Loop.Scene().(*play); ok && p.intro >= introTime {
		return p.world
	}
	return nil
}

// poll reads the controls once per step.
func (a *App) poll() {
	a.Input.Poll()
	a.Input.PollPointer(a.Loop)
}

func (a *App) canvas(f engine.Frame) *assets.Canvas { return assets.NewCanvas(a.Atlas, f) }
