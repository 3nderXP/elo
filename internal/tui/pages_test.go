package tui

import (
	"strings"
	"testing"
)

func (u *user) requirePage(want string) {
	u.Helper()
	if got := u.page(); got != want {
		u.Fatalf("on the page %q, want %q", got, want)
	}
}

func TestEscReturnsThroughThePages(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.press("down", "enter")
	u.requireSees("Instances › pack › Addons")
	for _, want := range []string{instancePage, instancesPage, ""} {
		u.press("esc")
		u.requirePage(want)
	}
}

func TestSidebarStartsAgain(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.press("shift+tab", "down", "down", "enter")
	u.requirePage(settingsPage)
	if u.requireSees("◆ Settings"); strings.Contains(u.screen(), "›") {
		t.Error("the title still shows the previous pages")
	}
	u.clickOn("▦ Instances")
	u.requirePage(instancesPage)
	u.press("esc")
	u.requirePage("")
}

func TestLettersDoNotReachThePageFromTheSidebar(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("enter", "tab", "tab")
	if !u.app.sidebar.focused {
		t.Fatal("the sidebar does not have the focus")
	}
	u.press("a", "delete")
	if u.app.overlay != nil {
		t.Error("a key acted on an instance without the focus")
	}
}

func TestRemovedInstanceLeavesItsPage(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	if err := u.core.Library.Remove("pack"); err != nil {
		t.Fatal(err)
	}
	u.do(u.app.load())
	u.requirePage(instancesPage)
}

func TestSmallWindowsHaveOnlySymbolsInTheSidebar(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("enter")
	u.requireSees("⚙ Settings")
	u.app.resize(smallest)
	if u.requireSees("⚙"); strings.Contains(u.screen(), "⚙ Settings") {
		t.Error("the sidebar takes the space of the page")
	}
}
