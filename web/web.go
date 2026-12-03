package web

import "embed"

// FS contains the server-rendered templates and static assets.
//
//go:embed templates static
var FS embed.FS
