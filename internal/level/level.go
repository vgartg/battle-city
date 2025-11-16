// Package level reads stage files.
package level

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// Size is the width and the height of a stage in half-tiles of 8 pixels.
const Size = 26

// Letters used in the grid.
const (
	Empty = '.'
	Brick = '#'
	Steel = '@'
	Water = '~'
	Trees = '%'
	Ice   = '-'
	Base  = 'E'
)

// Names are the words for the letters.
var Names = map[byte]string{Brick: "brick", Steel: "steel", Water: "water", Trees: "trees", Ice: "ice"}

// Kinds are the enemies a stage can order.
var Kinds = []string{"basic", "fast", "power", "armor", "boss"}

// Point is a column and a row on the 8 pixel grid.
type Point [2]int

// Eagle is where the base stands, always.
var Eagle = Point{12, 24}

// Level is one stage.
type Level struct {
	Number  int      `json:"number"`
	Name    string   `json:"name"`
	Terrain []string `json:"terrain"`
	// Tiles is a Size x Size grid, one letter per 8x8 cell.
	Tiles []string `json:"tiles"`
	// Enemies come in this order.
	Enemies []string `json:"enemies"`
	// Spawns are top left corners of the places where enemies appear.
	Spawns []Point `json:"spawns"`
	Start  []Point `json:"player_start"`
}

// New returns an empty stage with a walled base.
func New() *Level {
	l := &Level{
		Name:   "new stage",
		Spawns: []Point{{12, 0}, {24, 0}, {0, 0}},
		Start:  []Point{{8, 24}, {16, 24}},
	}
	for range Size {
		l.Tiles = append(l.Tiles, strings.Repeat(".", Size))
	}
	for _, p := range Fence {
		l.Set(p[0], p[1], Brick)
	}
	for i := range 4 {
		l.Set(Eagle[0]+i%2, Eagle[1]+i/2, Base)
	}
	for range 20 {
		l.Enemies = append(l.Enemies, "basic")
	}
	return l
}

// Fence is the wall around the base.
var Fence = []Point{{11, 25}, {11, 24}, {11, 23}, {12, 23}, {13, 23}, {14, 23}, {14, 24}, {14, 25}}

// At returns the letter in a cell.
func (l *Level) At(x, y int) byte { return l.Tiles[y][x] }

// Set replaces the letter in a cell.
func (l *Level) Set(x, y int, c byte) {
	row := []byte(l.Tiles[y])
	row[x] = c
	l.Tiles[y] = string(row)
}

// Parse reads and checks a JSON stage.
func Parse(b []byte) (*Level, error) {
	l := &Level{}
	if err := json.Unmarshal(b, l); err != nil {
		return nil, err
	}
	return l, l.Check()
}

// Load reads stage n from a directory.
func Load(dir fs.FS, n int) (*Level, error) {
	name := fmt.Sprintf("level_%02d.json", n)
	b, err := fs.ReadFile(dir, name)
	if err != nil {
		return nil, err
	}
	l, err := Parse(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return l, nil
}

// Check finds mistakes that would make a stage unplayable.
func (l *Level) Check() error {
	if len(l.Tiles) != Size {
		return fmt.Errorf("%d rows, want %d", len(l.Tiles), Size)
	}
	for y, row := range l.Tiles {
		if len(row) != Size {
			return fmt.Errorf("row %d is %d cells long, want %d", y, len(row), Size)
		}
		for x := range row {
			base := x-Eagle[0] >= 0 && x-Eagle[0] < 2 && y >= Eagle[1]
			if base != (row[x] == Base) {
				return fmt.Errorf("the base must be at %v and only there, see cell %d,%d", Eagle, x, y)
			}
			if !base && row[x] != Empty && Names[row[x]] == "" {
				return fmt.Errorf("unknown tile %q at %d,%d", row[x], x, y)
			}
		}
	}
	if len(l.Enemies) == 0 {
		return fmt.Errorf("no enemies")
	}
	for _, e := range l.Enemies {
		if !slices.Contains(Kinds, e) {
			return fmt.Errorf("unknown enemy %q", e)
		}
	}
	if len(l.Spawns) == 0 || len(l.Start) != 2 {
		return fmt.Errorf("need enemy spawns and two player starts")
	}
	for _, p := range slices.Concat(l.Spawns, l.Start) {
		for i := range 4 {
			x, y := p[0]+i%2, p[1]+i/2
			if x < 0 || y < 0 || x >= Size || y >= Size {
				return fmt.Errorf("start %v is off the map", p)
			}
			if c := l.At(x, y); c == Steel || c == Water || c == Base {
				return fmt.Errorf("start %v is blocked", p)
			}
		}
	}
	return nil
}

// Encode writes the stage the way it is kept in the repository.
func (l *Level) Encode() ([]byte, error) {
	l.Terrain = []string{}
	all := strings.Join(l.Tiles, "")
	for _, c := range []byte{Brick, Steel, Water, Trees, Ice} {
		if strings.IndexByte(all, c) >= 0 {
			l.Terrain = append(l.Terrain, Names[c])
		}
	}
	b, err := json.MarshalIndent(l, "", "  ")
	return append(b, '\n'), err
}
