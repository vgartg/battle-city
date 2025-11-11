// Package assets embeds the generated sprites and sounds. Run "go run ./tools"
// to draw them again.
package assets

import "embed"

//go:embed atlas.json *.png all:sfx
var FS embed.FS
