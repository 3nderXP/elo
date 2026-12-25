// Package branding embeds the brand artwork the program shows.
package branding

import _ "embed"

//go:embed elo.asc
var Wordmark string

//go:embed shortcut-icon.png
var ShortcutIcon []byte
