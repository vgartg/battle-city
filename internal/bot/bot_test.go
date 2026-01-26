package bot

import (
	"io/fs"
	"testing"

	"battlecity/internal/engine"
	"battlecity/internal/entities"
	"battlecity/internal/level"
	"battlecity/levels"
)

// play runs a stage and reports how it ended.
func play(t *testing.T, l *level.Level, seed uint64) (won bool, w *entities.World) {
	t.Helper()
	crew := entities.NewCrew()
	crew.Lives, crew.Stars = 30, 3 // the bot is not that good
	w = entities.NewWorld(l, []*entities.Crew{crew}, seed)
	b := &Bot{Reach: []float64{120, 90, 160, 300}[seed%4]}
	for range 60 * 60 * 15 {
		w.Update([2]engine.Buttons{b.Next(w)})
		if w.Over() {
			return false, w
		}
		if w.Clear() {
			return true, w
		}
	}
	return false, w
}

func TestStagesCanBeWon(t *testing.T) {
	files, _ := fs.Glob(levels.FS, "level_*.json")
	for i := range files {
		t.Run(files[i], func(t *testing.T) {
			t.Parallel()
			l, err := level.Load(levels.FS, i+1)
			if err != nil {
				t.Fatal(err)
			}
			for seed := range uint64(40) {
				won, w := play(t, l, seed)
				if won {
					t.Logf("try %d: %d s", seed+1, w.Tick/60)
					return
				}
				if !w.Over() {
					t.Logf("try %d: ran out of time, %d enemies left", seed+1, len(w.Queue)+len(w.Enemies))
				}
			}
			t.Error("never won")
		})
	}
}
