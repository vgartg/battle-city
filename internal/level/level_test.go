package level_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"testing"

	"battlecity/internal/level"
	"battlecity/levels"
)

func TestStages(t *testing.T) {
	files, _ := fs.Glob(levels.FS, "level_*.json")
	if len(files) != 50 {
		t.Errorf("%d stages, want 50", len(files))
	}
	for i := range files {
		l, err := level.Load(levels.FS, i+1)
		if err != nil {
			t.Error(err)
			continue
		}
		if l.Number != i+1 {
			t.Errorf("%s: number %d", files[i], l.Number)
		}
	}
}

func TestCheckFindsMistakes(t *testing.T) {
	for name, spoil := range map[string]func(l *level.Level){
		"no base":       func(l *level.Level) { l.Set(12, 24, level.Empty) },
		"second base":   func(l *level.Level) { l.Set(0, 5, level.Base) },
		"odd tile":      func(l *level.Level) { l.Set(3, 3, '?') },
		"walled spawn":  func(l *level.Level) { l.Set(0, 0, level.Steel) },
		"short map":     func(l *level.Level) { l.Tiles = l.Tiles[1:] },
		"nobody to hit": func(l *level.Level) { l.Enemies = nil },
	} {
		l := level.New()
		spoil(l)
		if l.Check() == nil {
			t.Errorf("%s: passed the check", name)
		}
	}
	if err := level.New().Check(); err != nil {
		t.Errorf("empty stage: %v", err)
	}
}

// The JSON is made from the drawings, somebody may forget to run levelc.
func TestDrawingsMatch(t *testing.T) {
	for n := 1; n <= 50; n++ {
		raw, err := os.ReadFile(fmt.Sprintf("../../levels/ascii/level_%02d.txt", n))
		if err != nil {
			t.Fatal(err)
		}
		drawn, err := level.ParseText(string(raw))
		if err != nil {
			t.Errorf("stage %d: %v", n, err)
			continue
		}
		want, _ := drawn.Encode()
		got, _ := fs.ReadFile(levels.FS, fmt.Sprintf("level_%02d.json", n))
		if !bytes.Equal(got, want) {
			t.Errorf("stage %d: run go run ./tools/levelc", n)
		}
	}
}
