package assets

import "embed"

// Frontend embeds the compiled React 19 production bundle served natively by Wails 3.
//
//go:embed all:frontend/dist
var Frontend embed.FS
