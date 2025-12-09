// Package save keeps progress, records and settings in a JSON file.
package save

import (
	"encoding/json"
	"errors"
	"io/fs"
	"sort"
	"time"

	"battlecity/internal/level"
)

// Stages is the length of the campaign, Slots the number of own stages.
const (
	Stages = 50
	Slots  = 5
)

const maxRecords = 10

// Record is one survival run.
type Record struct {
	Wave  int    `json:"wave"`
	Score int    `json:"score"`
	Date  string `json:"date"`
}

// Settings are the player's preferences.
type Settings struct {
	Sound      int  `json:"sound"` // 0..10
	Music      int  `json:"music"` // 0..10
	Mute       bool `json:"mute"`
	Stick      int  `json:"stick"` // how little the thumb has to move, 1..5
	SwapKeys   bool `json:"swap_keys"`
	Fullscreen bool `json:"fullscreen"`
}

// Data is everything that survives between launches.
type Data struct {
	Unlocked int                 `json:"unlocked"` // the last open stage
	Best     int                 `json:"best_score"`
	Finished bool                `json:"finished"`
	Survival []Record            `json:"survival"`
	Own      [Slots]*level.Level `json:"own_stages"`
	Settings Settings            `json:"settings"`

	path string
}

// New returns the state of a fresh install.
func New() *Data {
	return &Data{Unlocked: 1, Best: 20000, Survival: []Record{}, Settings: Settings{Sound: 7, Music: 4, Stick: 3}}
}

// Load reads a save. A missing file is not an error, a broken one is put aside
// so that it is never overwritten.
func Load(path string) (*Data, error) {
	d := New()
	d.path = path
	b, err := read(path)
	if errors.Is(err, fs.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	if err := json.Unmarshal(b, d); err != nil {
		fresh := New()
		fresh.path = path
		return fresh, errors.Join(err, putAside(path))
	}
	d.Unlocked = max(1, min(d.Unlocked, Stages))
	d.Settings.Stick = max(1, min(d.Settings.Stick, 5))
	for i, l := range d.Own {
		if l != nil && l.Check() != nil {
			d.Own[i] = nil
		}
	}
	return d, nil
}

// Write stores the data. Without a path nothing is kept.
func (d *Data) Write() error {
	if d.path == "" {
		return nil
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return write(d.path, append(b, '\n'))
}

// Unlock opens a stage and everything before it.
func (d *Data) Unlock(n int) { d.Unlocked = max(d.Unlocked, min(n, Stages)) }

// AddRecord puts a survival run on the board and returns its place counted
// from 1, or 0 if it did not make it.
func (d *Data) AddRecord(wave, score int, when time.Time) int {
	r := Record{wave, score, when.Format("2006-01-02")}
	at := sort.Search(len(d.Survival), func(i int) bool { return d.Survival[i].Score < score })
	d.Survival = append(d.Survival, Record{})
	copy(d.Survival[at+1:], d.Survival[at:])
	d.Survival[at] = r
	if len(d.Survival) > maxRecords {
		d.Survival = d.Survival[:maxRecords]
	}
	if at >= maxRecords {
		return 0
	}
	return at + 1
}
