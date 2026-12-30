package tui

import (
	"image"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/album"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/parcel"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// user drives the real interface over the real core, in temporary directories.
type user struct {
	*testing.T
	app       *App
	core      Core
	shop      *shop
	computer  *computer
	fabric    *fabricService
	minecraft string
	// whileWorking runs at each progress of an operation.
	whileWorking func()
	left         bool
}

func newUser(t *testing.T) *user {
	t.Helper()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	library := instance.NewLibrary(home, time.Now)
	shop, computer, service := newShop(), &computer{}, &fabricService{}
	addons := addon.NewManager(home, library, addon.Providers{"modrinth": shop}, platform.Files{}, time.Now)
	links := link.NewManager(home, library, platform.Files{})
	replicas := replica.NewManager(home, library, links, platform.Files{})
	core := Core{
		Parcels:  parcel.NewManager(home, library, replicas, platform.Files{}),
		Exporter: modpack.NewExporter(home, library, replicas, shop, platform.Files{}),
		Home:     home, Library: library, Links: links,
		Replicas: replicas,
		Addons:   addons, Modpacks: modpack.NewManager(home, library, addons, modpack.Hosts{Archives: shop}, platform.Files{}),
		Icons:     icon.NewCache(home, icon.Catalogs{"modrinth": shop, "github": shop}, time.Now),
		Albums:    album.NewReader(icon.Catalogs{"modrinth": shop}),
		Browser:   &browser{},
		Portraits: icon.NewPortraits(home, library, platform.Files{}),
		Files:     &files{FilePicker: platform.NewFilePicker()},
		Launchers: launcher.NewManager(home, computer, platform.Files{}),
		Loaders:   loader.NewManager(home, loader.Publishers{"fabric": service}, platform.Files{}, time.Now),
	}
	u := &user{T: t, core: core, shop: shop, computer: computer, fabric: service, minecraft: realFolder(t)}
	computer.folders = []launcher.Folder{{Path: u.minecraft}}
	u.app = New(Options{Version: "v1", Messages: i18n.MessagesIn(i18n.English), MessagesIn: messagesIn, Core: core})
	u.app.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	return u
}

func realFolder(t *testing.T) string {
	t.Helper()
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return folder
}

func messagesIn(language string) i18n.Messages { return i18n.MessagesIn(i18n.Language(language)) }

func newUserWith(t *testing.T, names ...instance.Name) *user {
	t.Helper()
	u := newUser(t)
	if _, err := settings.Initialize(u.core.Home, u.minecraft); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if err := u.core.Library.Create(name, "1.21.1", "fabric"); err != nil {
			t.Fatal(err)
		}
	}
	u.do(u.app.Init())
	return u
}

// do runs a command and everything it causes, as Bubble Tea would.
func (u *user) do(command tea.Cmd) {
	if command == nil {
		return
	}
	switch message := command().(type) {
	case nil, spinner.TickMsg, breeze:
	case progressed:
		_, next := u.app.Update(message)
		if u.whileWorking != nil {
			u.whileWorking()
		}
		u.do(next)
	case tea.QuitMsg:
		u.left = true
	case tea.BatchMsg:
		for _, next := range message {
			u.do(next)
		}
	default:
		u.send(message)
	}
}

// send also draws, as Bubble Tea does after each message.
func (u *user) send(message tea.Msg) {
	u.Helper()
	_, next := u.app.Update(message)
	u.app.View()
	u.requireFresh()
	u.do(next)
}

// requireFresh compares the screen, which keeps most of the last one, with one made from nothing.
func (u *user) requireFresh() {
	u.Helper()
	kept := u.app.View()
	u.app.forgetMarks()
	u.app.home.signed, u.app.settings.shown = signedLand{}, shownTheme{}
	u.app.isStale = true
	made := u.app.View()
	if made.Content != kept.Content {
		u.Fatalf("the screen has something old. It is\n%s\nand should be\n%s", ansi.Strip(kept.Content), ansi.Strip(made.Content))
	}
	if !slices.EqualFunc(kept.Images, made.Images, isSamePlace) {
		u.Fatalf("the screen has %d pictures and should have %d, or they are at other places", len(kept.Images), len(made.Images))
	}
}

func isSamePlace(one, other tea.Image) bool {
	return one.X == other.X && one.Y == other.Y && one.Width == other.Width && one.Height == other.Height && *one.Clip == *other.Clip
}

// press uses the names of the keys, and types everything else.
func (u *user) press(keys ...string) {
	special := map[string]rune{
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight, "delete": tea.KeyDelete, "backspace": tea.KeyBackspace,
		"pgdown": tea.KeyPgDown, "pgup": tea.KeyPgUp, "enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab, "space": tea.KeySpace,
	}
	for _, key := range keys {
		message := tea.KeyPressMsg{Code: []rune(key)[0], Text: key}
		if key == "shift+tab" {
			message = tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
		}
		if key == "ctrl+c" {
			message = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
		}
		if code, found := special[key]; found {
			message = tea.KeyPressMsg{Code: code}
		}
		u.send(message)
	}
}

// page returns the title of the window, or "" where there is none.
func (u *user) page() string {
	if u.app.isHome() {
		return ""
	}
	return u.app.pageTitle()
}

func (u *user) requirePage(want string) {
	u.Helper()
	if got := u.page(); got != want {
		u.Fatalf("on the page %q, want %q", got, want)
	}
}

func (u *user) write(text string) { u.press(strings.Split(text, "")...) }

func (u *user) paste(text string) { u.send(tea.PasteMsg{Content: text}) }

func (u *user) screen() string { return ansi.Strip(u.app.draw()) }

func (a *App) draw() string {
	text, _, _ := a.drawScreen()
	return text
}

func (u *user) requireSees(texts ...string) {
	u.Helper()
	for _, text := range texts {
		if !strings.Contains(u.screen(), text) {
			u.Fatalf("%q is not on the screen:\n%s", text, u.screen())
		}
	}
}

func (u *user) requireHides(text string) {
	u.Helper()
	if strings.Contains(u.screen(), text) {
		u.Errorf("%q should not be on the screen:\n%s", text, u.screen())
	}
}

// requireReads finds a sentence of the open dialog wherever its lines break, which depends on
// how long the temporary folders in it are.
func (u *user) requireReads(sentences ...string) {
	u.Helper()
	if u.app.overlay == nil {
		u.Fatalf("there is no dialog:\n%s", u.screen())
	}
	dialog := withoutBreaks(ansi.Strip(u.app.drawOverlay().Block.Text))
	for _, sentence := range sentences {
		if !strings.Contains(dialog, withoutBreaks(sentence)) {
			u.Fatalf("the dialog does not say %q:\n%s", sentence, u.screen())
		}
	}
}

func withoutBreaks(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || strings.ContainsRune("▐▌│█", r) {
			return -1
		}
		return r
	}, text)
}

// placeOf is the last place where a text appears.
func (u *user) placeOf(text string) image.Point {
	u.Helper()
	u.requireSees(text)
	for y, line := range slices.Backward(strings.Split(u.screen(), "\n")) {
		if before, _, found := strings.Cut(line, text); found {
			return image.Pt(lipgloss.Width(before), y)
		}
	}
	return image.Point{}
}

func (u *user) clickAt(point image.Point) {
	u.send(tea.MouseClickMsg{X: point.X, Y: point.Y, Button: tea.MouseLeft})
}

func (u *user) clickOn(text string) {
	u.Helper()
	u.clickAt(u.placeOf(text))
}

// find returns where the mouse uses something, wherever it is and whatever its name says.
func (u *user) find(at spot) (point image.Point, found bool) {
	u.app.arrangeLayers()
	for _, layer := range slices.Backward(u.app.answering()) {
		for _, target := range layer.Block.Targets {
			if (spot{target.ID, target.Index}) != at {
				continue
			}
			area := target.Area.Add(layer.Area.Min)
			for _, x := range []int{(area.Min.X + area.Max.X) / 2, area.Min.X, area.Max.X - 1} {
				point = image.Pt(x, (area.Min.Y+area.Max.Y)/2)
				if over, isThere := u.app.targetAt(point); isThere && (spot{over.ID, over.Index}) == at {
					return point, true
				}
			}
		}
	}
	return image.Point{}, false
}

func (u *user) offers(id string) bool {
	_, found := u.find(spot{id: id})
	return found
}

// choose clicks once, which only chooses a row.
func (u *user) choose(id string, index int) {
	u.Helper()
	point, found := u.find(spot{id, index})
	if !found {
		u.Fatalf("there is no %s %d on the screen:\n%s", id, index, u.screen())
	}
	u.clickAt(point)
}

func (u *user) use(id string) { u.Helper(); u.useAt(id, 0) }

// useAt clicks again on a row that the first click only chooses.
func (u *user) useAt(id string, index int) {
	u.Helper()
	isChosen := u.app.focus == spot{id, index}
	u.choose(id, index)
	if !isChosen && u.app.isList(id) && !slices.Contains(oneClick, id) {
		u.choose(id, index)
	}
}

// pick chooses an option of the menu that is open.
func (u *user) pick(label string) {
	u.Helper()
	if u.app.menu == nil {
		u.Fatalf("no menu is open:\n%s", u.screen())
	}
	at := slices.Index(u.app.menu.options, label)
	if at < 0 {
		u.Fatalf("%q is not one of %q", label, u.app.menu.options)
	}
	u.useAt(menuRow, at)
}

// change opens the menu of a field, and chooses an option.
func (u *user) change(id string, index int, label string) {
	u.Helper()
	u.useAt(id, index)
	u.pick(label)
}

// useMore chooses one of the other actions of an instance.
func (u *user) useMore(label string) {
	u.Helper()
	u.use(moreButton)
	window, isOpen := u.app.overlay.(*moreWindow)
	if !isOpen {
		u.Fatalf("the other actions did not open:\n%s", u.screen())
	}
	at := slices.IndexFunc(window.all(), func(one entry) bool { return one.label == label })
	if at < 0 {
		u.Fatalf("the instance does not offer %q:\n%s", label, u.screen())
	}
	u.useAt(moreRow, at)
}

func (u *user) active() instance.Name {
	u.Helper()
	status, err := u.core.Links.Status()
	if err != nil {
		u.Fatal(err)
	}
	return status.Active
}

// openInstance opens the page of the only instance.
func (u *user) openInstance() {
	u.Helper()
	u.press("2", "o")
	u.requireSees("Instances › ", "Addons (")
}

// openSearch looks for addons for the only instance.
func (u *user) openSearch() {
	u.Helper()
	u.openInstance()
	u.use(addButton)
	u.requirePage("Addons")
}

func (u *user) openGroup(group int) {
	u.Helper()
	u.press("4")
	u.choose(groupTab, group)
	u.requirePage("Settings")
}

func (u *user) path(name, file string) string {
	return filepath.Join(u.core.Home.InstanceDirectory(name), filepath.FromSlash(file))
}

func errorsOf(problems ...error) error {
	for _, problem := range problems {
		if problem != nil {
			return problem
		}
	}
	return nil
}

// browser remembers the addresses that Elo opened.
type browser struct{ opened []string }

func (b *browser) Open(address string) error {
	b.opened = append(b.opened, address)
	return nil
}
