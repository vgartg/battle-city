// Command game runs Battle City in a window.
package main

import (
	"flag"
	"log"

	"battlecity/internal/engine"
	"battlecity/internal/game"
	"battlecity/internal/save"
)

func main() {
	var o game.Options
	flag.StringVar(&o.Levels, "levels", "", "read stages from this directory instead of the built-in ones")
	flag.IntVar(&o.Start, "start", 0, "start at this stage")
	flag.BoolVar(&o.Mute, "mute", false, "run without sound")
	flag.Parse()
	o.Save = save.DefaultPath()

	app, err := game.New(o)
	if err != nil {
		log.Fatal(err)
	}
	if err := engine.Run(app.Loop, "Battle City"); err != nil {
		log.Fatal(err)
	}
}
