package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func (u *user) replaceText(length int, text string) {
	u.Helper()
	for range length {
		u.send(tea.KeyPressMsg{Code: tea.KeyBackspace})
	}
	u.send(tea.PasteMsg{Content: text})
}

func (u *user) addMod(name string) {
	u.Helper()
	if err := os.WriteFile(u.path(name, "mods/own.jar"), []byte("mod"), 0o644); err != nil {
		u.Fatal(err)
	}
}

func TestInstanceIsExportedAndImported(t *testing.T) {
	u := newUserWith(t, "first")
	u.addMod("first")
	folder := t.TempDir()
	u.openInstance()
	u.clickOn("↑ Export")
	u.requireSees("Everything, for me (.elo)", "For friends (.elo)", "Modpack, for other launchers (.mrpack)")
	u.press("enter")
	u.requireSees("~/first.elo")
	u.replaceText(20, folder)
	u.press("tab", "enter")
	u.requireSees("What goes in the file:", "mods  3 B  1 file")
	u.press("enter")
	u.requireSees("Saved in")
	u.press("esc")

	u.clickOn("↓ Import file")
	u.write("second")
	u.press("tab")
	u.send(tea.PasteMsg{Content: filepath.Join(folder, "first.elo")})
	u.press("tab", "enter")
	u.requireSees("Create 'second' with 3 B?", "Minecraft 1.21.1 (fabric)")
	u.press("enter")
	u.requireSees("Instance 'second' created.")
	u.requireFile("second", "mods/own.jar", true)
}

func TestModpackIsExported(t *testing.T) {
	u := newUserWith(t, "first")
	u.addMod("first")
	folder := t.TempDir()
	u.openInstance()
	u.clickOn("↑ Export")
	u.press("down", "down", "enter")
	u.requireSees("Version of the modpack", "Game settings", "Servers and maps", "Worlds", "Version of the mod loader")
	u.replaceText(20, folder)
	u.press("tab", "tab", "tab", "tab", "tab", "tab", "enter")
	u.requireSees("Tell the version of fabric")
	u.press("up")
	u.write("0.16.5")
	u.press("tab", "enter")
	u.requireSees("Not found on Modrinth", "mods/own.jar")
	u.press("enter")
	if _, err := os.Stat(filepath.Join(folder, "first.mrpack")); err != nil {
		t.Error(err)
	}
}

func TestInstanceIsExportedForFriends(t *testing.T) {
	u := newUserWith(t, "first")
	u.addMod("first")
	u.openInstance()
	u.clickOn("↑ Export")
	u.press("down", "enter")
	u.requireSees("Game settings", "Servers and maps", "Worlds", "Leave out")
	u.replaceText(20, t.TempDir())
	u.press("tab", "tab", "tab", "tab", "enter")
	u.requireSees("mods  3 B  1 file", "The files of mods in config may have passwords")
	u.press("enter")
	u.requireSees("Saved in")
}
