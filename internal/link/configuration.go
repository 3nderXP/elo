package link

import (
	"os"

	"github.com/3nderXP/elo/internal/settings"
)

// ChangeMinecraft makes Elo manage another directory and returns its real path. While
// the current one has links or backups, it is refused, or the files of the user would be
// restored to the wrong place.
func (m Manager) ChangeMinecraft(path string) (changed string, err error) {
	err = m.exclusively(func() error {
		chosen, err := settings.Load(m.home)
		if err != nil {
			return err
		}
		records, err := readRecords(m.home, "")
		if err != nil {
			return err
		}
		if current, _ := chosen.MinecraftDirectory(); isSameFile(current, path) {
			changed = current
			return nil
		}
		if chosen.ActiveInstance() != "" || len(records.paths()) > 0 {
			return StillManagingError{}
		}
		changed, err = settings.SetMinecraftDirectory(m.home, path)
		return err
	})
	return changed, err
}

// SavePreferences waits for its turn, because the same file has the active instance.
func (m Manager) SavePreferences(chosen settings.Preferences) error {
	return m.exclusively(func() error { return settings.SetPreferences(m.home, chosen) })
}

func isSameFile(first, second string) bool {
	one, firstErr := os.Stat(first)
	other, secondErr := os.Stat(second)
	return firstErr == nil && secondErr == nil && os.SameFile(one, other)
}
