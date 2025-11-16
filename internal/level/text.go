package level

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseText reads a drawing: a few "key: value" lines, then the grid.
//
//	number: 1
//	name: stage 1
//	enemies: 18 basic, 2 fast
func ParseText(s string) (*Level, error) {
	l := New()
	l.Tiles, l.Enemies = nil, nil
	for _, ln := range strings.Split(s, "\n") {
		ln = strings.TrimSpace(ln)
		key, val, ok := strings.Cut(ln, ": ")
		if !ok {
			if ln != "" {
				l.Tiles = append(l.Tiles, ln)
			}
			continue
		}
		var err error
		switch key {
		case "number":
			l.Number, err = strconv.Atoi(val)
		case "name":
			l.Name = val
		case "enemies":
			for _, group := range strings.Split(val, ",") {
				var n int
				var kind string
				if _, err := fmt.Sscan(group, &n, &kind); err != nil {
					return nil, fmt.Errorf("enemies %q: %w", group, err)
				}
				for range n {
					l.Enemies = append(l.Enemies, kind)
				}
			}
		case "spawns":
			l.Spawns, err = points(val)
		case "start":
			l.Start, err = points(val)
		default:
			err = fmt.Errorf("unknown key")
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
	}
	return l, l.Check()
}

// points reads "12,0 24,0".
func points(s string) (out []Point, err error) {
	for _, f := range strings.Fields(s) {
		var p Point
		if _, err := fmt.Sscanf(f, "%d,%d", &p[0], &p[1]); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}
