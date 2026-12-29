package concept

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/motion"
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
	// A screen with 1366 by 768 pixels, with and without the bars of the system.
	{Width: 136, Height: 38}, {Width: 136, Height: 34},
}

// kitty is a terminal that shows pictures.
var kitty = tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty, CellWidth: 10, CellHeight: 20}

// screens has the keys that open each screen from the first one.
var screens = map[string][]string{
	"home": nil, "play": {"p"}, "instances": {"2"}, "order": {"2", "s"}, "instance": {"2", "enter"}, "instance play": {"2", "enter", "p"},
	"addon": {"2", "enter", "@addon", "enter"}, "more": {"2", "enter", "@more", "enter"}, "remove": {"2", "enter", "@addon", "enter", "@remove", "enter"},
	"album": {"3", "@result", "@album", "enter"}, "album of an addon": {"2", "enter", "@addon", "down", "@album", "enter"},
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
					sketch.Update(kitty)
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

// walkWithArrows goes back to the same tab and to the same addon each time, because another one has
// other things.
func (c *Concept) walkWithArrows() map[string]bool {
	type stop struct {
		at    spot
		addon int
	}
	tabs := map[string]int{kindTab: c.list(kindTab).chosen(), groupTab: c.list(groupTab).chosen()}
	seen, reached := map[spot]bool{c.focus: true}, map[string]bool{c.focus.id: true}
	for next := []stop{{c.focus, c.list(addonRow).chosen()}}; len(next) > 0; next = next[1:] {
		for _, key := range []string{"up", "down", "left", "right"} {
			for id, chosen := range tabs {
				c.list(id).choose(chosen)
			}
			c.list(addonRow).choose(next[0].addon)
			c.focusOn(next[0].at)
			c.arrangeLayers()
			c.arrow(key)
			reached[c.focus.id] = true
			if !seen[c.focus] {
				seen[c.focus] = true
				next = append(next, stop{c.focus, c.list(addonRow).chosen()})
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
			b.Run(fmt.Sprintf("%dx%d %s moving", size.Width, size.Height, screen), func(b *testing.B) {
				sketch := open(b, i18n.English, size.Width, size.Height)
				sketch.show(screen)
				for b.Loop() {
					sketch.isSteady = true
					sketch.draw()
				}
			})
		}
	}
}

// Whoever clicks needs more than one row to aim at.
func TestButtonsAreEasyToClick(t *testing.T) {
	buttons := []string{
		playButton, openButton, switchButton, secretButton, activateButton, moreButton, createButton, packButton, importButton, captureButton,
		addButton, pinButton, updateButton, restoreButton, adoptButton, removeButton, installButton, addHereButton, seeButton, albumButton, folderButton,
		launcherButton, giveBackButton, lookButton, guideButton, uninstallButton, codeButton, problemButton, siteButton, newsButton, acceptButton, cancelButton,
	}
	for _, size := range terminals {
		for screen := range screens {
			t.Run(fmt.Sprintf("%dx%d %s", size.Width, size.Height, screen), func(t *testing.T) {
				t.Parallel()
				sketch := open(t, i18n.BrazilianPortuguese, size.Width, size.Height)
				sketch.show(screen)
				for _, target := range sketch.reachable() {
					if slices.Contains(buttons, target.ID) && target.Area.Dy() < buttonHeight {
						t.Errorf("%s has %d rows", target.ID, target.Area.Dy())
					}
				}
			})
		}
	}
}

func (c *Concept) pointAt(x, y int) {
	c.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseNone})
	c.finish()
}

// wait is the time that the last movement of the mouse asked for.
func (c *Concept) wait() {
	c.Update(dwell{c.dock.turn})
	c.finish()
}

func TestHotbarLeavesTheSpaceToAWindow(t *testing.T) {
	sketch := open(t, i18n.English, 136, 36)
	if !sketch.dock.isUp {
		t.Error("the first screen has no hotbar")
	}
	sketch.use("2")
	if sketch.dock.isUp || sketch.hotbarArea().Dy() != strip {
		t.Errorf("the hotbar takes %d rows from the window", sketch.hotbarArea().Dy())
	}
	if window := sketch.windowArea(); window.Overlaps(sketch.hotbarArea()) {
		t.Errorf("the window at %v has what is left of the hotbar", window)
	}
	sketch.use("x")
	if !sketch.dock.isUp {
		t.Error("the hotbar did not come back")
	}
}

func TestHotbarComesOnlyForWhoStays(t *testing.T) {
	const middle, last, above = 68, 35, 20
	sketch := open(t, i18n.English, 136, 36)
	sketch.use("2")

	sketch.pointAt(middle, last)
	passing := dwell{sketch.dock.turn}
	sketch.pointAt(middle, above)
	sketch.Update(passing)
	sketch.finish()
	if sketch.dock.isUp {
		t.Error("the hotbar came for a mouse that only passed by")
	}

	sketch.pointAt(middle, last)
	sketch.wait()
	if !sketch.dock.isUp {
		t.Fatal("the hotbar did not come")
	}
	sketch.pointAt(middle, last-3)
	sketch.wait()
	if !sketch.dock.isUp {
		t.Error("the hotbar left while the mouse was on it")
	}
	sketch.pointAt(middle, above)
	sketch.wait()
	if sketch.dock.isUp {
		t.Error("the hotbar stayed over the window")
	}
}

func TestHotbarLeavesAfterAChoice(t *testing.T) {
	sketch := open(t, i18n.English, 136, 36)
	sketch.use("2")
	slot := sketch.slotArea(settingsSection)
	sketch.pointAt(slot.Min.X+4, 35)
	sketch.wait()
	sketch.Update(tea.MouseClickMsg{X: slot.Min.X + 4, Y: slot.Min.Y + 3, Button: tea.MouseLeft})
	sketch.finish()
	if sketch.section != settingsSection || sketch.dock.isUp {
		t.Errorf("section %d, with the hotbar up: %t", sketch.section, sketch.dock.isUp)
	}
	sketch.wait()
	if sketch.dock.isUp {
		t.Error("the hotbar came back without another movement")
	}
}

func TestArrowsBringTheHotbar(t *testing.T) {
	sketch := open(t, i18n.English, 136, 36)
	sketch.show("instance")
	sketch.use("down", "down")
	if sketch.focus.id != slotTarget || !sketch.dock.isUp {
		t.Fatalf("at %v, with the hotbar up: %t", sketch.focus, sketch.dock.isUp)
	}
	sketch.use("up")
	if sketch.focus.id == slotTarget || sketch.dock.isUp {
		t.Errorf("at %v, with the hotbar up: %t", sketch.focus, sketch.dock.isUp)
	}
}

func TestPicturesTakeTheirPlaceInTheText(t *testing.T) {
	for screen := range screens {
		t.Run(screen, func(t *testing.T) {
			sketch := open(t, i18n.English, 136, 36)
			sketch.Update(kitty)
			sketch.show(screen)
			text, pictures, _ := sketch.compose()
			if strings.ContainsFunc(text, func(letter rune) bool { return letter >= cursorMark && letter <= lastMark }) {
				t.Error("a mark is on the screen")
			}
			for _, one := range pictures {
				whole := image.Rect(one.X, one.Y, one.X+one.Width, one.Y+one.Height)
				if !one.Clip.In(whole) || one.Clip.Empty() {
					t.Errorf("shows %v of a picture at %v", one.Clip, whole)
				}
			}
		})
	}
}

func TestADialogCoversThePictures(t *testing.T) {
	sketch := open(t, i18n.English, 136, 36)
	sketch.Update(kitty)
	sketch.use("p")
	dialog := sketch.drawOverlay()
	_, pictures, _ := sketch.compose()
	inside := 0
	for _, one := range pictures {
		if !one.Clip.Overlaps(dialog.Area) {
			continue
		}
		inside++
		if !one.Clip.In(dialog.Area) {
			t.Errorf("%v goes over the dialog at %v", one.Clip, dialog.Area)
		}
	}
	if inside != 1 {
		t.Errorf("the dialog has %d pictures, and should have only its own", inside)
	}
	if len(pictures) == inside {
		t.Error("nothing is left of the pictures behind it")
	}
}

func TestPartsOfAPicture(t *testing.T) {
	var rows []image.Rectangle
	for _, at := range []image.Point{{0, 0}, {1, 0}, {2, 0}, {0, 1}, {2, 1}, {0, 2}, {1, 2}, {2, 2}} {
		rows = cover(rows, at)
	}
	want := []image.Rectangle{image.Rect(0, 0, 3, 1), image.Rect(0, 1, 1, 2), image.Rect(2, 1, 3, 2), image.Rect(0, 2, 3, 3)}
	if got := joined(rows); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := joined([]image.Rectangle{image.Rect(4, 0, 9, 1), image.Rect(4, 1, 9, 2)}); !slices.Equal(got, []image.Rectangle{image.Rect(4, 0, 9, 2)}) {
		t.Errorf("two equal rows became %v", got)
	}
}

func TestWritingShowsTheCursorOfTheTerminal(t *testing.T) {
	sketch := open(t, i18n.English, 136, 36)
	if view := sketch.View(); view.Cursor != nil {
		t.Error("there is a cursor where nobody writes")
	}
	sketch.use("3")
	before := sketch.View().Cursor
	sketch.use("s")
	after := sketch.View().Cursor
	if before == nil || after == nil || after.X != before.X+1 || after.Y != before.Y {
		t.Errorf("the cursor went from %v to %v", before, after)
	}
}

// The page is not drawn again while it only moves, and must be when something in it changes.
func TestDownloadShowsInThePageWhenItEnds(t *testing.T) {
	sketch := open(t, i18n.English, 136, 36)
	sketch.show("instance")
	before := sketch.draw()
	sketch.fetching = sampleAddon{name: "Another map", kind: addon.Mod}
	for sketch.isFetching() {
		sketch.Update(frame{time.Now()})
		sketch.draw()
	}
	if after := sketch.draw(); !strings.Contains(after, "Addons (14)") || strings.Contains(before, "Addons (14)") {
		t.Error("the page does not have the new addon")
	}
}

func TestOrbsFallInTheHotbar(t *testing.T) {
	sketch := open(t, i18n.English, 136, 36)
	sketch.use("3")
	sketch.values[animationSetting] = 0
	sketch.fetching = sampleAddon{name: "Another map"}
	sketch.finishDownload()
	if len(sketch.orbs) == 0 {
		t.Fatal("nothing flies")
	}
	steps := 0
	for ; sketch.isMoving() && steps < 1000; steps++ {
		sketch.step(1)
		requireFits(t, sketch.draw(), tea.WindowSizeMsg{Width: 136, Height: 36})
	}
	if spent := time.Duration(steps) * motion.Frame; spent > 2*time.Second {
		t.Errorf("they flew for %v", spent)
	}
}

func TestSignsAreWhole(t *testing.T) {
	for i, one := range signs() {
		size := one.art.size
		for _, art := range []string{largeSign, mediumSign, largeLetters, smallLetters}[i : i+1] {
			for y, row := range strings.Split(strings.TrimSpace(art), "\n") {
				if len(row) != size.X {
					t.Errorf("row %d of the sign %d has %d pixels, want %d", y, i, len(row), size.X)
				}
			}
		}
		for _, words := range one.captions {
			area := image.Rectangle{Min: words.at, Max: words.at.Add(image.Pt(lipgloss.Width(words.text), 1))}
			if !area.In(image.Rectangle{Max: one.art.cells()}) {
				t.Errorf("%q goes out of the sign %d", words.text, i)
			}
		}
	}
}

func TestSignIsAsLargeAsTheSpace(t *testing.T) {
	sketch := open(t, i18n.English, 136, 36)
	for _, space := range []image.Point{{100, 30}, {69, 30}, {100, 13}, {100, 9}} {
		if logo, found := sketch.signFor(space); !found || logo.art.cells().X > space.X || logo.art.cells().Y > space.Y {
			t.Errorf("%v has a sign with %v", space, logo.art.cells())
		}
	}
	if _, found := sketch.signFor(image.Pt(100, 6)); found {
		t.Error("there is a sign where none can be recognized")
	}
}

func TestTabsArePartOfTheWindow(t *testing.T) {
	sketch := open(t, i18n.English, 136, 40)
	sketch.show("appearance")
	window := sketch.windowArea()
	for _, target := range sketch.reachable() {
		if target.ID == groupTab && (target.Area.Min.Y != window.Min.Y+3 || target.Area.Dy() != 3) {
			t.Errorf("a tab is at %v of the window at %v", target.Area, window)
		}
	}
	at := slices.IndexFunc(sketch.reachable(), func(target widget.Target) bool { return target.ID == groupTab && target.Index == aboutGroup })
	corner := sketch.reachable()[at].Area.Min
	sketch.Update(tea.MouseClickMsg{X: corner.X + 1, Y: corner.Y + 1, Button: tea.MouseLeft})
	if sketch.list(groupTab).chosen() != aboutGroup {
		t.Error("a click on the tab did not open it")
	}
}

func TestWindBlowsInThePageAboutElo(t *testing.T) {
	sketch := open(t, i18n.English, 151, 45)
	sketch.show("about")
	before := sketch.draw()
	sketch.Update(breeze{})
	if window := sketch.windowArea(); cutTo(before, window) == cutTo(sketch.draw(), window) {
		t.Error("the landscape stands still")
	}
}

// cutTo leaves out the landscape around a window.
func cutTo(screen string, area image.Rectangle) string {
	lines := strings.Split(screen, "\n")[area.Min.Y:area.Max.Y]
	for i, line := range lines {
		lines[i] = ansi.Cut(line, area.Min.X, area.Max.X)
	}
	return strings.Join(lines, "\n")
}

// fields has where each menu opens.
var fields = map[string]struct {
	screen string
	at     spot
}{
	"theme": {"appearance", spot{optionRow, 0}}, "language": {"appearance", spot{optionRow, 1}}, "folder": {"files", spot{optionRow, 2}},
	"shortcut": {"system", spot{optionRow, 1}}, "target": {"addons", spot{id: targetField}}, "provider": {"modpacks", spot{id: providerField}},
	"loader": {"form", spot{id: loaderField}}, "game": {"form", spot{id: gameField}}, "order": {"instances", spot{sortButton, instanceOrder}},
}

func TestMenusOpenBesideTheirField(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 48, Height: 16}, {Width: 80, Height: 24}, {Width: 136, Height: 38}, {Width: 200, Height: 60}} {
		for name, field := range fields {
			t.Run(fmt.Sprintf("%s %dx%d", name, size.Width, size.Height), func(t *testing.T) {
				t.Parallel()
				sketch := open(t, i18n.BrazilianPortuguese, size.Width, size.Height)
				sketch.show(field.screen)
				if !slices.Contains(sketch.spots(), field.at) {
					t.Skip("this terminal has no space for the field")
				}
				sketch.focus = field.at
				sketch.use("enter")
				requireFits(t, sketch.draw(), size)
				menu := sketch.menuAtRest().Area
				beside, found := areaOf(field.at, sketch.belowMenu)
				if !found || (menu.Min.Y != beside.Max.Y && menu.Max.Y != beside.Min.Y) || menu.Max.X <= beside.Min.X || menu.Min.X >= beside.Max.X {
					t.Errorf("the menu is at %v and its field at %v", menu, beside)
				}
				if !menu.In(image.Rectangle{Max: sketch.size}) {
					t.Errorf("the menu at %v leaves the screen", menu)
				}
				for range sketch.menu.labels {
					sketch.use("down")
				}
				if got, last := sketch.focus.index, len(sketch.menu.labels)-1; got != last {
					t.Errorf("the arrows end at %d, want %d", got, last)
				}
				sketch.use("esc")
				if sketch.menu != nil || sketch.focus != field.at {
					t.Errorf("esc leaves the focus at %v", sketch.focus)
				}
			})
		}
	}
}

func TestMenuChooses(t *testing.T) {
	sketch := open(t, i18n.English, 136, 38)
	sketch.show("addons")
	sketch.focus = spot{id: targetField}
	sketch.use("right")
	if sketch.target != 0 {
		t.Error("an arrow changed what has a menu")
	}
	sketch.focus = spot{id: targetField}
	sketch.use("enter", "down", "down", "enter")
	if sketch.target != 2 || sketch.menu != nil {
		t.Errorf("chose the instance %d", sketch.target)
	}
	sketch.use("enter", "down", "esc")
	if sketch.target != 2 {
		t.Error("esc changed the instance")
	}
}

func TestMenuFollowsTheMouse(t *testing.T) {
	sketch := open(t, i18n.English, 136, 38)
	sketch.show("appearance")
	sketch.focus = spot{optionRow, 0}
	sketch.use("enter")
	sketch.draw()
	at := slices.IndexFunc(sketch.reachable(), func(target widget.Target) bool { return target.Index == 2 })
	point := sketch.reachable()[at].Area.Min.Add(image.Pt(3, 1))
	sketch.Update(tea.MouseMotionMsg{X: point.X, Y: point.Y, Button: tea.MouseNone})
	if sketch.focus != (spot{menuRow, 2}) || sketch.previewed().Name != sketch.themes[2].Name {
		t.Errorf("the mouse is at the third theme, and the focus at %v with a preview of %s", sketch.focus, sketch.previewed().Name)
	}
	if sketch.theme() != 0 {
		t.Error("the mouse over a theme changed all of Elo")
	}
	sketch.Update(tea.MouseClickMsg{X: 1, Y: 1, Button: tea.MouseLeft})
	if sketch.menu != nil || sketch.previewed().Name != sketch.themes[0].Name {
		t.Error("a click out of the menu did not close it, or left the preview of another theme")
	}
	sketch.use("enter")
	sketch.draw()
	sketch.Update(tea.MouseClickMsg{X: point.X, Y: point.Y, Button: tea.MouseLeft})
	if sketch.menu != nil || sketch.theme() != 2 {
		t.Errorf("a click chose the theme %d", sketch.theme())
	}
}

func TestSwitchIsOffOnTheLeftAndOnOnTheRight(t *testing.T) {
	sketch := open(t, i18n.English, 136, 38)
	sketch.show("appearance")
	sketch.focus = spot{optionRow, 3}
	for _, step := range []struct {
		key  string
		want int
	}{{"left", isOff}, {"left", isOff}, {"right", isOn}, {"right", isOn}, {"enter", isOff}, {"space", isOn}} {
		sketch.use(step.key)
		if got := sketch.values[iconSetting]; got != step.want || sketch.menu != nil {
			t.Errorf("%s leaves the switch at %d, want %d", step.key, got, step.want)
		}
	}
	area := sketch.reachable()[slices.IndexFunc(sketch.reachable(), func(target widget.Target) bool { return spot{target.ID, target.Index} == sketch.focus })].Area
	sketch.focus = spot{optionRow, 0}
	sketch.Update(tea.MouseClickMsg{X: area.Min.X + 1, Y: area.Min.Y + 1, Button: tea.MouseLeft})
	if sketch.values[iconSetting] != isOff {
		t.Error("one click on the option did not turn it")
	}
}

// What is open over the page has the mouse alone.
func TestDialogKeepsTheMouseFromThePage(t *testing.T) {
	sketch := open(t, i18n.English, 136, 38)
	sketch.show("form")
	at := sketch.focus
	for y := range sketch.size.Y {
		sketch.Update(tea.MouseClickMsg{X: 5, Y: y, Button: tea.MouseLeft})
	}
	if sketch.overlay != formOverlay || sketch.focus != at || sketch.section != instancesSection {
		t.Error("a click beside the dialog used the page behind it")
	}
}

func TestThemeMenuOnlyChangesThePreview(t *testing.T) {
	sketch := open(t, i18n.English, 136, 38)
	sketch.show("appearance")
	sketch.focus = spot{optionRow, 0}
	sketch.use("enter")
	before, landscape, _ := strings.Cut(sketch.draw(), "\n")
	sketch.use("down")
	after, other, _ := strings.Cut(sketch.draw(), "\n")
	if before != after {
		t.Error("the colors around the page changed")
	}
	if landscape == other {
		t.Error("the preview did not change")
	}
	sketch.use("enter")
	if sketch.theme() != 1 {
		t.Errorf("chose the theme %d", sketch.theme())
	}
}

func TestHotbarNamesAreASettingWithAKey(t *testing.T) {
	const position = 4
	sketch := open(t, i18n.English, 136, 38)
	sketch.show("appearance")
	if option, _ := sketch.optionAt(position); option.id != nameSetting {
		t.Fatalf("the option is %q", option.id)
	}
	sketch.focus = spot{optionRow, position}
	sketch.use("left")
	if sketch.hotbarStyle() != iconsOnly || strings.Contains(sketch.hotbar().draw(sketch.brush()).Text, "Instances") {
		t.Error("the switch did not hide the names")
	}
	sketch.use("h")
	if sketch.hotbarStyle() != named || sketch.values[nameSetting] != isOn {
		t.Error("the key did not turn the same switch")
	}
}

func (c *Concept) clickAt(t *testing.T, id string, index int) {
	t.Helper()
	c.draw()
	for _, layer := range c.answering() {
		for _, target := range layer.Block.Targets {
			if target.ID == id && target.Index == index {
				at := target.Area.Add(layer.Area.Min).Min
				c.Update(tea.MouseClickMsg{X: at.X + 1, Y: at.Y, Button: tea.MouseLeft})
				c.finish()
				return
			}
		}
	}
	t.Fatalf("%s %d is not on the screen", id, index)
}

func TestAlbumGoesAround(t *testing.T) {
	sketch := open(t, i18n.English, 136, 38)
	sketch.show("album")
	total := len(samplePictures[sketch.album.of.name])
	if sketch.overlay != albumOverlay || total < 3 {
		t.Fatalf("there are %d pictures, and the overlay is %d", total, sketch.overlay)
	}
	at := func(want int, how string) {
		t.Helper()
		if got := sketch.list(pictureRow).chosen(); got != want || sketch.focus != (spot{pictureRow, want}) {
			t.Errorf("%s shows the picture %d, want %d", how, got, want)
		}
	}
	sketch.use("left")
	at(total-1, "left at the first one")
	sketch.use("right")
	at(0, "right at the last one")
	sketch.clickAt(t, pictureArrow, 1)
	at(1, "the arrow on the right")
	sketch.clickAt(t, pictureArrow, 0)
	at(0, "the arrow on the left")
	sketch.clickAt(t, pictureRow, 2)
	at(2, "a click on the third one")
	sketch.use("esc")
	if sketch.overlay != noOverlay || sketch.focus.id != albumButton {
		t.Errorf("esc went to %v", sketch.focus)
	}
}

func TestAlbumSlides(t *testing.T) {
	sketch := open(t, i18n.English, 136, 38)
	sketch.show("album")
	sketch.values[animationSetting] = isOn
	before := sketch.draw()
	sketch.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	steps := 0
	for ; sketch.album.slide.IsMoving() && steps < 1000; steps++ {
		requireFits(t, sketch.draw(), tea.WindowSizeMsg{Width: 136, Height: 38})
		sketch.step(1)
	}
	if spent := time.Duration(steps) * motion.Frame; steps < 2 || spent > 500*time.Millisecond {
		t.Errorf("the pictures moved for %v", spent)
	}
	if sketch.draw() == before {
		t.Error("the picture is the same")
	}
}

// Installing from the album closes it, and the page shows the download.
func TestAlbumInstalls(t *testing.T) {
	sketch := open(t, i18n.English, 136, 38)
	sketch.show("album")
	name := sketch.album.of.name
	sketch.focus = spot{id: installButton}
	sketch.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if sketch.overlay != noOverlay || sketch.fetching.name != name {
		t.Errorf("installs %q, with the overlay %d", sketch.fetching.name, sketch.overlay)
	}
}

func TestAlbumComesBackToTheAddonInANarrowTerminal(t *testing.T) {
	sketch := open(t, i18n.English, 60, 24)
	sketch.show("addons")
	sketch.use("enter")
	if sketch.overlay != addonOverlay {
		t.Fatal("the addon has no dialog of its own")
	}
	sketch.focus = spot{id: albumButton}
	sketch.use("enter")
	if sketch.overlay != albumOverlay {
		t.Fatal("the album did not open")
	}
	sketch.use("esc")
	if sketch.overlay != addonOverlay || sketch.focus.id != albumButton {
		t.Errorf("went to the overlay %d, at %v", sketch.overlay, sketch.focus)
	}
	sketch.use("esc")
	if sketch.overlay != noOverlay {
		t.Error("the addon did not close")
	}
}

func TestAlbumIsOnlyWhereThereArePictures(t *testing.T) {
	sketch := open(t, i18n.English, 136, 38)
	hasButton := func() bool { return slices.Contains(sketch.spots(), spot{id: albumButton}) }
	sketch.show("addons")
	if shown, _ := sketch.selectedResult(); !hasButton() {
		t.Errorf("%s has pictures, and no button", shown.name)
	}
	sketch.Update(tea.ColorProfileMsg{Profile: colorprofile.ANSI})
	if hasButton() {
		t.Error("there is a button where the pictures cannot be recognized")
	}
	sketch.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	sketch.query = "fabric api"
	if hasButton() {
		t.Error("there is a button for an addon without pictures")
	}
}

func TestSamplePicturesAreReal(t *testing.T) {
	lands := theme.All().Names()
	for name, shots := range samplePictures {
		if !slices.ContainsFunc(sampleResults, func(one sampleAddon) bool { return one.name == name }) {
			t.Errorf("nobody finds the pictures of %s", name)
		}
		for _, one := range shots {
			if !slices.Contains(lands, one.land) || one.title() == "" {
				t.Errorf("%s has a picture of %q", name, one.land)
			}
		}
	}
}
