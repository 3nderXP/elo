package concept

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/theme"
)

func open(t *testing.T, language i18n.Language, width, height int, options Options) *Concept {
	t.Helper()
	sketch := New(i18n.MessagesIn(language), theme.All(), options)
	sketch.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return sketch
}

func (c *Concept) settleAnimations() {
	for c.desktop.IsMoving() || c.dock.IsMoving() {
		c.desktop.Step()
		c.dock.Step()
	}
}

var terminals = []tea.WindowSizeMsg{
	{Width: 48, Height: 16}, {Width: 60, Height: 20}, {Width: 80, Height: 24}, {Width: 100, Height: 30},
	{Width: 120, Height: 36}, {Width: 200, Height: 60}, {Width: 90, Height: 60}, {Width: 200, Height: 18}, {Width: 1, Height: 1},
}

func TestEveryScreenFitsAnyTerminal(t *testing.T) {
	keys := []string{"", "p", "esc", "2", "enter", "p", "esc", "3", "b", "4", "5", "1", "n", "v", "h", "2", "esc"}
	for _, size := range terminals {
		for _, profile := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI, colorprofile.ASCII} {
			t.Run(fmt.Sprintf("%dx%d %s", size.Width, size.Height, profile), func(t *testing.T) {
				sketch := open(t, i18n.BrazilianPortuguese, size.Width, size.Height, Options{})
				sketch.Update(tea.ColorProfileMsg{Profile: profile})
				for _, key := range keys {
					sketch.press(key)
					requireFits(t, key+" moving", sketch.draw(), size)
					sketch.settleAnimations()
					requireFits(t, key, sketch.draw(), size)
				}
			})
		}
	}
}

func requireFits(t *testing.T, name, screen string, size tea.WindowSizeMsg) {
	t.Helper()
	if got := strings.Count(screen, "\n") + 1; got > size.Height {
		t.Errorf("%q drew %d lines in a terminal with %d", name, got, size.Height)
	}
	if got := lipgloss.Width(screen); got > size.Width {
		t.Errorf("%q drew %d columns in a terminal with %d", name, got, size.Width)
	}
}

// A button that does not fit would be an action that nobody finds.
func TestEveryActionIsAlwaysOnTheScreen(t *testing.T) {
	pages := map[string]struct {
		keys []string
		want []spot
	}{
		"home":      {nil, []spot{{id: playButton}, {menuButton, 1}, {menuButton, 4}}},
		"instances": {[]string{"2"}, []spot{{id: createButton}, {id: packButton}, {id: captureButton}, {id: importButton}, {slotTarget, 0}, {slotTarget, 4}}},
		"instance":  {[]string{"2", "enter"}, []spot{{id: playButton}, {id: addButton}, {id: moreButton}, {addonRow, 0}}},
		"addons":    {[]string{"3"}, []spot{{id: searchField}, {kindTab, 0}, {kindTab, 3}, {resultRow, 0}}},
		"more":      {[]string{"2", "enter", "more"}, []spot{{moreRow, 0}, {moreRow, 9}}},
	}
	for _, language := range i18n.Languages() {
		for name, page := range pages {
			t.Run(string(language)+" "+name, func(t *testing.T) {
				sketch := open(t, language, 80, 24, Options{})
				for _, key := range page.keys {
					sketch.press(key)
					sketch.settleAnimations()
					if key == "more" {
						sketch.activate(spot{id: moreButton})
					}
				}
				for _, want := range page.want {
					if !slices.ContainsFunc(sketch.spots(), func(found spot) bool { return found == want }) {
						t.Errorf("%v is not on the screen", want)
					}
				}
			})
		}
	}
}

func (c *Concept) spots() []spot {
	var found []spot
	for _, target := range c.reachable() {
		found = append(found, spot{target.ID, target.Index})
	}
	return found
}

// Whoever only knows the arrows reaches everything that a click does.
func TestArrowsReachEverything(t *testing.T) {
	for name, keys := range map[string][]string{"home": nil, "instances": {"2"}, "instance": {"2", "enter"}, "addons": {"3"}, "settings": {"4"}} {
		for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 120, Height: 36}, {Width: 180, Height: 50}} {
			t.Run(fmt.Sprintf("%s %dx%d", name, size.Width, size.Height), func(t *testing.T) {
				sketch := open(t, i18n.BrazilianPortuguese, size.Width, size.Height, Options{})
				for _, key := range keys {
					sketch.press(key)
					sketch.settleAnimations()
				}
				reached := sketch.walkWithArrows()
				for _, spot := range sketch.spots() {
					if !reached[spot] {
						t.Errorf("no way to %v", spot)
					}
				}
			})
		}
	}
}

func (c *Concept) walkWithArrows() map[spot]bool {
	start := c.focus
	reached := map[spot]bool{start: true}
	for next := []spot{start}; len(next) > 0; next = next[1:] {
		for _, key := range []string{"up", "down", "left", "right"} {
			c.focusOn(next[0])
			c.move(key)
			if !reached[c.focus] {
				reached[c.focus] = true
				next = append(next, c.focus)
			}
		}
	}
	c.focusOn(start)
	return reached
}

func TestClosingThePageBringsTheMenuBack(t *testing.T) {
	sketch := open(t, i18n.English, 120, 36, Options{})
	sketch.press("2")
	sketch.settleAnimations()
	if !sketch.hasHotbar() {
		t.Error("the menu did not become the hotbar")
	}
	sketch.press("esc")
	sketch.settleAnimations()
	if sketch.hasHotbar() || !slices.Contains(sketch.spots(), spot{menuButton, 1}) {
		t.Error("the menu did not come back")
	}
}

func BenchmarkDraw(b *testing.B) {
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 36}, {Width: 200, Height: 60}} {
		b.Run(fmt.Sprintf("%dx%d", size.Width, size.Height), func(b *testing.B) {
			sketch := New(i18n.MessagesIn(i18n.English), theme.All(), Options{})
			sketch.Update(size)
			sketch.press("2")
			sketch.settleAnimations()
			for b.Loop() {
				sketch.draw()
			}
		})
	}
}
