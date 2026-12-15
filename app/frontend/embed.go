package frontend

import "embed"

// Files contains the static frontend served by the application.
//
//go:embed index.html
var Files embed.FS
