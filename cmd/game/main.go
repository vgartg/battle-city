// Command game runs Battle City in a window.
package main

import (
	"log"

	"battlecity/internal/engine"
)

func main() {
	if err := engine.Run(engine.NewLoop(nil), "Battle City"); err != nil {
		log.Fatal(err)
	}
}
