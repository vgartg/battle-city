// Command shots plays a script and saves pictures of the screen.
//
//	go run ./tools/shots -out docs/screenshots -script "w200 shot:title"
//
// Words of the script: u r d l f s b press a button (up right down left fire
// start back), wN waits N steps, cX,Y clicks, bot:N lets the bot play for N
// steps, shot:name saves a picture.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"battlecity/internal/bot"
	"battlecity/internal/engine"
	"battlecity/internal/game"
)

type camera struct {
	app   *game.App
	words []string
	out   string
	w, h  int
	held  [2]engine.Buttons
	bots  [2]*bot.Bot
	name  string // picture to take in the next Draw
}

func (c *camera) step(held engine.Buttons) {
	c.held = [2]engine.Buttons{held}
	_ = c.app.Loop.Step()
	c.app.Input.Point.Clicked = false
	c.held = [2]engine.Buttons{}
}

func (c *camera) Update() error {
	for c.name == "" {
		if len(c.words) == 0 {
			return ebiten.Termination
		}
		word := c.words[0]
		c.words = c.words[1:]
		if err := c.do(word); err != nil {
			return fmt.Errorf("%s: %w", word, err)
		}
	}
	return nil
}

func (c *camera) do(word string) error {
	if i := strings.Index("urdlfsb", word); i >= 0 {
		c.step(1 << i)
		c.step(0)
		return nil
	}
	if name, ok := strings.CutPrefix(word, "shot:"); ok {
		c.name = name
		return nil
	}
	if s, ok := strings.CutPrefix(word, "bot:"); ok {
		n, err := strconv.Atoi(s)
		for range n {
			c.held = [2]engine.Buttons{}
			if w := c.app.World(); w != nil {
				for i := range w.Players {
					c.held[i] = c.bots[i].Next(w)
				}
			}
			_ = c.app.Loop.Step()
		}
		c.held = [2]engine.Buttons{}
		return err
	}
	var x, y float64
	if _, err := fmt.Sscanf(word, "c%f,%f", &x, &y); err == nil {
		c.app.Input.Point = engine.Pointer{X: x, Y: y, Down: true, Clicked: true, Moved: true}
		c.step(0)
		c.app.Input.Point.Down = false
		return nil
	}
	n, err := strconv.Atoi(strings.TrimPrefix(word, "w"))
	for range n {
		c.step(0)
	}
	return err
}

func (c *camera) Draw(screen *ebiten.Image) {
	if c.name == "" {
		return
	}
	c.app.Loop.Draw(screen)
	img := image.NewRGBA(screen.Bounds())
	screen.ReadPixels(img.Pix)
	f, err := os.Create(filepath.Join(c.out, c.name+".png"))
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	f.Close()
	c.name = ""
}

func (c *camera) Layout(int, int) (int, int) { return c.app.Loop.LayoutPixels(c.w, c.h) }

func main() {
	out := flag.String("out", ".", "directory for the pictures")
	size := flag.String("size", "1024x960", "size of the pictures")
	script := flag.String("script", "", "what to do")
	seed := flag.Uint64("seed", 1, "the same seed plays the same game")
	file := flag.String("save", "", "save file to start with")
	start := flag.Int("start", 0, "stage to start at")
	flag.Parse()

	c := &camera{words: strings.Fields(*script), out: *out, bots: [2]*bot.Bot{{Reach: 200}, {Player: 1, Reach: 300}}}
	if _, err := fmt.Sscanf(*size, "%dx%d", &c.w, &c.h); err != nil {
		log.Fatal(err)
	}
	var err error
	c.app, err = game.New(game.Options{Mute: true, Save: *file, Start: *start, Seed: *seed})
	if err != nil {
		log.Fatal(err)
	}
	c.app.Input.Source = func() [2]engine.Buttons { return c.held }
	ebiten.SetWindowSize(320, 240)
	ebiten.SetTPS(ebiten.SyncWithFPS)
	if err := ebiten.RunGameWithOptions(c, &ebiten.RunGameOptions{InitUnfocused: true}); err != nil {
		log.Fatal(err)
	}
}
