package tui

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// paintIcon gives an icon of one color to a project.
func (s *shop) paintIcon(t *testing.T, project string, painted color.Color) {
	t.Helper()
	source := image.NewRGBA(image.Rect(0, 0, 32, 32))
	draw.Draw(source, source.Bounds(), image.NewUniform(painted), image.Point{}, draw.Src)
	var content bytes.Buffer
	if err := png.Encode(&content, source); err != nil {
		t.Fatal(err)
	}
	address := "icon:" + project
	s.contents[address] = content.String()
	for i := range s.projects {
		if s.projects[i].ID == project {
			s.projects[i].IconAddress = address
		}
	}
}

func newUserWithIcons(t *testing.T) *user {
	t.Helper()
	u := newUserWith(t, "pack")
	u.app.icons.isOn = true
	u.shop.paintIcon(t, "sodium", color.RGBA{250, 1, 2, 255})
	return u
}

const sodiumColor = "2;250;1;2"

func (u *user) requireIcon(shown bool) {
	u.Helper()
	if got := strings.Contains(u.app.draw(), sodiumColor); got != shown {
		u.Fatalf("the icon is shown: %v, want %v\n%s", got, shown, u.screen())
	}
}

func TestSearchShowsIcons(t *testing.T) {
	u := newUserWithIcons(t)
	u.press("3")
	u.requireSees("SODIUM", "All about api")
	u.requireIcon(true)
}

func TestAboutShowsThePhotosOfPeople(t *testing.T) {
	u := newUserWithIcons(t)
	u.shop.publish(addon.Mod, "DaviCostaL", "photo")
	u.shop.paintIcon(t, "DaviCostaL", color.RGBA{250, 1, 2, 255})
	u.send(tea.WindowSizeMsg{Width: 180, Height: 50})
	u.press("4")
	u.requireIcon(false)
	u.choose(groupTab, aboutGroup)
	u.requireSees("Who makes it", "DaviCostaL")
	u.requireIcon(true)
}

func TestInstalledAddonsShowIconsWithoutTheProvider(t *testing.T) {
	u := newUserWithIcons(t)
	installation, err := u.core.Addons.PlanInstallation(context.Background(), addon.Order{Instance: "pack", Addon: "sodium"})
	if err == nil {
		err = installation.Apply(context.Background(), func(addon.Progress) {})
	}
	if err != nil {
		t.Fatal(err)
	}
	u.openInstance()
	u.requireSees("SODIUM", "installed")
	u.requireIcon(true)

	u.shop.problem = errors.New("offline")
	again := New(u.app.options)
	again.icons.isOn = true
	u.app = again
	u.app.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	u.do(u.app.Init())
	u.openInstance()
	u.requireIcon(true)
}

func TestIconsNeedColors(t *testing.T) {
	u := newUserWithIcons(t)
	u.send(tea.ColorProfileMsg{Profile: colorprofile.ASCII})
	u.press("3")
	u.requireSees("SODIUM")
	u.requireIcon(false)
	if len(u.app.icons.asked)+len(u.app.icons.pictures) > 0 {
		t.Error("icons that nobody sees were fetched")
	}
}

func TestDefaultIconsStayWithoutTheProvider(t *testing.T) {
	u := newUserWithIcons(t)
	u.press("2")
	b := u.app.brush()
	if u.app.large(portrait{instance: "pack"}, 1, b.well).Text == "" {
		t.Error("the instance has no icon")
	}
	u.requireSees("pack", "1.21.1 · fabric")
}

func TestLongListOfResultsScrolls(t *testing.T) {
	u := newUserWithIcons(t)
	for name := range strings.SplitSeq("abcdefghij", "") {
		u.shop.publish(addon.Mod, "mod-"+name, name+".jar")
	}
	u.press("3")
	u.choose(resultRow, 0)
	for range len(u.shop.projects) - 1 {
		u.press("down")
	}
	u.requireSees("MOD-J")
	u.clickOn("MOD-I")
	if clicked, _ := u.app.search.selected(); clicked.ID != "mod-i" {
		t.Errorf("clicked %q", clicked.ID)
	}
}

func TestInstanceHasTheIconOfItsModpack(t *testing.T) {
	u := newUserWithIcons(t)
	path := u.core.Library.MetadataFile("pack")
	metadata, err := storage.ReadDocument(path)
	if err == nil {
		err = metadata.Set("MODPACK_SOURCE", "modrinth:sodium")
	}
	if err == nil {
		err = metadata.Write(path)
	}
	if err != nil {
		t.Fatal(err)
	}
	u.press("2")
	u.requireIcon(true)
}

func TestUserChoosesTheIconOfAnInstance(t *testing.T) {
	u := newUserWithIcons(t)
	painting := filepath.Join(t.TempDir(), "my painting.png")
	if err := os.WriteFile(painting, []byte(u.shop.contents["icon:sodium"]), 0o644); err != nil {
		t.Fatal(err)
	}
	u.openInstance()
	u.requireIcon(false)
	u.useMore("Change icon")
	u.paste("'" + painting + "'")
	u.press("enter", "enter")
	u.requireSees("'pack' has a new icon.")
	u.requireIcon(true)

	u.useMore("Change icon")
	u.requireSees("Choose another image")
	u.clickOn("Use the default icon")
	u.requireSees("'pack' has the default icon again.")
	u.requireIcon(false)
}

func BenchmarkDrawIcons(b *testing.B) {
	app := New(Options{Messages: i18n.MessagesIn(i18n.English), Preferences: settings.Preferences{Icons: true}})
	app.Update(tea.WindowSizeMsg{Width: 160, Height: 45})
	app.openSection(addonsSection)
	app.takeCommands()
	for i := range 40 {
		app.search.results = append(app.search.results, addon.Result{Key: addon.Key("modrinth:" + strconv.Itoa(i)), Description: strings.Repeat("words ", 30)})
	}
	for b.Loop() {
		app.disarrange()
		app.screen.Forget()
		app.draw()
	}
}
