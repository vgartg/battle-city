//go:build js

// Command wasm is the browser version. The page passes the stage to start at
// as the only argument, see web/index.html.
package main

import (
	"log"
	"os"
	"strconv"

	"battlecity/internal/engine"
	"battlecity/internal/game"
	"battlecity/internal/save"
)

func main() {
	o := game.Options{Save: save.DefaultPath()}
	if len(os.Args) > 1 {
		o.Start, _ = strconv.Atoi(os.Args[1])
	}
	app, err := game.New(o)
	if err != nil {
		log.Fatal(err)
	}
	if err := engine.Run(app.Loop, "Battle City"); err != nil {
		log.Fatal(err)
	}
}
