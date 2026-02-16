package game

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"battlecity/internal/assets"
	"battlecity/internal/engine"
	"battlecity/internal/entities"
	"battlecity/internal/level"
	"battlecity/internal/save"
	"battlecity/internal/ui"
)

// brush is one entry of the palette.
type brush struct {
	tile   byte // 0 for the ones below
	spawn  bool
	player int
	icon   string
}

var brushes = []brush{
	{tile: level.Empty},
	{tile: level.Brick, icon: "tile/brick"},
	{tile: level.Steel, icon: "tile/steel"},
	{tile: level.Water, icon: "tile/water0"},
	{tile: level.Trees, icon: "tile/trees"},
	{tile: level.Ice, icon: "tile/ice"},
	{spawn: true, icon: "tank/basic/silver/20"},
	{player: 1, icon: "tank/p1/yellow/00"},
	{player: 2, icon: "tank/p1/green/00"},
}

// The palette is a column to the right of the field.
const (
	paletteX = 226.0
	paletteY = 16.0
	paletteH = 18.0
	sizeRow  = 9 // brush size, then the menu
	menuRow  = 10
)

const maxArmy = 40

// editor draws own stages. The cursor moves by half-tiles.
type editor struct {
	app   *App
	level *level.Level
	x, y  int
	brush int
	big   bool // paint whole tiles
	slot  int
	from  int // built-in stage to copy
	menu  *ui.Menu
	note  string
	fade  int // steps the note stays
	hold  int
	tick  int
	busy  bool // the finger that opened or closed a menu is still down
}

func (a *App) editor() {
	e := &editor{app: a, level: level.New(), brush: 1, big: true, from: 1, x: 12, y: 12}
	for i, l := range a.Save.Own {
		if l != nil {
			e.level, e.slot = clone(l), i
			break
		}
	}
	e.name()
	a.show(e)
}

func clone(l *level.Level) *level.Level {
	c := *l
	c.Tiles, c.Enemies = slices.Clone(l.Tiles), slices.Clone(l.Enemies)
	c.Spawns, c.Start = slices.Clone(l.Spawns), slices.Clone(l.Start)
	return &c
}

func (e *editor) name() { e.level.Number, e.level.Name = 0, fmt.Sprintf("own stage %d", e.slot+1) }

func (e *editor) say(format string, args ...any) { e.note, e.fade = fmt.Sprintf(format, args...), 150 }

func (e *editor) Update(float64) {
	e.app.poll()
	e.app.Audio.Music("")
	e.tick++
	e.fade = max(0, e.fade-1)
	in := e.app.Input
	if e.tick == 1 || e.menu != nil {
		e.busy = true
	}
	if e.menu != nil {
		if in.Pressed(engine.BtnBack) {
			e.menu = nil
			return
		}
		e.menu.Update(in)
		return
	}
	if in.Pressed(engine.BtnStart | engine.BtnBack) {
		e.open()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) || inpututil.IsKeyJustPressed(ebiten.KeyE) {
		e.brush = (e.brush + 1) % len(brushes)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		e.brush = (e.brush + len(brushes) - 1) % len(brushes)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyB) {
		e.big = !e.big
	}
	e.keys(in)
	e.point(in.Point)
}

// keys moves the cursor, faster if an arrow is held.
func (e *editor) keys(in *engine.Input) {
	step := e.step()
	if in.Held[0]&engine.BtnDirs == 0 {
		e.hold = 0
	} else {
		e.hold++
	}
	if e.hold == 1 || e.hold > 16 && e.hold%4 == 0 {
		for d, v := range [4]level.Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
			if in.Held[0].Has(1 << d) {
				e.x, e.y = e.x+v[0]*step, e.y+v[1]*step
			}
		}
	}
	e.x, e.y = max(0, min(level.Size-step, e.x)), max(0, min(level.Size-step, e.y))
	if in.Held[0].Has(engine.BtnFire) {
		e.paint()
	}
}

func (e *editor) step() int {
	if e.big || brushes[e.brush].tile == 0 {
		return 2
	}
	return 1
}

func (e *editor) point(p engine.Pointer) {
	if e.busy = e.busy && p.Down; e.busy {
		return
	}
	x, y := int(math.Floor((p.X-fieldX)/8)), int(math.Floor((p.Y-fieldY)/8))
	if x >= 0 && y >= 0 && x < level.Size && y < level.Size {
		if p.Down || p.Moved {
			s := e.step()
			e.x, e.y = min(level.Size-s, x/s*s), min(level.Size-s, y/s*s)
		}
		if p.Down {
			e.paint()
		}
		return
	}
	row := int(math.Floor((p.Y - paletteY) / paletteH))
	if !p.Clicked || p.X < paletteX-2 || row < 0 {
		return
	}
	switch {
	case row < len(brushes):
		e.brush = row
		e.app.Audio.Play("tick")
	case row == sizeRow:
		e.big = !e.big
		e.app.Audio.Play("tick")
	case row >= menuRow:
		e.open()
	}
}

func overlap(a, b level.Point) bool {
	return max(a[0]-b[0], b[0]-a[0]) < 2 && max(a[1]-b[1], b[1]-a[1]) < 2
}

// reserved are the tiles where walls would lock somebody in.
func (e *editor) reserved(p level.Point) bool {
	return slices.ContainsFunc(slices.Concat(e.level.Spawns, e.level.Start), func(o level.Point) bool { return overlap(o, p) })
}

func (e *editor) paint() {
	b, l, p := brushes[e.brush], e.level, level.Point{e.x, e.y}
	switch {
	case b.tile != 0:
		for y := e.y; y < e.y+e.step(); y++ {
			for x := e.x; x < e.x+e.step(); x++ {
				if l.At(x, y) != level.Base {
					e.put(x, y, b.tile)
				}
			}
		}
	case overlap(p, level.Eagle):
		e.say("THE BASE IS HERE")
	case b.spawn:
		if !e.app.Input.Pressed(engine.BtnFire) && !e.app.Input.Point.Clicked {
			return // one push, one change
		}
		if i := slices.Index(l.Spawns, p); i >= 0 {
			if len(l.Spawns) > 1 {
				l.Spawns = slices.Delete(l.Spawns, i, i+1)
			} else {
				e.say("ENEMIES NEED A PLACE")
			}
		} else if !e.reserved(p) {
			l.Spawns = append(l.Spawns, p)
			e.dig(p)
		}
	default:
		if l.Start[b.player-1] != p && !e.reserved(p) {
			l.Start[b.player-1] = p
			e.dig(p)
		}
	}
}

// put changes a cell unless a tank starts there and could not leave.
func (e *editor) put(x, y int, tile byte) {
	if tile == level.Steel || tile == level.Water {
		for _, p := range slices.Concat(e.level.Spawns, e.level.Start) {
			if x >= p[0] && x < p[0]+2 && y >= p[1] && y < p[1]+2 {
				e.say("A TANK STARTS HERE")
				return
			}
		}
	}
	e.level.Set(x, y, tile)
}

func (e *editor) dig(p level.Point) {
	for i := range 4 {
		e.level.Set(p[0]+i%2, p[1]+i/2, level.Empty)
	}
}

func (e *editor) open() {
	e.app.Audio.Play("select")
	close := func() { e.menu = nil }
	arrows := func(v *int, n int) func(int) { return func(d int) { *v = (*v + d + n) % n } }
	stage := e.from - 1
	e.menu = &ui.Menu{X: 72, Y: 50, Gap: 15, Beep: e.app.Audio.Play, Items: []ui.Item{
		{Label: "KEEP DRAWING", Pick: close},
		{Label: "TEST PLAY", Pick: e.test},
		{Label: "ENEMIES...", Pick: e.army},
		{Label: "SLOT ", Value: func() string {
			state := "EMPTY"
			if e.app.Save.Own[e.slot] != nil {
				state = "USED"
			}
			return fmt.Sprintf("< %d > %s", e.slot+1, state)
		}, Adjust: arrows(&e.slot, save.Slots)},
		{Label: "SAVE", Pick: func() {
			e.name()
			e.app.Save.Own[e.slot] = clone(e.level)
			e.app.store()
			e.say("SAVED TO SLOT %d", e.slot+1)
			close()
		}},
		{Label: "LOAD", Pick: func() {
			if l := e.app.Save.Own[e.slot]; l != nil {
				e.level = clone(l)
				e.say("LOADED SLOT %d", e.slot+1)
			} else {
				e.say("SLOT %d IS EMPTY", e.slot+1)
			}
			close()
		}},
		{Label: "COPY STAGE ", Value: func() string { return fmt.Sprintf("< %d >", stage+1) }, Adjust: func(d int) {
			stage = (stage + d + save.Stages) % save.Stages
			e.from = stage + 1
			e.level = clone(e.app.load(e.from))
			e.name()
		}},
		{Label: "EXPORT JSON", Pick: func() {
			e.name()
			b, err := e.level.Encode()
			where := ""
			if err == nil {
				where, err = save.Export(strings.ReplaceAll(e.level.Name, " ", "_")+".json", b)
			}
			if err != nil {
				log.Println("export:", err)
				e.say("COULD NOT WRITE THE FILE")
			} else {
				e.say("%s", where)
			}
			close()
		}},
		{Label: "CLEAR ALL", Pick: func() {
			e.level = level.New()
			e.name()
			close()
		}},
		{Label: "QUIT", Pick: e.app.title},
	}}
}

// army is a menu with the number of enemies of every type.
func (e *editor) army() {
	counts := map[string]int{}
	for _, k := range e.level.Enemies {
		counts[k]++
	}
	total := func() (n int) {
		for _, v := range counts {
			n += v
		}
		return n
	}
	var items []ui.Item
	for _, k := range level.Kinds {
		items = append(items, ui.Item{
			Label:  fmt.Sprintf("%-6s ", strings.ToUpper(k)),
			Value:  func() string { return fmt.Sprintf("< %2d >", counts[k]) },
			Adjust: func(d int) { counts[k] = max(0, min(counts[k]+d, counts[k]+maxArmy-total())) },
		})
	}
	items = append(items, ui.Item{Label: "DONE", Pick: func() {
		if total() == 0 {
			e.say("SOMEBODY HAS TO FIGHT")
			return
		}
		e.level.Enemies = e.level.Enemies[:0:0]
		for _, k := range level.Kinds {
			for range counts[k] {
				e.level.Enemies = append(e.level.Enemies, k)
			}
		}
		e.menu = nil
	}})
	e.menu = &ui.Menu{X: 72, Y: 66, Gap: 18, Beep: e.app.Audio.Play, Items: items}
}

// test plays the stage and comes back.
func (e *editor) test() {
	e.menu = nil
	e.name()
	if err := e.level.Check(); err != nil {
		log.Println("editor:", err)
		e.say("THIS STAGE CANNOT WORK")
		return
	}
	back := func() { e.app.show(e) }
	var again func()
	again = func() {
		p := e.app.start(e.level, []*entities.Crew{entities.NewCrew()})
		p.won, p.lost, p.restart, p.quit = back, back, again, back
	}
	again()
}

func (e *editor) Draw(f engine.Frame) {
	c := e.app.canvas(f)
	c.Fill(ui.Gray)
	c.Rect(fieldX, fieldY, entities.Side, entities.Side, ui.Black)
	field := c.At(fieldX, fieldY)
	entities.DrawLevel(field, e.level)
	for _, p := range e.level.Spawns {
		field.Sprite("tank/basic/silver/20", float64(p[0]*8), float64(p[1]*8))
	}
	for i, p := range e.level.Start {
		field.Sprite([2]string{"tank/p1/yellow/00", "tank/p1/green/00"}[i], float64(p[0]*8), float64(p[1]*8))
	}
	if e.tick/12%3 != 2 && e.menu == nil {
		s := float64(e.step() * 8)
		x, y := float64(e.x*8), float64(e.y*8)
		for _, r := range [4]engine.Rect{{X: x, Y: y, W: s, H: 1}, {X: x, Y: y + s - 1, W: s, H: 1}, {X: x, Y: y, W: 1, H: s}, {X: x + s - 1, Y: y, W: 1, H: s}} {
			field.Rect(r.X, r.Y, r.W, r.H, ui.White)
		}
	}
	e.drawPalette(c)
	if e.fade > 0 {
		c.TextTint(e.note, 16, 5, ui.Black)
	} else {
		c.TextTint(fmt.Sprintf("SLOT %d   ENEMIES %d", e.slot+1, len(e.level.Enemies)), 16, 5, ui.Black)
	}
	if e.menu != nil {
		ui.Box(c, 38, 36, 176, 168)
		e.menu.Draw(c, e.tick)
	}
}

func (e *editor) drawPalette(c *assets.Canvas) {
	for i, b := range brushes {
		y := paletteY + float64(i)*paletteH
		if i == e.brush {
			c.Rect(paletteX, y-1, 20, 18, ui.White)
		}
		c.Rect(paletteX+2, y, 16, 16, ui.Black)
		switch {
		case b.tile == 0:
			c.Sprite(b.icon, paletteX+2, y)
		case b.icon != "":
			for k := range 4 {
				c.Sprite(b.icon, paletteX+2+float64(k%2*8), y+float64(k/2*8))
			}
		}
	}
	size := "1X"
	if e.big {
		size = "2X"
	}
	c.TextTint(size, paletteX+3, paletteY+sizeRow*paletteH+5, ui.Black)
	c.TextTint("MENU", 224, paletteY+menuRow*paletteH+5, ui.Black)
}
