// Command game runs Battle City in a window.
package main

import (
	"log"

	"battlecity/internal/engine"
	"battlecity/internal/game"
)

func main() {
	app, err := game.New()
	if err != nil {
		log.Fatal(err)
	}
	if err := engine.Run(app.Loop, "Battle City"); err != nil {
		log.Fatal(err)
	}
}
