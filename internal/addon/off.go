package addon

import (
	"path/filepath"
	"strings"

	"github.com/3nderXP/elo/internal/instance"
)

// IsOff tells that the game does not open the file.
func (f File) IsOff() bool {
	return len(f.Name) > len(instance.OffEnding) && strings.EqualFold(filepath.Ext(f.Name), instance.OffEnding)
}

// On is the file with the name that the game opens.
func (f File) On() File {
	if f.IsOff() {
		f.Name = f.Name[:len(f.Name)-len(instance.OffEnding)]
	}
	return f
}

func (f File) Off() File {
	if !f.IsOff() {
		f.Name += instance.OffEnding
	}
	return f
}

// IsWaiting tells that Elo turned the addon off, and turns it on again when the instance goes to a
// version of the game where it works. What the user turned off never comes back by itself.
func (r Record) IsWaiting() bool { return r.File.IsOff() && r.OffFor != "" }

func (r Record) turnedOn() Record {
	r.File, r.OffFor = r.File.On(), ""
	return r
}

// turnedOff receives an empty version when the user decides it.
func (r Record) turnedOff(version instance.MinecraftVersion) Record {
	r.File, r.OffFor = r.File.Off(), version
	return r
}

// isPlaying tells that the game opens the file.
func (r Record) isPlaying(directory string) bool { return !r.File.IsOff() && r.isPresent(directory) }
