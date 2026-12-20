package static

import "embed"

// FS embeds the static assets copied verbatim into the generated site under
// /assets/. Keep this directory small: CSS, one optional tiny script, icons,
// and the default social card image.
//
//go:embed assets
var FS embed.FS
