//go:build unix

package branding

import _ "embed"

// ShortcutIcon is in the format that the menu of the system reads.
//
//go:embed shortcut-icon.png
var ShortcutIcon []byte
