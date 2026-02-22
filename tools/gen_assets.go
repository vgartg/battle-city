// Command tools renders every sprite sheet and sound effect used by the game.
//
//	go run ./tools
//
// Tanks and icons are plain text in tools/art, one letter per colour. Tiles,
// explosions and the logo are drawn by code.
package main

import (
	"bufio"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"battlecity/internal/audio/synth"
)

//go:embed art/*.txt
var art embed.FS

const outDir = "assets"

func hex(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

// nes maps letters to the colours of the console.
var nes = map[byte]color.RGBA{
	'K': hex(0x000000), 'W': hex(0xFCFCFC), 'L': hex(0xBCBCBC), 'D': hex(0x747474),
	'U': hex(0x4240FF), 'C': hex(0xA4E4FC), 'R': hex(0xD82800), 'r': hex(0x7F0000),
	'P': hex(0xFC9838), 'O': hex(0xE79C21), 'Y': hex(0xFCE0A8), 'H': hex(0x6B6B00),
	'G': hex(0x008C31), 'g': hex(0xB5F7CE), 'd': hex(0x005200), 'l': hex(0x8CD600),
	'B': hex(0x9C4A00), 'b': hex(0x6B0800), 'T': hex(0x005A5A), 't': hex(0x18A0A0),
	'M': hex(0xB53121), 'm': hex(0x5A007B), 'n': hex(0xF0B8F8),
}

// pic is a sprite made of palette letters, '.' being transparent.
type pic struct {
	w, h int
	p    []byte
}

func newPic(w, h int) *pic {
	p := &pic{w, h, make([]byte, w*h)}
	for i := range p.p {
		p.p[i] = '.'
	}
	return p
}

func (p *pic) at(x, y int) byte {
	if x < 0 || y < 0 || x >= p.w || y >= p.h {
		return '.'
	}
	return p.p[y*p.w+x]
}

func (p *pic) set(x, y int, c byte) {
	if x >= 0 && y >= 0 && x < p.w && y < p.h {
		p.p[y*p.w+x] = c
	}
}

func (p *pic) blit(o *pic, dx, dy int) {
	for y := 0; y < o.h; y++ {
		for x := 0; x < o.w; x++ {
			if c := o.at(x, y); c != '.' {
				p.set(dx+x, dy+y, c)
			}
		}
	}
}

func (p *pic) remap(f func(x, y int) byte) *pic {
	n := newPic(p.w, p.h)
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			n.set(x, y, f(x, y))
		}
	}
	return n
}

// recolor swaps letters: "1O2H" turns 1 into O and 2 into H.
func (p *pic) recolor(spec string) *pic {
	return p.remap(func(x, y int) byte {
		c := p.at(x, y)
		for i := 0; i < len(spec); i += 2 {
			if spec[i] == c {
				return spec[i+1]
			}
		}
		return c
	})
}

// turn rotates a square sprite clockwise.
func (p *pic) turn() *pic {
	return p.remap(func(x, y int) byte { return p.at(y, p.w-1-x) })
}

type book map[string]*pic

// parse reads one art file. "@name [mirror]" starts a sprite, an empty line
// ends it.
func (b book) parse(file string) {
	f, err := art.Open("art/" + file)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	var name string
	var rows []string
	mirror := false
	flush := func() {
		if name == "" {
			return
		}
		w := len(rows[0])
		p := newPic(w, len(rows))
		if mirror {
			p = newPic(w*2, len(rows))
		}
		for y, r := range rows {
			if len(r) != w {
				log.Fatalf("%s: row %q is not %d wide", name, r, w)
			}
			for x := range r {
				p.set(x, y, r[x])
				if mirror {
					p.set(w*2-1-x, y, r[x])
				}
			}
		}
		b[name] = p
		name, rows = "", nil
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		ln := strings.TrimSpace(sc.Text())
		switch {
		case ln == "" || ln[0] == '#':
			flush()
		case ln[0] == '@':
			flush()
			name, _, mirror = strings.Cut(ln[1:], " ")
		default:
			rows = append(rows, ln)
		}
	}
	flush()
}

// ---- tanks ----

// skins are main, shadow and light for every paint job.
var skins = map[string]string{
	"yellow": "1O2H3Y",
	"green":  "1G2d3g",
	"silver": "1L2T3W",
	"red":    "1M2m3n",
	"teal":   "1t2T3g",
	"blue":   "1U2T3C",
	"brown":  "1B2b3P",
	"boss":   "1R2r3P",
}

func (b book) tanks() {
	b.parse("tanks.txt")
	paint := map[string][]string{
		"p1": {"yellow", "green"}, "p2": {"yellow", "green"}, "p3": {"yellow", "green"}, "p4": {"yellow", "green"},
		"basic": {"silver", "red"}, "fast": {"silver", "red"}, "power": {"silver", "red"},
		"armor": {"silver", "red", "brown", "blue", "teal"}, "boss": {"boss", "silver"},
	}
	for kind, colours := range paint {
		art := b[kind]
		delete(b, kind)
		for step := range 2 {
			p := art.remap(func(x, y int) byte {
				c := art.at(x, y)
				if c != 'T' {
					return c
				}
				// Every other row is dark, the outer edge catches the light.
				switch {
				case (y+step)%2 == 0:
					return '2'
				case art.at(x-1, y) != 'T':
					return '3'
				}
				return '1'
			})
			for dir := range 4 {
				for _, s := range colours {
					b[fmt.Sprintf("tank/%s/%s/%d%d", kind, s, dir, step)] = p.recolor(skins[s])
				}
				p = p.turn()
			}
		}
	}
}

// ---- field ----

func (b book) tiles() {
	// Bricks are cut in 4x4 pieces, one of four by its place in the wall.
	wall := newPic(8, 8)
	for y := range 8 {
		for x := range 8 {
			c := byte('B')
			joint := 3
			if y >= 4 {
				joint = 7
			}
			if y%4 == 3 || x == joint {
				c = 'D'
			} else if y%4 == 2 || x == (joint+7)%8 {
				c = 'b'
			}
			wall.set(x, y, c)
		}
	}
	for i := range 4 {
		b[fmt.Sprintf("tile/brick%d", i)] = newPic(4, 4).remap(func(x, y int) byte { return wall.at(x+i%2*4, y+i/2*4) })
	}
	b["tile/brick"] = wall
	b["tile/steel"] = newPic(8, 8).remap(func(x, y int) byte {
		switch {
		case x >= 2 && x < 6 && y >= 2 && y < 6:
			return 'W'
		case x+y > 7 || x == 7 || y == 7:
			return 'D'
		}
		return 'L'
	})
	waves := []string{"UUUUUUUU", "UUUgUUUU", "UUgUgUUU", "UUUUUUUU", "UUUUUUUU", "UUUUUUUg", "gUUUUUgU", "UUUUUUUU"}
	for f := range 2 {
		b[fmt.Sprintf("tile/water%d", f)] = newPic(8, 8).remap(func(x, y int) byte { return waves[(y+f*2)%8][(x+f*3)%8] })
	}
	leaves := []string{".ldl.dd.", "ldllddld", "dlldldll", "dddlllld", ".dlldldd", "ldldddll", "lldlldld", ".ddl.ld."}
	b["tile/trees"] = newPic(8, 8).remap(func(x, y int) byte { return leaves[y][x] })
	b["tile/ice"] = newPic(8, 8).remap(func(x, y int) byte {
		switch (x + y) % 8 {
		case 0:
			return 'W'
		case 1, 4:
			return 'C'
		}
		return 'L'
	})
}

// burst draws a jagged star, the pieces are uneven but always the same.
func burst(size int, r float64, seed int) *pic {
	p := newPic(size, size)
	mid := float64(size-1) / 2
	for y := range size {
		for x := range size {
			dx, dy := float64(x)-mid, float64(y)-mid
			a := math.Atan2(dy, dx)
			spike := 0.72 + 0.28*math.Cos(a*7+float64(seed)) + 0.16*math.Sin(a*11+float64(seed*2))
			d := math.Hypot(dx, dy) / (r * spike)
			switch {
			case d < 0.45:
				p.set(x, y, 'W')
			case d < 0.75:
				p.set(x, y, 'n')
			case d < 1:
				p.set(x, y, 'M')
			}
		}
	}
	return p
}

func (b book) effects() {
	b["fx/boom0"] = burst(16, 5, 1)
	b["fx/boom1"] = burst(16, 8, 2)
	b["fx/boom2"] = burst(16, 9.5, 5)
	b["fx/boom3"] = burst(32, 14, 3)
	b["fx/boom4"] = burst(32, 18, 7)
	for f := range 4 {
		r := float64(2 + f*2)
		b[fmt.Sprintf("fx/spawn%d", f)] = newPic(16, 16).remap(func(x, y int) byte {
			dx, dy := math.Abs(float64(x)-7.5), math.Abs(float64(y)-7.5)
			switch v := math.Sqrt(dx) + math.Sqrt(dy) - 0.7; {
			case v < math.Sqrt(r)*0.62:
				return 'W'
			case v < math.Sqrt(r):
				return 'L'
			}
			return '.'
		})
	}
	for f := range 2 {
		b[fmt.Sprintf("fx/shield%d", f)] = newPic(16, 16).remap(func(x, y int) byte {
			edge := min(x, y, 15-x, 15-y)
			corner := min(x, 15-x)+min(y, 15-y) < 3
			if (edge == 0 && !corner || edge == 1 && min(x, 15-x)+min(y, 15-y) < 4) && (x+y+f*2)%4 < 2 {
				return 'W'
			}
			return '.'
		})
	}
	for name, p := range b {
		if strings.HasPrefix(name, "pow/") {
			card := newPic(16, 15)
			for y := range 15 {
				for x := range 16 {
					switch edge := min(x, y, 15-x, 14-y); {
					case edge == 0 && (x == 0 || x == 15) && (y == 0 || y == 14):
					case edge == 0:
						card.set(x, y, 'L')
					case p.at(x, y) != '.':
						card.set(x, y, p.at(x, y))
					default:
						card.set(x, y, 'T')
					}
				}
			}
			b[name] = card
		}
	}
}

// ---- font ----

const glyphs = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-!?.,:'x*()/+<>%=_#"

// Classic 5x7 columns, lowest bit on top.
var glyphCols = strings.Fields(`
7C1211127C 7F49494936 3E41414122 7F4141413E 7F49494941 7F09090901 3E41415173 7F0808087F
00417F4100 204041403F 7F08142241 7F40404040 7F020C027F 7F0408107F 3E4141413E 7F09090906
3E4151215E 7F09192946 2649494932 01017F0101 3F4040403F 1F2040201F 3F4038403F 6314081463
0304780403 6151494543
3E4141413E 00427F4000 4261514946 2141454B31 1814127F10 2745454539 3C4A494930 0171090503
3649494936 064949291E
0808080808 00005F0000 0201590906 0060600000 0050300000 0036360000 0004030000 0028102800
2A1C7F1C2A 001C224100 0041221C00 2010080402 08083E0808 0814224100 0041221408 2313086462
1414141414 4040404040 147F147F14`)

// Letters that turn to mush when the narrow columns are doubled.
var wideGlyphs = map[byte][]string{
	'M': {"WW...WW", "WWW.WWW", "WWWWWWW", "WWWWWWW", "WW.W.WW", "WW...WW", "WW...WW"},
	'N': {"WW...WW", "WWW..WW", "WWWW.WW", "WWWWWWW", "WW.WWWW", "WW..WWW", "WW...WW"},
	'W': {"WW...WW", "WW...WW", "WW.W.WW", "WWWWWWW", "WWWWWWW", "WWW.WWW", "WW...WW"},
}

func glyph(i int) *pic {
	p := newPic(8, 8)
	if rows, ok := wideGlyphs[glyphs[i]]; ok {
		for y, r := range rows {
			for x := range r {
				p.set(x, y, r[x])
			}
		}
		return p
	}
	for x := 0; x < 5; x++ {
		var v int
		fmt.Sscanf(glyphCols[i][x*2:x*2+2], "%x", &v)
		for y := 0; y < 7; y++ {
			if v>>y&1 == 1 {
				p.set(x+1, y, 'W')
				p.set(x+2, y, 'W')
			}
		}
	}
	return p
}

func (b book) font() {
	// Tiny digits for the points over a wreck, three bits a row.
	rows := map[byte]string{
		'0': "75557", '1': "26227", '2': "71747", '3': "71717", '4': "55711",
		'5': "74717", '6': "74757", '7': "71122", '8': "75757", '9': "75717",
	}
	for d, r := range rows {
		p := newPic(3, 5)
		for i := range 15 {
			if (r[i/3]-'0')>>(2-i%3)&1 == 1 {
				p.set(i%3, i/3, 'W')
			}
		}
		b["mini/"+string(d)] = p
	}
	for i := range glyphs {
		b["font/"+string(glyphs[i])] = glyph(i)
	}
}

// logo spells the name out of bricks.
func (b book) logo() {
	// Bigger letters, also for game over and the like.
	for _, r := range "BATLECIYGMOVR" {
		g := glyph(strings.IndexRune(glyphs, r))
		b["big/"+string(r)] = newPic(32, 32).remap(func(x, y int) byte {
			if g.at(x/4, y/4) == '.' {
				return '.'
			}
			return b[fmt.Sprintf("tile/brick%d", x/4%2+y/4%2*2)].at(x%4, y%4)
		})
	}
	p := newPic(192, 72)
	word := func(s string, x0, y0 int) {
		for i, r := range s {
			p.blit(b["big/"+string(r)], x0+i*32, y0)
		}
	}
	word("BATTLE", 0, 0)
	word("CITY", 32, 40)
	b["ui/logo"] = p
}

// ---- packing ----

// frame says where a sprite lives.
type frame struct {
	Sheet string `json:"s"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	W     int    `json:"w"`
	H     int    `json:"h"`
}

func sheetOf(name string) string {
	switch p, _, _ := strings.Cut(name, "/"); p {
	case "tank", "tile", "font":
		return p + "s"
	}
	return "items"
}

func (b book) write() error {
	names := make([]string, 0, len(b))
	for n := range b {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if h, k := b[names[i]].h, b[names[j]].h; h != k {
			return h > k
		}
		return names[i] < names[j]
	})
	const width = 256
	type cur struct{ x, y, row int }
	pos := map[string]*cur{}
	atlas := map[string]frame{}
	for _, n := range names {
		p, s := b[n], sheetOf(n)
		c := pos[s]
		if c == nil {
			c = &cur{}
			pos[s] = c
		}
		if c.x+p.w > width {
			c.x, c.y, c.row = 0, c.y+c.row, 0
		}
		atlas[n] = frame{s, c.x, c.y, p.w, p.h}
		c.x += p.w + 1
		c.row = max(c.row, p.h+1)
	}
	for s, c := range pos {
		img := image.NewRGBA(image.Rect(0, 0, width, c.y+c.row))
		for n, f := range atlas {
			if f.Sheet != s {
				continue
			}
			for y := 0; y < f.H; y++ {
				for x := 0; x < f.W; x++ {
					if c := b[n].at(x, y); c != '.' {
						img.SetRGBA(f.X+x, f.Y+y, nes[c])
					}
				}
			}
		}
		if err := writeFile(s+".png", func(f *os.File) error { return png.Encode(f, img) }); err != nil {
			return err
		}
	}
	fmt.Printf("%d sprites in %d sheets\n", len(atlas), len(pos))
	return writeFile("atlas.json", func(f *os.File) error { return json.NewEncoder(f).Encode(atlas) })
}

func writeFile(name string, fn func(*os.File) error) error {
	f, err := os.Create(filepath.Join(outDir, name))
	if err != nil {
		return err
	}
	if err := fn(f); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func main() {
	b := book{}
	b.tanks()
	b.parse("items.txt")
	b.tiles()
	b.effects()
	b.font()
	b.logo()
	if err := b.write(); err != nil {
		log.Fatal(err)
	}
	if err := b.icon("web/icon.png"); err != nil {
		log.Fatal(err)
	}
	if err := sounds(); err != nil {
		log.Fatal(err)
	}
}

// icon is the tank from the title for the browser tab.
func (b book) icon(path string) error {
	const zoom = 4
	img := image.NewRGBA(image.Rect(0, 0, 16*zoom, 16*zoom))
	for y := range 16 * zoom {
		for x := range 16 * zoom {
			if c := b["tank/p1/yellow/00"].at(x/zoom, y/zoom); c != '.' {
				img.SetRGBA(x, y, nes[c])
			}
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		return err
	}
	return f.Close()
}

// sounds writes the effects as WAV files. Music is rendered at start-up, it
// would take megabytes otherwise.
func sounds() error {
	if err := os.MkdirAll(filepath.Join(outDir, "sfx"), 0o755); err != nil {
		return err
	}
	all := synth.SFX()
	for name, buf := range all {
		err := writeFile("sfx/"+name+".wav", func(f *os.File) error {
			_, err := f.Write(synth.WAV(buf))
			return err
		})
		if err != nil {
			return err
		}
	}
	fmt.Printf("%d sounds\n", len(all))
	return nil
}
