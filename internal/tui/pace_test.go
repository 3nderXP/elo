package tui

import (
	"image"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/settings"
)

func TestHeldKeysDoNotWaitForFrames(t *testing.T) {
	u := newUserWith(t, "a", "b", "c", "d", "e")
	u.press("2")
	u.app.pace = pace{isOn: true, until: time.Now().Add(time.Hour)}
	before := u.app.View().Content
	first := u.app.focus.index
	for range 3 {
		u.app.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		if u.app.View().Content != before {
			t.Fatal("a key drew the screen during the rest")
		}
	}
	if u.app.focus.index != first+3 {
		t.Errorf("the focus is at %d, want %d", u.app.focus.index, first+3)
	}
	if !u.app.pace.isWaiting {
		t.Error("nothing draws the screen after the rest")
	}
	// What only moves must not bring back the page from before the keys.
	u.app.Update(frame{time.Now()})
	u.app.pace.until = time.Time{}
	u.app.Update(rested{})
	drawn := u.app.View().Content
	if drawn == before || drawn != u.app.draw() {
		t.Error("the screen after the rest does not show the last key")
	}
}

func TestKeysShowTheSameAsANewScreen(t *testing.T) {
	keys := strings.Fields("tab right down 2 down down right right down tab tab up s down esc 3 tab down right 4 down down right down tab enter esc 5 down tab up h t 2 enter down right down tab esc + 2 x")
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 120, Height: 32}, {Width: 160, Height: 45}} {
		u := newUserWith(t, "a", "b", "c", "d", "e")
		u.send(size)
		for i, key := range keys {
			u.press(key)
			if u.app.View().Content != u.app.draw() {
				t.Errorf("%dx%d: the screen is another one after %v", size.Width, size.Height, keys[:i+1])
				break
			}
		}
	}
}

func BenchmarkArrow(b *testing.B) {
	app := New(Options{Messages: i18n.MessagesIn(i18n.English), Preferences: settings.Preferences{Icons: true}})
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	app.openSection(addonsSection)
	for i := range 40 {
		app.search.results = append(app.search.results, addon.Result{Key: addon.Key("modrinth:" + strconv.Itoa(i)), Description: strings.Repeat("words ", 30)})
	}
	app.View()
	app.focusOn(spot{resultRow, 0})
	app.arrange()
	app.View()
	if app.size != image.Pt(120, 30) || app.focus.id != resultRow {
		b.Fatal("the list does not have the focus")
	}
	keys := []tea.KeyPressMsg{{Code: tea.KeyDown}, {Code: tea.KeyUp}}
	for i := 0; b.Loop(); i++ {
		app.Update(keys[i%2])
		app.View()
	}
}
