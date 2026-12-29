package tui

import (
	"fmt"
	"image"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/picture"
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
}

// chosenIcon has no picture while it is being read.
type chosenIcon struct {
	at      time.Time
	picture image.Image
}

func newIcons(run operations, isOn bool) *icons {
	return &icons{
		run: run, isOn: isOn, hasColor: true,
		pictures: map[addon.Key]image.Image{}, asked: map[addon.Key]bool{}, chosen: map[instance.Name]chosenIcon{},
	}
}

func (i *icons) adaptTo(profile colorprofile.Profile) { i.hasColor = profile >= colorprofile.ANSI256 }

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
		i.chosen[listed.Name] = chosenIcon{at: listed.iconChosenAt}
		if !listed.iconChosenAt.IsZero() {
			reading = append(reading, i.run.readPortrait(listed.Name, listed.iconChosenAt))
		}
	}
	return tea.Batch(reading...)
}

func (i *icons) receiveChosen(read portraitRead) {
	if i.chosen[read.instance].at.Equal(read.chosen.at) {
		i.chosen[read.instance] = read.chosen
	}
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
	return arrived.next
}

// settle lets what did not arrive be asked for again.
func (i *icons) settle(settled iconsSettled) {
	for _, one := range settled.wanted {
		delete(i.asked, one.Key)
	}
}

// nameOf is another one for each picture, so the one that arrives replaces the default.
func (i *icons) nameOf(subject portrait) string {
	if chosen := i.chosen[subject.instance].picture; chosen != nil {
		return fmt.Sprintf("%p", chosen)
	}
	if arrived := i.pictures[subject.key]; arrived != nil {
		return fmt.Sprintf("%p", arrived)
	}
	return "default/" + string(subject.instance) + "/" + string(subject.kind)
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
