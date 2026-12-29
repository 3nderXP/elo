package tui

import (
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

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
	u.requireSees("Elo is ready")
	return u
}

func TestWithoutMinecraftInstancesCanBePrepared(t *testing.T) {
	u := newUserWithoutMinecraft(t)
	if err := u.core.Library.Create("pack", "1.21.1", "fabric"); err != nil {
		t.Fatal(err)
	}
	u.install("pack", "sodium")
	u.send(tea.FocusMsg{})
	u.openInstance()
	u.requireSees("No Minecraft yet", "▤ Minecraft folder", "SODIUM", "Add addons")
	u.requireHides("▷ Play")
	u.press("esc")
	if u.offers(captureButton) {
		t.Error("offers to copy a Minecraft that nobody chose")
	}

	order := parcel.Order{Instance: "pack", Path: t.TempDir(), Audience: instance.Audience{}}
	u.do(u.app.run.exportParcel(order))
	u.press("enter")
	if files, _ := filepath.Glob(filepath.Join(order.Path, "*"+parcel.Extension)); len(files) != 1 {
		t.Errorf("exported %v", files)
	}
	u.do(u.app.run.remove("pack"))
	u.use(acceptButton)
	if u.core.Library.Contains("pack") {
		t.Error("the instance was not removed")
	}
}

func TestMinecraftCanBeChosenLater(t *testing.T) {
	u := newUserWithoutMinecraft(t)
	if err := u.core.Library.Create("pack", "1.21.1", "fabric"); err != nil {
		t.Fatal(err)
	}
	u.send(tea.FocusMsg{})
	u.press("2", "a")
	u.requireReads("Where is your Minecraft?", "Elo found no Minecraft folder", "saves, resourcepacks")
	u.press("esc")
	u.computer.folders = []launcher.Folder{{Path: u.minecraft}}
	u.press("a")
	u.requireSees("▸ Usual folder of Minecraft", "Another folder…")
	u.press("enter")
	u.requireSees("Elo now uses")
	u.app.toast = nil
	u.requireSees("▷ Play", "● Activate")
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
	u.openGroup(minecraftGroup)
	u.requireSees("You can create, import, and prepare instances", "▤ Minecraft folder", "Change launcher")
	u.openGroup(filesGroup)
	u.requireSees("choose the folder of the", "What is in your Minecraft beside")
}
