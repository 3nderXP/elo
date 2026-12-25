package tui

import (
	"image"
	"image/color"
	"maps"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/picture"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// iconSizes are in cells, from the largest. A cell is twice as tall as it is wide.
var iconSizes = []image.Point{{32, 16}, {28, 14}, {24, 12}, {20, 10}, {16, 8}, {12, 6}, {10, 5}, {8, 4}, {6, 3}}

const (
	// fewestCards must be visible, or a list without icons shows more.
	fewestCards = 3
	// Below this, pictures side by side need no line between them.
	tallIcon = 4
)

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
	// chosen has the images of the user, which win over the others.
	chosen map[instance.Name]chosenIcon
	// drawn keeps the text, because drawing is slow compared to the rest of a window.
	drawn map[drawing]string
}

// chosenIcon has no picture while it is being read.
type chosenIcon struct {
	at      time.Time
	picture image.Image
}

type drawing struct {
	portrait   portrait
	size       image.Point
	background color.Color
}

func newIcons(run operations, isOn bool) *icons {
	return &icons{
		run: run, isOn: isOn, hasColor: true,
		pictures: map[addon.Key]image.Image{}, asked: map[addon.Key]bool{}, chosen: map[instance.Name]chosenIcon{}, drawn: map[drawing]string{},
	}
}

func (i *icons) adaptTo(profile colorprofile.Profile) { i.hasColor = profile >= colorprofile.ANSI256 }

// largest chooses the largest icon that fits in a space.
func (i *icons) largest(space image.Point) (size image.Point, fits bool) {
	at := slices.IndexFunc(iconSizes, func(size image.Point) bool { return size.X <= space.X && size.Y <= space.Y })
	if !i.areShown() || at < 0 {
		return image.Point{}, false
	}
	return iconSizes[at], true
}

// cards chooses the largest icons, up to a size, that leave enough cards visible. Without
// icons, or where space is short, a list of names is better.
func (i *icons) cards(id string, height, largest int) (cards widget.Cards, fits bool) {
	for _, size := range iconSizes {
		cards := widget.Cards{ID: id, Picture: size}
		if size.Y >= tallIcon {
			cards.Gap = 1
		}
		if i.areShown() && size.Y <= largest && cards.VisibleRows(height) >= fewestCards {
			return cards, true
		}
	}
	return widget.Cards{}, false
}

// grid shows every tile at once when it can, with the largest icons possible.
func (i *icons) grid(id string, tiles []widget.Tile, space image.Point) (grid widget.Grid, fits bool) {
	const largest = 10
	for _, size := range iconSizes {
		if size.Y > largest {
			continue
		}
		grid = widget.Grid{ID: id, Items: tiles, Picture: size}
		if total, visible := grid.Rows(space); i.areShown() && visible >= total {
			return grid, true
		}
	}
	grid.Picture = image.Pt(12, 6)
	_, visible := grid.Rows(space)
	return grid, i.areShown() && visible > 0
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
	return tea.Batch(i.request(wanted...), i.requestChosen(data.instances))
}

// requestChosen reads only the images that changed since the last time.
func (i *icons) requestChosen(instances []listedInstance) tea.Cmd {
	if !i.areShown() {
		return nil
	}
	var reading []tea.Cmd
	for _, listed := range instances {
		last := i.chosen[listed.Name]
		if last.at.Equal(listed.iconChosenAt) {
			continue
		}
		i.replaceChosen(listed.Name, chosenIcon{at: listed.iconChosenAt})
		if !listed.iconChosenAt.IsZero() {
			reading = append(reading, i.run.readPortrait(listed.Name, listed.iconChosenAt))
		}
	}
	return tea.Batch(reading...)
}

func (i *icons) receiveChosen(read portraitRead) {
	if i.chosen[read.instance].at.Equal(read.chosen.at) {
		i.replaceChosen(read.instance, read.chosen)
	}
}

func (i *icons) replaceChosen(name instance.Name, chosen chosenIcon) {
	i.chosen[name] = chosen
	maps.DeleteFunc(i.drawn, func(drawn drawing, _ string) bool { return drawn.portrait.instance == name })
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

// picture draws an icon only when somebody sees it.
func (i *icons) picture(palette theme.Palette, subject portrait, size image.Point) func() string {
	return func() string { return i.draw(palette, subject, size).Text }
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
	if chosen := i.chosen[subject.instance].picture; chosen != nil {
		return chosen
	}
	if arrived := i.pictures[subject.key]; arrived != nil {
		return arrived
	}
	if subject.instance != "" {
		return picture.ForInstance(string(subject.instance))
	}
	return picture.ForAddon(subject.kind)
}
