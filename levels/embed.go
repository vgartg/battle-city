// Package levels embeds the stage files.
package levels

import "embed"

//go:embed *.json
var FS embed.FS
