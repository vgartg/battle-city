// Command levelc turns the drawings from levels/ascii into the JSON the game
// loads.
//
//	go run ./tools/levelc
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"battlecity/internal/level"
)

func main() {
	files, err := filepath.Glob("levels/ascii/level_*.txt")
	if err != nil || len(files) == 0 {
		log.Fatal("run it from the root of the repository")
	}
	for _, f := range files {
		if err := convert(f); err != nil {
			log.Fatalf("%s: %v", f, err)
		}
	}
	fmt.Println(len(files), "stages")
}

func convert(file string) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	l, err := level.ParseText(string(raw))
	if err != nil {
		return err
	}
	b, err := l.Encode()
	if err != nil {
		return err
	}
	name := strings.TrimSuffix(filepath.Base(file), ".txt") + ".json"
	return os.WriteFile(filepath.Join("levels", name), b, 0o644)
}
