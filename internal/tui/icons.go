package tui

import (
	"image"
	"image/color"
	"maps"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/picture"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// Sizes of the icons, in cells. A cell is twice as tall as it is wide.
var (
	smallIcon  = image.Pt(4, 2)
	mediumIcon = image.Pt(6, 3)
	largeIcon  = image.Pt(12, 6)
)

// fewestCards must be visible, or a list without icons shows more.
const fewestCards = 3

// portrait is what an icon stands for. Without a picture for the key, the instance or
// the kind of addon chooses a default one.
type portrait struct {
	key      addon.Key
	instance instance.Name
	kind     addon.Type
}

func portraitOf(listed instance.Instance) portrait {
	return portrait{key: addon.Key(listed.ModpackSource), instance: listed.Name}
}

// icons has the pictures that arrived. A nil one belongs to a project without an icon.
type icons struct {
	run      operations
	isOn     bool
	hasColor bool
	pictures map[addon.Key]image.Image
	asked    map[addon.Key]bool
	// drawn keeps the text, because drawing is slow compared to the rest of a window.
	drawn map[drawing]string
}

type drawing struct {
	portrait   portrait
	size       image.Point
	background color.Color
}

func newIcons(run operations, isOn bool) *icons {
	return &icons{
		run: run, isOn: isOn, hasColor: true,
		pictures: map[addon.Key]image.Image{}, asked: map[addon.Key]bool{}, drawn: map[drawing]string{},
	}
}

func (i *icons) adaptTo(profile colorprofile.Profile) { i.hasColor = profile >= colorprofile.ANSI256 }

// cards chooses the largest of some sizes that shows enough cards. Without icons, or
// where space is short, a list of names is better.
func (i *icons) cards(id string, height int, sizes ...image.Point) (cards widget.Cards, size image.Point, fits bool) {
	for _, size := range sizes {
		cards := widget.Cards{ID: id, Height: size.Y}
		if i.areShown() && cards.VisibleRows(height) >= fewestCards {
			return cards, size, true
		}
	}
	return widget.Cards{}, image.Point{}, false
}

func (i *icons) areShown() bool { return i.isOn && i.hasColor }

// request fetches the icons that nobody asked for yet.
func (i *icons) request(wanted ...icon.Wanted) tea.Cmd {
	if !i.areShown() {
		return nil
	}
	var missing []icon.Wanted
	for _, one := range wanted {
		if _, arrived := i.pictures[one.Key]; arrived || i.asked[one.Key] || one.Key == "" || one.Key.IsLocal() {
			continue
		}
		i.asked[one.Key] = true
		missing = append(missing, one)
	}
	if len(missing) == 0 {
		return nil
	}
	return i.run.fetchIcons(missing)
}

func (i *icons) requestKeys(keys []addon.Key) tea.Cmd {
	wanted := make([]icon.Wanted, len(keys))
	for n, key := range keys {
		wanted[n] = icon.Wanted{Key: key}
	}
	return i.request(wanted...)
}

func (i *icons) requestInstalled(data loaded) tea.Cmd {
	var wanted []icon.Wanted
	for _, listed := range data.instances {
		wanted = append(wanted, icon.Wanted{Key: addon.Key(listed.ModpackSource)})
	}
	for _, installed := range data.opened.addons {
		wanted = append(wanted, icon.Wanted{Key: installed.Key})
	}
	return i.request(wanted...)
}

func (i *icons) requestResults(results []addon.Result) tea.Cmd {
	wanted := make([]icon.Wanted, len(results))
	for n, result := range results {
		wanted[n] = icon.Wanted{Key: result.Key, Address: result.IconAddress}
	}
	return i.request(wanted...)
}

func (i *icons) receive(arrived iconArrived) tea.Cmd {
	i.pictures[arrived.key] = arrived.picture
	maps.DeleteFunc(i.drawn, func(drawn drawing, _ string) bool { return drawn.portrait.key == arrived.key })
	return arrived.next
}

// settle lets what did not arrive be asked for again.
func (i *icons) settle(settled iconsSettled) {
	for _, one := range settled.wanted {
		delete(i.asked, one.Key)
	}
}

// draw returns nothing when the icons are not shown.
func (i *icons) draw(palette theme.Palette, subject portrait, size image.Point) widget.Block {
	if !i.areShown() {
		return widget.Text("")
	}
	wanted := drawing{portrait: subject, size: size, background: palette.Panel}
	text, found := i.drawn[wanted]
	if !found {
		text = picture.Draw(i.pictureOf(subject), size, palette.Panel)
		i.drawn[wanted] = text
	}
	return widget.Text(text)
}

func (i *icons) pictureOf(subject portrait) image.Image {
	if arrived := i.pictures[subject.key]; arrived != nil {
		return arrived
	}
	if subject.instance != "" {
		return picture.ForInstance(string(subject.instance))
	}
	return picture.ForAddon(subject.kind)
}
