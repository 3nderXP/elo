package tui

import (
	"path/filepath"
	"testing"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/parcel"
	"github.com/3nderXP/elo/internal/settings"
)

func newUserWithoutMinecraft(t *testing.T) *user {
	t.Helper()
	u := newUser(t)
	u.computer.folders = nil
	u.do(u.app.Init())
	u.press("enter", "enter", "enter")
	u.requireSees("Elo found no Minecraft folder", "▸ I do not have Minecraft yet")
	u.press("enter")
	u.requireSees("Elo is ready", "Without Minecraft for now")
	return u
}

func TestWithoutMinecraftInstancesCanBePrepared(t *testing.T) {
	u := newUserWithoutMinecraft(t)
	if err := u.core.Library.Create("pack", "1.21.1", "fabric"); err != nil {
		t.Fatal(err)
	}
	u.install("pack", "sodium")
	u.do(u.app.load())
	u.openInstance()
	u.requireSees("▤ Minecraft folder", "SODIUM", "Add addons")
	u.requireHides("▷ Play")
	u.requireHides("Activate instance")
	u.press("esc")
	u.requireHides("Copy my Minecraft")

	order := parcel.Order{Instance: "pack", Path: t.TempDir(), Audience: instance.Audience{}}
	u.do(u.app.run.exportParcel(order))
	u.press("enter")
	if files, _ := filepath.Glob(filepath.Join(order.Path, "*"+parcel.Extension)); len(files) != 1 {
		t.Errorf("exported %v", files)
	}
	u.do(u.app.run.remove("pack"))
	u.press("right", "enter")
	if u.core.Library.Contains("pack") {
		t.Error("the instance was not removed")
	}
}

func TestMinecraftCanBeChosenLater(t *testing.T) {
	u := newUserWithoutMinecraft(t)
	if err := u.core.Library.Create("pack", "1.21.1", "fabric"); err != nil {
		t.Fatal(err)
	}
	u.do(u.app.load())
	u.press("enter", "a")
	u.requireSees("Where is your Minecraft?", "Elo found no Minecraft folder", "saves, resourcepacks")
	u.press("esc")
	u.computer.folders = []launcher.Folder{{Path: u.minecraft}}
	u.press("a")
	u.requireSees("▸ Usual folder of Minecraft", "Another folder…")
	u.press("enter")
	u.requireSees("Elo now uses")
	u.app.toast = nil
	u.requireSees("▷ Play", "Activate instance")
	if settings.WaitsForMinecraft(u.core.Home) {
		t.Error("the folder was not saved")
	}
	u.press("a", "enter")
	if u.active() != "pack" {
		t.Errorf("active: %q", u.active())
	}
}

func TestSettingsExplainThatThereIsNoMinecraft(t *testing.T) {
	u := newUserWithoutMinecraft(t)
	u.press("esc", "down", "down", "enter")
	u.clickOn("▤ Minecraft")
	u.requireSees("You can create, import, and prepare instances", "▤ Minecraft folder", "Change launcher")
	u.clickOn("Files")
	u.requireSees("choose the folder of the game")
}
