package manifest

import "strings"

const jarManifest = "META-INF/MANIFEST.MF"

// embeddedMod names the mod inside a file that Forge does not see as a mod. Connector uses it.
const embeddedMod = "Embedded-Dependencies-Mod"

// attribute reads a line of the manifest that every Java file has.
func (e entries) attribute(name string) string {
	content, _, _ := e.read(jarManifest, largestDescription)
	// A long line continues in the next one, after a space.
	text := strings.ReplaceAll(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n ", "")
	for line := range strings.Lines(text) {
		if value, found := strings.CutPrefix(line, name+":"); found {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
