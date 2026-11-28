// Package scenarios embeds the ready-made scenario files so that the builder
// UI and `bluefire examples` work from the single binary, offline.
package scenarios

import "embed"

//go:embed *.yaml
var FS embed.FS
