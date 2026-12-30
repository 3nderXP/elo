//go:build unix

package tui

import (
	"fmt"
	"image"
	"image/color"
	"maps"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
)

// newFurnishedUser has something to show in every screen, and a version of Elo to update to.
func newFurnishedUser(t *testing.T) *user {
	t.Helper()
	u, _ := newInstalledUser(t)
	u.shop.publish(addon.Mod, "extra", "extra.jar", "sodium")
	u.shop.publishPack(t, "a.jar")
	u.shop.paintPictures(t, "sodium", 3)
	u.shop.paintIcon(t, "sodium", color.RGBA{250, 1, 2, 255})
	u.app.icons.isOn = true
	u.install("first", "extra")
	u.addByHand("first", "mods/mine.jar")
	if err := u.core.Library.Create("second", "1.21.1", "fabric"); err != nil {
		t.Fatal(err)
	}
	u.send(tea.FocusMsg{})
	return u
}

// paintPictures gives pictures to a project, each one of another color.
func (s *shop) paintPictures(t *testing.T, project string, total int) {
	t.Helper()
	at := slices.IndexFunc(s.projects, func(one addon.Result) bool { return one.ID == project })
	for i := range total {
		name := fmt.Sprintf("%s-picture-%d", project, i)
		s.paintIcon(t, name, color.RGBA{uint8(40 * (i + 1)), 9, 9, 255})
		address := "icon:" + name
		s.projects[at].Pictures = append(s.projects[at].Pictures, addon.Picture{Address: address, Preview: address, Title: fmt.Sprintf("Picture %d", i+1)})
	}
}

// screens opens each screen from the first one, in a terminal where everything fits.
var screens = map[string]func(u *user){
	"home":      func(*user) {},
	"play":      func(u *user) { u.press("p") },
	"instances": func(u *user) { u.press("2") },
	"order":     func(u *user) { u.press("2", "s") },
	"instance":  func(u *user) { u.press("2", "o") },
	"more":      func(u *user) { u.press("2", "o"); u.use(moreButton) },
	"remove":    func(u *user) { u.press("2", "o", "delete") },
	"updates": func(u *user) {
		u.publishUpdate("sodium", "sodium-2.jar", "api")
		u.press("2", "o")
		u.useMore("Update addons")
	},
	"export":         func(u *user) { u.press("2", "o"); u.useMore("Export") },
	"form":           func(u *user) { u.press("2"); u.use(createButton) },
	"import":         func(u *user) { u.press("2"); u.use(importButton) },
	"addons":         func(u *user) { u.openResult() },
	"modpacks":       func(u *user) { u.press("3"); u.choose(kindTab, modpackTab) },
	"install":        func(u *user) { u.openResult(); u.use(installButton) },
	"album":          func(u *user) { u.openResult(); u.use(albumButton) },
	"theme":          func(u *user) { u.openGroup(appearanceGroup); u.useAt(optionRow, 0) },
	"addon settings": func(u *user) { u.openGroup(addonsGroup) },
	"files":          func(u *user) { u.openGroup(filesGroup) },
	"minecraft":      func(u *user) { u.openGroup(minecraftGroup) },
	"system":         func(u *user) { u.openGroup(systemGroup) },
	"about":          func(u *user) { u.openGroup(aboutGroup) },
	"about crowd":    func(u *user) { u.app.settings.contributors = crowded(40); u.openGroup(aboutGroup) },
	"about few":      func(u *user) { u.app.settings.contributors = crowded(9); u.openGroup(aboutGroup) },
	"code":           func(u *user) { u.use(secretButton) },
	"help":           func(u *user) { u.press("5") },
	"guide":          func(u *user) { u.app.openGuide(nil) },
	"tip":            func(u *user) { u.app.focusOn(spot{id: playButton}); u.press("i") },
}

// openResult chooses an addon with pictures that the instance does not have.
func (u *user) openResult() {
	u.Helper()
	u.press("3")
	u.change(targetField, 0, "second")
	u.choose(resultRow, 1)
}

var terminals = []tea.WindowSizeMsg{
	{Width: 48, Height: 16}, {Width: 60, Height: 20}, {Width: 80, Height: 24}, {Width: 100, Height: 30}, {Width: 66, Height: 40},
	{Width: 120, Height: 36}, {Width: 200, Height: 60}, {Width: 90, Height: 60}, {Width: 200, Height: 18}, {Width: 1, Height: 1},
	// A screen with 1366 by 768 pixels, with and without the bars of the system.
	{Width: 136, Height: 38}, {Width: 136, Height: 34},
}

// kitty is a terminal that shows pictures.
var kitty = tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty, CellWidth: 10, CellHeight: 20}

func openScreen(t *testing.T, name string) *user {
	t.Helper()
	u := newFurnishedUser(t)
	u.send(tea.WindowSizeMsg{Width: 136, Height: 40})
	screens[name](u)
	return u
}

func (u *user) requireFits(size tea.WindowSizeMsg) {
	u.Helper()
	screen := u.app.draw()
	if got := strings.Count(screen, "\n") + 1; got > size.Height {
		u.Errorf("drew %d lines in a terminal of %dx%d", got, size.Width, size.Height)
	}
	if got := lipgloss.Width(screen); got > size.Width {
		u.Errorf("drew %d columns in a terminal of %dx%d", got, size.Width, size.Height)
	}
}

// Whoever clicks needs more than one row to aim at.
func (u *user) requireLargeButtons(size tea.WindowSizeMsg) {
	u.Helper()
	// The fields lose the row above them where there are few.
	thin := []string{slotTarget, targetField, providerField}
	for _, target := range u.app.reachable() {
		if !u.app.isList(target.ID) && !slices.Contains(thin, target.ID) && target.Area.Dy() < buttonHeight {
			u.Errorf("%s has %d rows in a terminal of %dx%d", target.ID, target.Area.Dy(), size.Width, size.Height)
		}
	}
}

func TestEveryScreenFitsAnyTerminal(t *testing.T) {
	for name := range screens {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			u := openScreen(t, name)
			for _, size := range terminals {
				u.send(size)
				u.requireLargeButtons(size)
				for _, profile := range []colorprofile.Profile{colorprofile.ASCII, colorprofile.ANSI, colorprofile.TrueColor} {
					u.app.Update(tea.ColorProfileMsg{Profile: profile})
					u.requireFits(size)
				}
			}
			u.send(kitty)
			for _, size := range terminals {
				u.send(size)
				u.requireFits(size)
			}
		})
	}
}

// A smaller terminal must not leave anything smaller after it grows again.
func TestScreensComeBackWhenTheTerminalGrows(t *testing.T) {
	for name := range screens {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			u := openScreen(t, name)
			focus, before := u.app.focus, u.screen()
			for _, size := range []tea.WindowSizeMsg{{Width: 60, Height: 20}, {Width: 48, Height: 16}, {Width: 20, Height: 5}, {Width: 200, Height: 60}, {Width: 136, Height: 40}} {
				u.send(size)
			}
			u.app.focusOn(focus)
			if after := u.screen(); after != before {
				t.Errorf("the screen was\n%s\nand after the terminal changed and came back it is\n%s", before, after)
			}
		})
	}
}

func (u *user) spots() []spot {
	var found []spot
	for _, target := range u.app.reachable() {
		found = append(found, spot{target.ID, target.Index})
	}
	return found
}

// A button that does not fit would be an action that nobody finds.
func TestEveryActionIsAlwaysOnTheScreen(t *testing.T) {
	wanted := map[string][]spot{
		"home":      {{id: playButton}, {id: openButton}, {id: switchButton}, {id: updateButton}, {slotTarget, 1}, {slotTarget, 4}},
		"instances": {{id: createButton}, {id: packButton}, {id: captureButton}, {id: importButton}, {id: playButton}, {id: moreButton}},
		"instance":  {{id: playButton}, {id: activateButton}, {id: moreButton}, {id: addButton}, {addonRow, 0}, {id: turnButton}, {id: removeButton}},
		"addons":    {{id: searchField}, {id: targetField}, {kindTab, 0}, {kindTab, 3}, {resultRow, 1}, {id: installButton}, {id: albumButton}},
		"modpacks":  {{id: fromPackButton}, {id: addModpackButton}, {id: sortButton}},
		"system":    {{id: lookForNewerButton}, {id: guideButton}, {id: uninstallButton}, {optionRow, 0}},
		"minecraft": {{id: folderButton}, {id: launcherButton}},
		"about":     {{id: codeButton}, {id: problemButton}, {id: siteButton}, {id: newsButton}},
	}
	for name, spots := range wanted {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			u := openScreen(t, name)
			for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 136, Height: 34}} {
				u.send(size)
				found := u.spots()
				for _, want := range spots {
					if !slices.Contains(found, want) {
						t.Errorf("%v is not on the screen of %dx%d:\n%s", want, size.Width, size.Height, u.screen())
					}
				}
			}
		})
	}
}

// remembered puts back what a walk changes, such as another tab, whose page has other things.
func (u *user) remembered() (restore func()) {
	search, chosenSettings, workshop, instances := *u.app.search, *u.app.settings, *u.app.workshop, *u.app.instances
	lists := map[string]list{}
	for id, one := range u.app.lists {
		lists[id] = *one
	}
	return func() {
		*u.app.search, *u.app.settings, *u.app.workshop, *u.app.instances = search, chosenSettings, workshop, instances
		for id := range maps.Keys(u.app.lists) {
			*u.app.lists[id] = lists[id]
		}
		u.app.takeCommands()
	}
}

// walkWithArrows returns everything that somebody without a mouse gets to.
func (u *user) walkWithArrows() (reached map[string]bool) {
	tabs := []string{kindTab, groupTab, listingRow, pictureRow}
	reached = map[string]bool{u.app.focus.id: true}
	seen, restore := map[spot]bool{u.app.focus: true}, u.remembered()
	for next := []spot{u.app.focus}; len(next) > 0; next = next[1:] {
		for _, key := range []string{"up", "down", "left", "right"} {
			restore()
			u.app.focus = next[0]
			if u.app.isList(next[0].id) {
				u.app.list(next[0].id).choose(next[0].index)
			}
			u.app.move(key)
			reached[u.app.focus.id] = true
			if at := u.app.focus; !seen[at] && !(slices.Contains(tabs, at.id) && at.id == next[0].id) {
				seen[at] = true
				next = append(next, at)
			}
		}
	}
	restore()
	return reached
}

// Whoever only knows the arrows reaches everything that a click does.
func TestArrowsReachEverything(t *testing.T) {
	for name := range screens {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			u := openScreen(t, name)
			for _, size := range []tea.WindowSizeMsg{{Width: 136, Height: 38}, {Width: 80, Height: 24}, {Width: 48, Height: 16}} {
				u.send(size)
				wanted, reached := u.spots(), u.walkWithArrows()
				for _, one := range wanted {
					if !reached[one.id] {
						t.Errorf("no way to %v from %v in %dx%d:\n%s", one, u.app.focus, size.Width, size.Height, u.screen())
					}
				}
			}
		})
	}
}

func TestPicturesTakeTheirPlaceInTheText(t *testing.T) {
	for name := range screens {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			u := openScreen(t, name)
			u.send(kitty)
			text, pictures, _ := u.app.drawScreen()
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
	u := openScreen(t, "instances")
	u.send(kitty)
	u.press("a")
	dialog := u.app.drawOverlay()
	_, pictures, _ := u.app.drawScreen()
	if len(pictures) == 0 {
		t.Fatal("nothing is left of the pictures behind the dialog")
	}
	for _, one := range pictures {
		if one.Clip.Overlaps(dialog.Area) && !one.Clip.In(dialog.Area) {
			t.Errorf("%v goes over the dialog at %v", one.Clip, dialog.Area)
		}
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
	u := newUserWith(t, "pack")
	if view := u.app.View(); view.Cursor != nil {
		t.Error("there is a cursor where nobody writes")
	}
	u.press("3")
	before := u.app.View().Cursor
	u.press("s")
	after := u.app.View().Cursor
	if before == nil || after == nil || after.X != before.X+1 || after.Y != before.Y {
		t.Errorf("the cursor went from %v to %v", before, after)
	}
}

func TestSignsAreWhole(t *testing.T) {
	for i, one := range signs() {
		for _, words := range one.captions {
			area := image.Rectangle{Min: words.at, Max: words.at.Add(image.Pt(lipgloss.Width(words.text), 1))}
			if !area.In(image.Rectangle{Max: one.art.cells()}) {
				t.Errorf("%q goes out of the sign %d", words.text, i)
			}
		}
	}
}

func TestSignIsAsLargeAsTheSpace(t *testing.T) {
	u := newUserWith(t)
	for _, space := range []image.Point{{100, 30}, {69, 30}, {100, 13}, {100, 9}} {
		if logo, found := u.app.signFor(space); !found || logo.art.cells().X > space.X || logo.art.cells().Y > space.Y {
			t.Errorf("%v has a sign with %v", space, logo.art.cells())
		}
	}
	if _, found := u.app.signFor(image.Pt(100, 6)); found {
		t.Error("there is a sign where none can be recognized")
	}
}

func TestTabsArePartOfTheWindow(t *testing.T) {
	u := openScreen(t, "theme")
	u.press("esc")
	window := u.app.windowArea()
	for _, target := range u.app.reachable() {
		if target.ID == groupTab && (target.Area.Min.Y != window.Min.Y+3 || target.Area.Dy() != 3) {
			t.Errorf("a tab is at %v of the window at %v", target.Area, window)
		}
	}
	u.choose(groupTab, aboutGroup)
	u.requireSees("Elo is not a launcher")
}

// Every language has names of another size.
func TestNamesFitInEveryLanguage(t *testing.T) {
	for _, language := range i18n.Languages() {
		t.Run(string(language), func(t *testing.T) {
			t.Parallel()
			u := newFurnishedUser(t)
			u.app.translate(string(language))
			for key, buttons := range map[string][]string{"2": {createButton, packButton, captureButton, importButton, playButton}, "3": {targetField, searchField}} {
				u.press("esc", key)
				u.send(tea.WindowSizeMsg{Width: 80, Height: 24})
				for _, id := range buttons {
					if !u.offers(id) {
						t.Errorf("%s is not on the screen:\n%s", id, u.screen())
					}
				}
			}
		})
	}
}

// BenchmarkArrow is a held arrow, from the key to the text of the screen.
func BenchmarkArrow(b *testing.B) {
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 30}, {Width: 200, Height: 60}} {
		for _, key := range []string{"1", "2", "3", "4"} {
			app := New(Options{Version: "v1", Messages: i18n.MessagesIn(i18n.English), MessagesIn: messagesIn, WithoutMotion: true})
			app.Update(size)
			app.Update(tea.KeyPressMsg{Code: rune(key[0]), Text: key})
			b.Run(fmt.Sprintf("%dx%d section %s", size.Width, size.Height, key), func(b *testing.B) {
				for step := 0; b.Loop(); step++ {
					app.Update(tea.KeyPressMsg{Code: []rune{tea.KeyDown, tea.KeyUp}[step/3%2]})
					app.View()
				}
			})
		}
	}
}

// BenchmarkDraw makes every row, as when a window opens.
func BenchmarkDraw(b *testing.B) {
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 36}, {Width: 200, Height: 60}} {
		for _, key := range []string{"1", "2", "3", "4"} {
			app := New(Options{Version: "v1", Messages: i18n.MessagesIn(i18n.English), MessagesIn: messagesIn, WithoutMotion: true})
			app.Update(size)
			app.Update(tea.KeyPressMsg{Code: rune(key[0]), Text: key})
			app.takeCommands()
			b.Run(fmt.Sprintf("%dx%d section %s", size.Width, size.Height, key), func(b *testing.B) {
				for b.Loop() {
					app.disarrange()
					app.screen.Forget()
					app.draw()
				}
			})
			b.Run(fmt.Sprintf("%dx%d section %s moving", size.Width, size.Height, key), func(b *testing.B) {
				for b.Loop() {
					app.isArranged = false
					app.screen.Forget()
					app.draw()
				}
			})
		}
	}
}
