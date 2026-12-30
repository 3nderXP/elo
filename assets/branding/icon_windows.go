package branding

import _ "embed"

// ShortcutIcon is in the only format that a shortcut of Windows reads.
//
//go:embed shortcut-icon.ico
var ShortcutIcon []byte
