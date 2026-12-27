package platform

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/3nderXP/elo/internal/launcher"
)

// timeToAnswer is long, because the first program of a sandbox may take a while to start.
const timeToAnswer = 15 * time.Second

// MissingPermission asks the sandbox itself. Its permissions come from many places: the program, the
// system, the user, and rules for every program. What fails to answer counts as nothing missing, so
// that Elo never asks for a permission without being sure. See
// https://docs.flatpak.org/en/latest/sandbox-permissions.html
func (l Launchers) MissingPermission(chosen launcher.Launcher, folder string) launcher.Permission {
	const isHidden = "!"
	if chosen.Flatpak == "" {
		return launcher.Permission{}
	}
	if l.flatpak("run", "--command=test", chosen.Flatpak, isHidden, "-w", somethingIn(folder)) != nil {
		return launcher.Permission{}
	}
	return launcher.Permission{Launcher: chosen, Folder: folder, Command: commandToAllow(chosen, folder)}
}

// somethingIn returns what to look for in a sandbox, which may have an empty folder of its own with
// the same path.
func somethingIn(folder string) string {
	entries, err := os.ReadDir(folder)
	if err != nil || len(entries) == 0 {
		return folder
	}
	return filepath.Join(folder, entries[0].Name())
}

func (l Launchers) Grant(missing launcher.Permission) error {
	return l.flatpak(argumentsToAllow(missing.Launcher, missing.Folder)...)
}

// argumentsToAllow change only this program, and only for this user.
func argumentsToAllow(chosen launcher.Launcher, folder string) []string {
	return []string{"override", "--user", "--filesystem=" + folder, chosen.Flatpak}
}

func commandToAllow(chosen launcher.Launcher, folder string) string {
	words := []string{"flatpak"}
	for _, argument := range argumentsToAllow(chosen, folder) {
		words = append(words, quoteWhenNeeded(argument))
	}
	return strings.Join(words, " ")
}

func (l Launchers) flatpak(arguments ...string) error {
	program, exists := l.desktop.locate("flatpak")
	if !exists {
		return exec.ErrNotFound
	}
	waiting, stop := context.WithTimeout(context.Background(), timeToAnswer)
	defer stop()
	return exec.CommandContext(waiting, program, arguments...).Run()
}
