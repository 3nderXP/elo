package tui

import "testing"

func TestEscReturnsThroughThePages(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.use(moreButton)
	u.press("esc")
	for _, want := range []string{"Instances › pack", "Instances", ""} {
		u.requirePage(want)
		u.press("esc")
	}
	if u.left {
		t.Error("esc left Elo")
	}
}

func TestNumbersOpenTheSections(t *testing.T) {
	u := newUserWith(t, "pack")
	for key, want := range map[string]string{"2": "Instances", "3": "Addons", "4": "Settings", "5": "Help"} {
		u.press(key)
		u.requirePage(want)
		// The search takes the numbers while it has the focus.
		u.press("esc")
	}
	u.press("4", "1")
	u.requirePage("")
}

func TestRemovedInstanceLeavesItsPage(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	if err := u.core.Library.Remove("pack"); err != nil {
		t.Fatal(err)
	}
	u.app.load()
	u.do(u.waiting())
	u.requirePage("Instances")
}
