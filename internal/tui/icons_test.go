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

// Projects answers what the icons need. Without contents, the shop is offline.
func (s *shop) Projects(context.Context, []string) ([]addon.Project, error) {
	if s.problem != nil {
		return nil, errors.New("offline")
	}
	projects := make([]addon.Project, len(s.projects))
	for i, result := range s.projects {
		projects[i] = result.Project
	}
	return projects, nil
}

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
	u.press("down", "enter")
	u.requireSees("SODIUM", "All about api")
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
	u.requireSees("SODIUM", "managed")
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
	u.press("down", "enter")
	u.requireSees("SODIUM")
	u.requireIcon(false)
	if len(u.app.icons.asked)+len(u.app.icons.pictures) > 0 {
		t.Error("icons that nobody sees were fetched")
	}
}

func TestDefaultIconsStayWithoutTheProvider(t *testing.T) {
	u := newUserWithIcons(t)
	u.press("enter")
	if u.app.icons.draw(u.app.look.palette(), portrait{instance: "pack"}, image.Pt(12, 6)).Text == "" {
		t.Error("the instance has no icon")
	}
	u.requireSees("pack", "1.21.1 · fabric")
}

func TestLongListOfCardsScrolls(t *testing.T) {
	u := newUserWithIcons(t)
	for name := range strings.SplitSeq("abcdefghij", "") {
		u.shop.publish(addon.Mod, "mod-"+name, name+".jar")
	}
	u.press("down", "enter", "tab", "tab", "tab")
	for range len(u.shop.projects) - 1 {
		u.press("down")
	}
	u.requireSees("MOD-J")
	u.clickOn("MOD-I")
	if clicked, _ := u.app.browser.selected(); clicked.ID != "mod-i" {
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
	u.press("enter")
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
	u.clickOn("Change icon")
	u.send(tea.PasteMsg{Content: "'" + painting + "'"})
	u.press("enter", "enter")
	u.requireSees("'pack' has a new icon.")
	u.requireIcon(true)

	u.clickOn("Change icon")
	u.requireSees("Choose another image")
	u.clickOn("Use the default icon")
	u.requireSees("'pack' has the default icon again.")
	u.requireIcon(false)
}

func BenchmarkDrawIcons(b *testing.B) {
	app := New(Options{Messages: i18n.MessagesIn(i18n.English), Preferences: settings.Preferences{Icons: true}})
	app.resize(image.Pt(160, 45))
	app.openWindow(browserWindow)
	for i := range 40 {
		app.browser.results = append(app.browser.results, addon.Result{Key: addon.Key("modrinth:" + strconv.Itoa(i)), Description: strings.Repeat("words ", 30)})
	}
	for b.Loop() {
		app.draw()
	}
}
