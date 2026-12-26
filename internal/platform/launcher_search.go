package platform

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/launcher"
)

// Installed returns the launchers that Elo recognizes: the ones of the menu of the system, the
// files that open without an installation, and then the commands of the rest.
func (l Launchers) Installed() []launcher.Launcher {
	found := slices.DeleteFunc(l.applications(), func(one launcher.Launcher) bool {
		_, isKnown := productWhere(func(known product) bool { return known.isCalled(one.Name) })
		return !isKnown
	})
	for _, others := range [][]launcher.Launcher{l.portable(), l.commands()} {
		missing := slices.DeleteFunc(others, func(one launcher.Launcher) bool { return hasProduct(found, one.Product) })
		found = append(found, missing...)
	}
	return found
}

func hasProduct(found []launcher.Launcher, product string) bool {
	return slices.ContainsFunc(found, func(one launcher.Launcher) bool { return one.Product == product })
}

func (l Launchers) commands() []launcher.Launcher {
	var found []launcher.Launcher
	for _, known := range products {
		path, exists := l.desktop.locate(known.command)
		if known.command != "" && exists {
			found = append(found, launcher.Launcher{Name: known.name, Path: path, Product: known.name, HasProfiles: known.hasProfiles})
		}
	}
	return found
}

// portable looks where people leave a downloaded launcher, and inside of the folders there
// that have the name of one.
func (l Launchers) portable() []launcher.Launcher {
	var found []launcher.Launcher
	for _, folder := range l.usualPlaces() {
		for _, entry := range launchersIn(folder) {
			path := filepath.Join(folder, entry.Name())
			if !entry.IsDir() {
				found = append(found, l.programsAmong(path)...)
				continue
			}
			for _, inside := range launchersIn(path) {
				found = append(found, l.programsAmong(filepath.Join(path, inside.Name()))...)
			}
		}
	}
	return found
}

func (l Launchers) usualPlaces() []string {
	home := l.desktop.home()
	places := []string{
		home, l.desktop.userFolder("Desktop"), l.desktop.userFolder("Download"), filepath.Join(home, "Downloads"),
		filepath.Join(home, "Applications"), filepath.Join(home, "Games"), l.optional,
	}
	if l.desktop.system == "windows" {
		places = append(places, l.desktop.getenv("PROGRAMFILES(X86)"), l.desktop.getenv("PROGRAMFILES"))
	}
	slices.Sort(places)
	return slices.Compact(places)
}

func launchersIn(folder string) []fs.DirEntry {
	entries, _ := os.ReadDir(folder)
	return slices.DeleteFunc(entries, func(entry fs.DirEntry) bool {
		_, isKnown := productWhere(func(known product) bool { return known.begins(entry.Name()) })
		return !isKnown
	})
}

// programsAmong leaves out what does not open, such as the .zip that the launcher came in.
func (l Launchers) programsAmong(paths ...string) []launcher.Launcher {
	var found []launcher.Launcher
	for _, path := range paths {
		if l.checkProgram(path) == nil {
			found = append(found, named(path))
		}
	}
	return found
}

// applications are the ones that the menu of the system shows.
func (l Launchers) applications() []launcher.Launcher {
	var found []launcher.Launcher
	for _, path := range l.menu() {
		application := named(path)
		application.IsInMenu = true
		isRepeated := slices.ContainsFunc(found, func(other launcher.Launcher) bool { return other.Name == application.Name })
		if !isRepeated && l.isShown(path) {
			found = append(found, application)
		}
	}
	return found
}

func (l Launchers) isShown(path string) bool {
	if filepath.Ext(path) != entryExtension {
		return true
	}
	content, err := os.ReadFile(path)
	entry := parseEntry(content)
	return err == nil && entry["NoDisplay"] != "true" && entry["Hidden"] != "true" && entry["Exec"] != ""
}

func (l Launchers) menu() []string {
	switch l.desktop.system {
	case "darwin":
		mine, _ := filepath.Glob(filepath.Join(l.desktop.home(), "Applications", "*.app"))
		shared, _ := filepath.Glob("/Applications/*.app")
		return append(mine, shared...)
	case "windows":
		const menu = "Microsoft/Windows/Start Menu/Programs"
		return append(filesInside(filepath.Join(l.desktop.getenv("APPDATA"), menu), ".lnk"),
			filesInside(filepath.Join(l.desktop.getenv("PROGRAMDATA"), menu), ".lnk")...)
	}
	var entries []string
	for _, folder := range l.desktop.dataFolders() {
		found, _ := filepath.Glob(filepath.Join(folder, "applications", "*"+entryExtension))
		entries = append(entries, found...)
	}
	return entries
}

// filesInside leaves out what cannot be read.
func filesInside(folder, extension string) []string {
	var found []string
	_ = filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.EqualFold(filepath.Ext(path), extension) {
			found = append(found, path)
		}
		return nil
	})
	return found
}
