package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/manifest"
)

// Start asks for the game in the command that opens the launcher.
func (l Launchers) Start(chosen launcher.Launcher, game launcher.Game) error {
	known, _ := productWhere(func(one product) bool { return one.name == chosen.Product })
	if known.start == nil {
		return l.Open(chosen)
	}
	arguments := known.start(game.Name)
	if strings.EqualFold(filepath.Ext(chosen.Path), ".app") {
		// Without -n, macOS gives no arguments to a launcher that is already open.
		return startAlone(exec.Command("open", append([]string{"-n", chosen.Path, "--args"}, arguments...)...))
	}
	return l.open(chosen.Path, arguments...)
}

// Shows has more doubts about Legacy Launcher. It starts the first version of its list when the one that
// Elo asks for is not there, instead of failing as the others do.
func (l Launchers) Shows(chosen launcher.Launcher, game launcher.Game, minecraft string) bool {
	if chosen.Product != legacyLauncher {
		// A copy from Flatpak and another one have profiles of their own, maybe with the same name.
		return strings.Contains(filepath.ToSlash(minecraft), "/.var/app/") == (chosen.Flatpak != "")
	}
	files := l.legacySettings(chosen)
	return len(files) > 0 && !slices.ContainsFunc(files, func(file string) bool {
		return hidesInLegacy(file, game) || !isSameFolder(l.legacyFolder(chosen, file), minecraft)
	})
}

// legacySettings is empty before the first time that Legacy Launcher opens, and for a portable copy,
// which has settings and arguments of its own.
func (l Launchers) legacySettings(chosen launcher.Launcher) []string {
	if chosen.Flatpak != "" {
		found, _ := filepath.Glob(filepath.Join(l.desktop.home(), ".var", "app", chosen.Flatpak, "config", "tl.properties"))
		return found
	}
	for _, name := range []string{"tl.args", "tl.bootargs", "tl.properties", "tlauncher.cfg", "tlauncher.properties"} {
		if _, err := os.Stat(filepath.Join(filepath.Dir(chosen.Path), name)); err == nil {
			return nil
		}
	}
	var found []string
	for _, folder := range []string{l.desktop.home(), l.desktop.programData()} {
		files, _ := filepath.Glob(filepath.Join(folder, ".tlauncher", "legacy*.properties"))
		found = append(found, files...)
	}
	return found
}

// legacyFolder is where Legacy Launcher starts the game. The one from Flatpak has only one place.
func (l Launchers) legacyFolder(chosen launcher.Launcher, settings string) string {
	if chosen.Flatpak != "" {
		return filepath.Join(l.desktop.home(), ".var", "app", chosen.Flatpak, "data", "game")
	}
	if folder, exists := valueIn(settings, "minecraft.gamedir"); exists {
		return escapedPath.Replace(folder)
	}
	return l.usualFolders()[0].Path
}

// lastOldRelease is where Legacy Launcher separates the old releases, which the user can hide.
const lastOldRelease = "1.7.10"

func hidesInLegacy(settings string, game launcher.Game) bool {
	const filter = "minecraft.versions."
	if shown, _ := valueIn(settings, filter+game.Kind); shown == "false" || game.Kind == "" {
		return true
	}
	shown, _ := valueIn(settings, filter+"sub.old_release")
	age, isKnown := manifest.Compare(string(game.Minecraft), lastOldRelease)
	return shown == "false" && (!isKnown || age <= 0)
}

func isSameFolder(first, second string) bool {
	one, err := os.Stat(first)
	other, otherErr := os.Stat(second)
	return err == nil && otherErr == nil && os.SameFile(one, other)
}
