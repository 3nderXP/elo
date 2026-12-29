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
	"github.com/3nderXP/elo/internal/tui/widget"
)

func open(t testing.TB, language i18n.Language, width, height int) *Concept {
	t.Helper()
	sketch := New(language, theme.All(), Options{})
	sketch.Update(tea.WindowSizeMsg{Width: width, Height: height})
	sketch.values[animationSetting] = 1
	sketch.desktop.Animate(false)
	return sketch
}

func (c *Concept) finish() {
	for c.isMoving() {
		c.step(1)
	}
}

func (c *Concept) use(keys ...string) {
	codes := map[string]rune{
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight, "enter": tea.KeyEnter, "esc": tea.KeyEscape,
	}
	for _, key := range keys {
		message := tea.KeyPressMsg{Text: key, Code: []rune(key)[0]}
		if code, isNamed := codes[key]; isNamed {
			message = tea.KeyPressMsg{Code: code}
		}
		c.Update(message)
		c.finish()
	}
}

var terminals = []tea.WindowSizeMsg{
	{Width: 48, Height: 16}, {Width: 60, Height: 20}, {Width: 80, Height: 24}, {Width: 100, Height: 30}, {Width: 66, Height: 40},
	{Width: 120, Height: 36}, {Width: 200, Height: 60}, {Width: 90, Height: 60}, {Width: 200, Height: 18}, {Width: 1, Height: 1},
}

// screens has the keys that open each screen from the first one.
var screens = map[string][]string{
	"home": nil, "play": {"p"}, "instances": {"2"}, "order": {"2", "s"}, "instance": {"2", "enter"}, "instance play": {"2", "enter", "p"},
	"addon": {"2", "enter", "@addon", "enter"}, "more": {"2", "enter", "@more", "enter"}, "remove": {"2", "enter", "@addon", "enter", "@remove", "enter"},
	"form": {"2", "@create", "enter"}, "addons": {"3", "@result"}, "modpacks": {"3", "@kind", "right", "right", "right"}, "help": {"5"},
	"appearance": {"4"}, "files": {"4", "right", "right"}, "minecraft": {"4", "right", "right", "right"},
	"system": {"4", "right", "right", "right", "right"}, "about": {"4", "right", "right", "right", "right", "right"},
}

// show opens a screen. A key with @ puts the focus on something.
func (c *Concept) show(screen string) {
	for _, key := range screens[screen] {
		id, isFocus := strings.CutPrefix(key, "@")
		if !isFocus {
			c.use(key)
			continue
		}
		c.focus = spot{id: id}
	}
}

func TestEveryScreenFitsAnyTerminal(t *testing.T) {
	for _, size := range terminals {
		for _, profile := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI, colorprofile.ASCII} {
			for screen := range screens {
				t.Run(fmt.Sprintf("%dx%d %s %s", size.Width, size.Height, profile, screen), func(t *testing.T) {
					t.Parallel()
					sketch := open(t, i18n.BrazilianPortuguese, size.Width, size.Height)
					sketch.Update(tea.ColorProfileMsg{Profile: profile})
					sketch.show(screen)
					requireFits(t, sketch.draw(), size)
				})
			}
		}
	}
}

func requireFits(t *testing.T, screen string, size tea.WindowSizeMsg) {
	t.Helper()
	if got := strings.Count(screen, "\n") + 1; got > size.Height {
		t.Errorf("drew %d lines in a terminal with %d", got, size.Height)
	}
	if got := lipgloss.Width(screen); got > size.Width {
		t.Errorf("drew %d columns in a terminal with %d", got, size.Width)
	}
}

// A smaller terminal must not leave anything smaller after it grows again.
func TestScreensComeBackWhenTheTerminalGrows(t *testing.T) {
	for screen := range screens {
		t.Run(screen, func(t *testing.T) {
			steady, resized := open(t, i18n.English, 120, 36), open(t, i18n.English, 120, 36)
			steady.show(screen)
			resized.show(screen)
			for _, size := range []tea.WindowSizeMsg{{Width: 60, Height: 20}, {Width: 48, Height: 16}, {Width: 20, Height: 5}, {Width: 200, Height: 60}, {Width: 120, Height: 36}} {
				resized.Update(size)
				resized.finish()
				resized.draw()
			}
			resized.focus = steady.focus
			if steady.draw() != resized.draw() {
				t.Error("the screen is not the same after the terminal changed and came back")
			}
		})
	}
}

// A button that does not fit would be an action that nobody finds.
func TestEveryActionIsAlwaysOnTheScreen(t *testing.T) {
	wanted := map[string][]spot{
		"home":      {{id: playButton}, {id: openButton}, {id: switchButton}, {slotTarget, 1}, {slotTarget, 4}},
		"instances": {{id: createButton}, {id: packButton}, {id: captureButton}, {id: importButton}, {id: playButton}, {id: moreButton}},
		"instance": {
			{id: playButton}, {id: activateButton}, {id: moreButton}, {id: addButton}, {addonRow, 0}, {relationRow, 1}, {id: pinButton}, {id: removeButton},
		},
		"addons": {{id: searchField}, {id: targetField}, {kindTab, 0}, {kindTab, 3}, {resultRow, 0}, {id: installButton}},
		"system": {{id: lookButton}, {id: guideButton}, {id: uninstallButton}, {optionRow, 0}},
		"more":   {{moreRow, 0}, {moreRow, 11}},
	}
	for _, language := range i18n.Languages() {
		for screen, spots := range wanted {
			t.Run(string(language)+" "+screen, func(t *testing.T) {
				sketch := open(t, language, 80, 24)
				sketch.show(screen)
				for _, want := range spots {
					if !slices.Contains(sketch.spots(), want) {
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
	for screen := range screens {
		for _, size := range []tea.WindowSizeMsg{{Width: 48, Height: 16}, {Width: 80, Height: 24}, {Width: 120, Height: 36}} {
			t.Run(fmt.Sprintf("%s %dx%d", screen, size.Width, size.Height), func(t *testing.T) {
				t.Parallel()
				sketch := open(t, i18n.BrazilianPortuguese, size.Width, size.Height)
				sketch.show(screen)
				wanted := sketch.spots()
				reached := sketch.walkWithArrows()
				for _, spot := range wanted {
					if !reached[spot.id] {
						t.Errorf("no way to %v", spot)
					}
				}
			})
		}
	}
}

// walkWithArrows goes back to the same tab each time, because another one has other things.
func (c *Concept) walkWithArrows() map[string]bool {
	tabs := map[string]int{kindTab: c.list(kindTab).chosen(), groupTab: c.list(groupTab).chosen()}
	seen, reached := map[spot]bool{c.focus: true}, map[string]bool{c.focus.id: true}
	for next := []spot{c.focus}; len(next) > 0; next = next[1:] {
		for _, key := range []string{"up", "down", "left", "right"} {
			for id, chosen := range tabs {
				c.list(id).choose(chosen)
			}
			c.focusOn(next[0])
			c.arrow(key)
			reached[c.focus.id] = true
			if !seen[c.focus] {
				seen[c.focus] = true
				next = append(next, c.focus)
			}
		}
	}
	return reached
}

func TestRelationsLeadToTheOtherAddon(t *testing.T) {
	sketch := open(t, i18n.English, 120, 36)
	sketch.show("instance")
	sketch.chooseAddon("Waystones")
	sketch.draw()
	tree := sketch.list(relationRow).tree
	at := slices.IndexFunc(tree.Branches, func(branch widget.Branch) bool { return branch.Title == "Balm" })
	if at < 0 {
		t.Fatal("the tree does not have what the addon needs")
	}
	sketch.focus = spot{relationRow, at}
	sketch.use("enter")
	if shown, _ := sketch.selectedAddon(); shown.name != "Balm" {
		t.Errorf("chose %q", shown.name)
	}
}

func TestInstallingBringsWhatItNeeds(t *testing.T) {
	sketch := open(t, i18n.English, 120, 36)
	sketch.fetching = sampleAddon{name: "Another map", needs: []string{"Fabric API"}}
	sketch.target = 1
	name := sketch.instances[1].name
	sketch.installed[name] = nil
	sketch.finishDownload()
	if !sketch.hasIn(name, "Another map") || !sketch.hasIn(name, "Fabric API") {
		t.Errorf("installed %v", sketch.installed[name])
	}
}

func TestMinimizedPageComesBackAsItWas(t *testing.T) {
	sketch := open(t, i18n.English, 120, 36)
	sketch.show("instance")
	sketch.use("-")
	if !sketch.isHome() {
		t.Fatal("the window did not go away")
	}
	sketch.use("2")
	if !sketch.isInOne {
		t.Error("the page went back to the list")
	}
}

func TestEscGoesBackOneStepAtATime(t *testing.T) {
	sketch := open(t, i18n.English, 120, 36)
	sketch.show("more")
	for i, isThere := range []func() bool{
		func() bool { return sketch.overlay == noOverlay && sketch.isInOne },
		func() bool { return !sketch.isInOne && !sketch.isHome() },
		sketch.isHome,
	} {
		sketch.use("esc")
		if !isThere() {
			t.Errorf("step %d went to another place", i)
		}
	}
}

func BenchmarkDraw(b *testing.B) {
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 36}, {Width: 200, Height: 60}} {
		for _, screen := range []string{"home", "instances", "instance", "addons"} {
			b.Run(fmt.Sprintf("%dx%d %s", size.Width, size.Height, screen), func(b *testing.B) {
				sketch := open(b, i18n.English, size.Width, size.Height)
				sketch.show(screen)
				for b.Loop() {
					sketch.draw()
				}
			})
		}
	}
}
