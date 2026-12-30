//go:build unix

package tui

import (
	"image"
	"slices"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/tui/motion"
	"github.com/3nderXP/elo/internal/tui/widget"
)

func (u *user) album() *albumWindow {
	u.Helper()
	opened, isOpen := u.app.overlay.(*albumWindow)
	if !isOpen {
		u.Fatalf("the album is not open:\n%s", u.screen())
	}
	return opened
}

func TestAlbumGoesAround(t *testing.T) {
	u := openScreen(t, "album")
	at := func(want int, how string) {
		t.Helper()
		if got := u.album().shown; got != want || u.app.focus != (spot{pictureRow, want}) {
			t.Errorf("%s shows the picture %d with the focus at %v, want %d", how, got, u.app.focus, want)
		}
	}
	u.requireSees("SODIUM · Gallery", "Picture 1")
	u.press("left")
	at(2, "left at the first one")
	u.press("right")
	at(0, "right at the last one")
	u.choose(pictureArrow, 1)
	at(1, "the arrow on the right")
	u.requireSees("Picture 2")
	u.choose(pictureArrow, 0)
	at(0, "the arrow on the left")
	u.choose(pictureRow, 2)
	at(2, "a click on the third one")
	u.press("esc")
	if u.app.overlay != nil || u.app.focus.id != albumButton {
		t.Errorf("esc went to %v", u.app.focus)
	}
}

// TestAlbumSendsAPictureOnce is about terminals with real pictures, which forget what leaves the view.
func TestAlbumSendsAPictureOnce(t *testing.T) {
	u := newFurnishedUser(t)
	u.send(tea.WindowSizeMsg{Width: 136, Height: 40})
	u.send(kitty)
	screens["album"](u)
	large := func() (shown, hidden []image.Image) {
		for _, one := range u.app.View().Images {
			switch {
			case one.Width < 60:
			case one.Clip.Empty():
				hidden = append(hidden, one.Image)
			default:
				shown = append(shown, one.Image)
			}
		}
		return shown, hidden
	}
	first, _ := large()
	u.press("right")
	second, hidden := large()
	if len(first) != 1 || len(second) != 1 || first[0] == second[0] {
		t.Fatalf("the album went from %d pictures to %d", len(first), len(second))
	}
	if !slices.Contains(hidden, first[0]) {
		t.Error("the terminal forgets the picture that was there before")
	}
	u.press("esc")
	if shown, hidden := large(); len(shown)+len(hidden) > 0 {
		t.Errorf("%d pictures stay after the album", len(shown)+len(hidden))
	}
}

func TestAlbumSlides(t *testing.T) {
	u := openScreen(t, "album")
	u.app.preferences.Animated = true
	before := u.app.draw()
	u.app.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	steps := 0
	for ; u.album().isMoving() && steps < 1000; steps++ {
		u.requireFits(tea.WindowSizeMsg{Width: 136, Height: 40})
		u.app.advance(frame{time.Now().Add(-motion.Frame)})
	}
	if spent := time.Duration(steps) * motion.Frame; steps < 2 || spent > 500*time.Millisecond {
		t.Errorf("the pictures moved for %v", spent)
	}
	if u.app.draw() == before {
		t.Error("the picture is the same")
	}
}

func TestAddonIsInstalledFromItsAlbum(t *testing.T) {
	u := openScreen(t, "addons")
	u.use(albumButton)
	u.use(installButton)
	u.requireReads("Install in second?")
	u.press("enter")
	u.requireFile("second", "mods/sodium.jar", true)
}

func TestInstalledAddonHasItsAlbum(t *testing.T) {
	u := openScreen(t, "instance")
	u.chooseAddon("SODIUM")
	u.use(albumButton)
	u.requireSees("SODIUM · Gallery")
	u.press("esc")
	u.requireChosen("SODIUM")
	u.chooseAddon("API")
	if u.offers(albumButton) {
		t.Error("there is a button for an addon without pictures")
	}
}

func TestAlbumComesBackToTheAddonInANarrowTerminal(t *testing.T) {
	u := openScreen(t, "addons")
	u.send(tea.WindowSizeMsg{Width: 60, Height: 24})
	u.app.focusOn(spot{resultRow, 1})
	u.press("enter")
	alone, isAlone := u.app.overlay.(*aloneWindow)
	if !isAlone {
		t.Fatalf("the addon has no dialog of its own:\n%s", u.screen())
	}
	u.use(albumButton)
	u.album()
	u.press("esc")
	if u.app.overlay != overlay(alone) || u.app.focus.id != albumButton {
		t.Errorf("went to %T, at %v", u.app.overlay, u.app.focus)
	}
	u.press("esc")
	if u.app.overlay != nil {
		t.Error("the addon did not close")
	}
}

func TestAlbumNeedsPicturesThatCanBeRecognized(t *testing.T) {
	u := openScreen(t, "addons")
	if !u.offers(albumButton) {
		t.Errorf("there are pictures, and no button:\n%s", u.screen())
	}
	u.send(tea.ColorProfileMsg{Profile: colorprofile.ANSI})
	if u.offers(albumButton) {
		t.Error("there is a button where nobody would recognize a picture")
	}
	u.send(kitty)
	if !u.offers(albumButton) {
		t.Error("the terminal shows pictures, and there is no button")
	}
}

func TestPictureThatDoesNotArriveLeavesTheAlbumWorking(t *testing.T) {
	u := openScreen(t, "addons")
	delete(u.shop.contents, "icon:sodium-picture-0")
	u.use(albumButton)
	if u.album().photograph(0) != nil {
		t.Error("the picture arrived")
	}
	u.press("right")
	if u.album().photograph(1) == nil {
		t.Error("the other pictures did not arrive")
	}
	u.use(widget.CloseButton)
	if u.app.overlay != nil {
		t.Error("the album did not close")
	}
}

func TestAlbumHasTheShapeOfAScreen(t *testing.T) {
	u := openScreen(t, "album")
	for _, space := range []image.Point{{100, 20}, {40, 40}, {200, 50}} {
		size := u.album().fitted(space)
		if size.X > space.X || size.Y > space.Y || size.X*9 > (size.Y+1)*2*16 || size.X*9 < (size.Y-1)*2*16 {
			t.Errorf("%v has a picture with %v", space, size)
		}
	}
}
