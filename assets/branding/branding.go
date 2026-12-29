// Package branding embeds the brand artwork the program shows.
package branding

import _ "embed"

//go:embed elo.asc
var Wordmark string

//go:embed shortcut-icon.png
var ShortcutIcon []byte

// Sign is the wooden sign of the banner, with the chest and Tux.
//
//go:embed sign.png
var Sign []byte

//go:embed logo.png
var Logo []byte
