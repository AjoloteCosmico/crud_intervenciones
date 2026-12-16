package frontend

import "embed"

// Files contains the static frontend served by the application.
//
//go:embed index.html *.js
var Files embed.FS
