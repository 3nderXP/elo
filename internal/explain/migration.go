package explain

import (
	"slices"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
)

func Relation(relation instance.Relation, text i18n.MigrationMessages) string {
	return map[instance.Relation]string{
		instance.Upgrade:   text.Upgrade,
		instance.Downgrade: text.Downgrade,
		instance.Different: text.Change,
	}[relation]
}

// MigrationQuestion says what happens to the addons that do not work in the new version, if any.
func MigrationQuestion(migration addon.Migration, isRemoving bool, text i18n.MigrationMessages) string {
	ask := text.ConfirmMigration
	if len(migration.TurnedOff()) > 0 {
		ask = text.ConfirmMigrationTurningOff
	}
	if isRemoving && slices.ContainsFunc(migration.Changes, addon.Change.IsIncompatible) {
		ask = text.ConfirmMigrationAndRemoval
	}
	return ask(string(migration.Instance), string(migration.To))
}

func Fate(fate addon.Fate, text i18n.MigrationMessages) string {
	return map[addon.Fate]string{
		addon.Update:      text.Update,
		addon.Restore:     text.Restore,
		addon.Added:       text.Add,
		addon.Unchanged:   text.Keep,
		addon.Unavailable: text.Unavailable,
		addon.Blocked:     text.Blocked,
		addon.Unmanaged:   text.Unmanaged,
		addon.Changed:     text.Modified,
		addon.Occupied:    text.Collision,
		addon.Foreign:     text.External,
		addon.Returning:   text.TurnOn,
		addon.StaysOff:    text.Off,
	}[fate]
}
