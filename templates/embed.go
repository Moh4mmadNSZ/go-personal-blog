package templates

import "embed"

// FS embeds the HTML templates that make up the site layout and pages.
//
//go:embed *.html
var FS embed.FS
