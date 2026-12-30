package tui

import (
	"cmp"
	"image"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	addButton     = "add"
	addonRow      = "addon"
	relationRow   = "relation"
	pinButton     = "pin"
	restoreButton = "download-again"
	adoptButton   = "adopt"
	turnButton    = "turn"
	albumButton   = "album"
)

// workshopPage is one instance: who it is, its addons, and the chosen one with what it needs.
type workshopPage struct {
	library
	opened openedInstance
	// name is of the instance that is still being read.
	name instance.Name
	// wanted is an addon to choose when the instance arrives.
	wanted addon.Key

	order       sorter[addon.Installed]
	preferences func() settings.Preferences
	related     related
	// rooted is the addon of the tree that has the cursor.
	rooted addon.File
}

func newWorkshopPage(s *board, run operations, preferences func() settings.Preferences) *workshopPage {
	made := &workshopPage{library: library{board: s, run: run}, order: addonSorter(s.text.Sorting), preferences: preferences}
	made.order.use(preferences().AddonOrder)
	return made
}

func (p *workshopPage) show(data loaded) {
	selected, _ := p.selected()
	if data.opened.Name != p.opened.Name {
		p.list(addonRow).choose(0)
	}
	p.data, p.opened = data, data.opened
	p.opened.addons = p.order.sort(data.opened.addons)
	p.list(addonRow).total = len(p.opened.addons)
	p.chooseAddon(selected.File)
	p.chooseWanted()
}

func (p *workshopPage) chooseWanted() {
	at := slices.IndexFunc(p.opened.addons, func(installed addon.Installed) bool { return installed.Key == p.wanted })
	if p.opened.Name == "" || p.wanted == "" {
		return
	}
	p.wanted = ""
	if at < 0 {
		return
	}
	p.list(addonRow).choose(at)
	p.focus = spot{addonRow, at}
}

// clear makes sure that nothing acts on the last instance while another loads.
func (p *workshopPage) clear() { p.opened = openedInstance{} }

// shown is what the page draws, which may still wait for its addons.
func (p *workshopPage) shown() listedInstance {
	at := slices.IndexFunc(p.data.instances, func(listed listedInstance) bool { return listed.Name == p.name })
	if p.opened.Name != "" || at < 0 {
		return p.opened.listedInstance
	}
	return p.data.instances[at]
}

func (p *workshopPage) selected() (addon.Installed, bool) {
	if len(p.opened.addons) == 0 {
		return addon.Installed{}, false
	}
	return p.opened.addons[max(0, min(p.list(addonRow).chosen(), len(p.opened.addons)-1))], true
}

// chooseAddon follows an addon to its new row. When it is gone, the one in its place is chosen.
func (p *workshopPage) chooseAddon(file addon.File) {
	row := p.rowOf(file)
	if row < 0 {
		row = max(0, min(p.list(addonRow).chosen(), len(p.opened.addons)-1))
	}
	p.list(addonRow).choose(row)
	if p.focus.id == addonRow {
		p.focus.index = row
	}
}

func (p *workshopPage) first() spot { return spot{id: p.play().id} }

func (p *workshopPage) keys() map[string]spot {
	return map[string]spot{"p": {id: playButton}, "a": {id: activateButton}, "s": {id: sortButton}, "delete": {id: removeButton}}
}

func (p *workshopPage) choiceAt(at spot) (choice, bool) {
	if at.id != sortButton {
		return choice{}, false
	}
	return p.order.choice(p.reorder), true
}

func (p *workshopPage) reorder() response {
	p.opened.addons = p.order.sort(p.opened.addons)
	p.list(addonRow).choose(0)
	chosen := p.preferences()
	chosen.AddonOrder = p.order.id()
	return prefer(chosen)
}

func (p *workshopPage) use(at spot) response {
	switch at.id {
	case addonRow:
		return p.goToAddon()
	case relationRow:
		return p.openRelation(at.index)
	case addButton:
		return response{effect: browse(browseRequested{target: p.opened.Name})}
	case moreButton:
		if p.opened.Name == "" {
			return response{}
		}
		return response{overlay: newMoreWindow(p.run, p.opened, p.data.waitsForMinecraft)}
	case pinButton, restoreButton, adoptButton, turnButton, removeButton, albumButton:
		return p.useAddon(at.id)
	}
	return p.useInstance(p.opened.listedInstance, at.id)
}

func (p *workshopPage) useAddon(id string) response {
	selected, found := p.selected()
	if !found {
		return response{}
	}
	name := p.opened.Name
	switch id {
	case removeButton:
		return response{operation: p.run.removeAddon(name, selected)}
	case turnButton:
		return p.turnAddon(selected)
	case pinButton:
		return response{operation: p.run.pin(name, selected)}
	case adoptButton:
		return response{operation: p.run.adopt(name, selected.File)}
	case restoreButton:
		return installOrAsk(p.text, p.run, addon.Order{Instance: name, Addon: selected.Slug}, selected.File.Type)
	case albumButton:
		return p.albums.open(selected.Key, selected.Name)
	}
	return response{}
}

func (p *workshopPage) turnAddon(selected addon.Installed) response {
	if selected.File.IsOff() {
		return response{operation: p.run.turnOn(p.opened.Name, selected.File)}
	}
	return response{operation: p.run.turnOff(p.opened.Name, selected.File)}
}

// goToAddon goes on to what can be done with the addon.
func (p *workshopPage) goToAddon() response {
	next := spot{id: p.addonButtons()[0].id}
	if !p.isNarrow() {
		return response{focus: next}
	}
	return response{overlay: &aloneWindow{
		heading: p.text.Workshop.Selected, start: next, act: p.use,
		subject: func(b brush, size image.Point) subject {
			selected, _ := p.selected()
			return p.subjectOf(b, selected, size)
		},
	}}
}

func (p *workshopPage) tip(at spot) tip {
	switch at.id {
	case addonRow, pinButton, adoptButton, turnButton, restoreButton:
		return tip{p.text.Interface.Addons, p.text.Tips.AddonStates}
	case relationRow:
		return tip{p.text.Workshop.Relations, p.text.Tips.Relations}
	}
	return p.tipOfInstance(p.shown(), at)
}

// draw goes from the instance to its addons, and from them to the chosen one. Each column has the
// actions of its subject at the bottom.
func (p *workshopPage) draw(b brush, size image.Point) widget.Block {
	shown := p.shown()
	more := button{id: moreButton, symbol: moreSymbol, label: p.text.Pages.More}
	if size.X >= wide {
		const least, most, share = 30, 38, 25
		first, side := max(least, min(size.X*share/100, most)), sideWidth(size.X)
		return widget.Row(gutter,
			p.drawInstance(b, shown, image.Pt(first, size.Y), p.activation(shown), more),
			p.drawAddons(b, image.Pt(size.X-first-side-2*gutter, size.Y), true),
			p.drawAddon(b, image.Pt(side, size.Y)),
		)
	}
	if size.X < narrow {
		banner := p.drawBanner(b, shown, size.X, button{id: addButton, symbol: createSymbol, label: p.text.Workshop.AddAddons}, more)
		return widget.Stack(banner, p.drawAddons(b, image.Pt(size.X, size.Y-sizeOf(banner).Y), false))
	}
	banner, side := p.drawBanner(b, shown, size.X, p.activation(shown), more), sideWidth(size.X)
	height := size.Y - sizeOf(banner).Y
	return widget.Stack(banner, widget.Row(gutter,
		p.drawAddons(b, image.Pt(size.X-side-gutter, height), true),
		p.drawAddon(b, image.Pt(side, height)),
	))
}

func (p *workshopPage) drawAddons(b brush, size image.Point, canAdd bool) widget.Block {
	space, installed := inside(size), p.opened.addons
	heading, actions := b.titled(p.text.Workshop.Addons(len(installed)), p.order.label(), space.X), widget.Text("")
	if canAdd {
		actions = b.row(space.X, button{id: addButton, symbol: createSymbol, label: p.text.Workshop.AddAddons, takesSpare: true}, p.order.button())
	}
	const enoughForHeading = 6
	if space.Y < enoughForHeading {
		heading = widget.Text("")
	}
	rows := image.Pt(space.X, space.Y-heightOf(heading)-heightOf(actions))
	content := p.drawRows(b, rows)
	if heading.Text != "" {
		content = widget.Stack(heading, content)
	}
	if actions.Text != "" {
		content = apart(content, actions, space.Y)
	}
	return b.wellOf(content, size)
}

func (p *workshopPage) drawRows(b brush, space image.Point) widget.Block {
	if p.opened.problem != nil {
		return widget.Text("\n" + ink(b.Alert).Render(wrap(explain.Error(p.opened.problem, p.text), space.X, space.Y-1)))
	}
	if p.opened.Name != "" && len(p.opened.addons) == 0 {
		return widget.Text("\n" + b.quiet(wrap(p.text.Workshop.NoAddons, space.X, space.Y-1)))
	}
	icon := p.listIcon(space.Y)
	return p.rows(b, addonRow, space, len(p.opened.addons), icon.Y, p.addonRow(b, icon))
}

// addonRow shows what is unusual before where the addon came from, so it stands out.
func (p *workshopPage) addonRow(b brush, iconSize image.Point) rowDrawing {
	return func(index, width int, isChosen bool) []string {
		shown, face, name := p.opened.addons[index], b.well, b.title
		if shown.File.IsOff() {
			name = b.quiet
		}
		if isChosen {
			face, name = b.lifted, b.subject
		}
		state := p.badge(b, shown)
		if state == "" && iconSize == rowIcon {
			state = b.quiet(p.origin(shown))
		}
		return beside(p.small(portraitOfAddon(shown), iconSize, face), width, iconSize.Y,
			name(shown.Name), b.quiet(cmp.Or(shown.ReleaseNumber, "-")+" · "+kindName(shown.File.Type, p.text)), state)
	}
}

func portraitOfAddon(shown addon.Installed) portrait {
	return portrait{key: shown.Key, kind: shown.File.Type}
}

// badge is what the user should notice about an installed addon, or empty.
func (p *workshopPage) badge(b brush, shown addon.Installed) string {
	state := explain.InstalledState(shown, p.text)
	switch {
	case shown.State != addon.Missing && shown.File.IsOff():
		return b.quiet(deactivateSymbol + " " + state)
	case shown.State == addon.Missing, shown.State == addon.Modified:
		return ink(b.Alert).Bold(true).Render(warningSymbol + " " + state)
	case shown.State == addon.External:
		return b.quiet(externalSymbol + " " + state)
	case shown.IsPinned:
		return ink(b.Structure).Render(pinSymbol + " " + state)
	}
	return ""
}

func (p *workshopPage) drawAddon(b brush, size image.Point) widget.Block {
	selected, found := p.selected()
	if !found {
		return b.wellOf(widget.Text(b.heading(p.text.Workshop.Selected)), size)
	}
	space := inside(size)
	return b.wellOf(p.drawSubject(b, p.subjectOf(b, selected, space), space), size)
}

// subjectOf has the details of the chosen addon, in the same order as the column of the instance.
func (p *workshopPage) subjectOf(b brush, selected addon.Installed, space image.Point) subject {
	state := cmp.Or(p.badge(b, selected), b.quiet(acceptSymbol+" "+explain.InstalledState(selected, p.text)))
	lines := []string{b.quiet(cmp.Or(selected.ReleaseNumber, "-") + " · " + kindName(selected.File.Type, p.text)), state}
	if selected.State != addon.Missing {
		lines = append(lines, b.quiet(p.text.Replicas.Size(selected.Size)))
	}
	branches, choose := p.branches(selected)
	return subject{
		portrait: portraitOfAddon(selected), name: selected.Name, lines: lines,
		about: p.reason(selected), note: selected.File.Name,
		relations: p.text.Workshop.Relations, branches: branches, alone: p.text.Pages.NeedsNothing, chooseBranch: choose,
		actions: b.addonActions(p.albums.has(selected.Key), space, p.addonButtons()...),
	}
}

func (p *workshopPage) addonButtons() []button {
	selected, _ := p.selected()
	remove := button{id: removeButton, symbol: closeSymbol, label: p.text.Interface.Remove, weight: danger}
	turnOff := button{id: turnButton, symbol: deactivateSymbol, label: p.text.Switch.TurnOff}
	first := button{id: pinButton, symbol: pinSymbol, label: p.text.Workshop.Pin, isExtra: true}
	switch {
	case selected.State == addon.Missing && selected.Key.IsLocal():
		return []button{remove}
	case selected.State == addon.Missing:
		return []button{{id: restoreButton, symbol: fileSymbol, label: p.text.Workshop.DownloadAgain}, remove}
	case selected.File.IsOff():
		return []button{{id: turnButton, symbol: activateSymbol, label: p.text.Switch.TurnOn}, remove}
	case selected.State == addon.External:
		first = button{id: adoptButton, symbol: acceptSymbol, label: p.text.Workshop.Adopt}
	case selected.Key.IsLocal(), selected.State != addon.Managed:
		return []button{turnOff, remove}
	case selected.IsPinned:
		first.label = p.text.Workshop.Unpin
	}
	return []button{first, turnOff, remove}
}

// reason tells why an addon is there, which matters before removing it.
func (p *workshopPage) reason(selected addon.Installed) string {
	if why := explain.WhyOff(selected.Record, p.text.Switch); why != "" {
		return why
	}
	var users []string
	for _, user := range p.usersOf(selected.File) {
		users = append(users, p.addonIn(user).Name)
	}
	if len(users) > 0 {
		return p.text.Workshop.NeededBy(strings.Join(users, ", "))
	}
	return p.origin(selected)
}

func (p *workshopPage) origin(selected addon.Installed) string {
	if selected.State == addon.External {
		return p.text.Workshop.AddedByHand
	}
	if selected.Origin == addon.Needed && p.related.needs != nil && len(p.usersOf(selected.File)) == 0 {
		return p.text.Workshop.NotNeeded
	}
	return map[addon.Origin]string{
		addon.Chosen:      p.text.Workshop.ChosenByYou,
		addon.FromModpack: p.text.Workshop.FromModpack,
		addon.Needed:      p.text.Workshop.CameWithAnother,
	}[selected.Origin]
}

// installOrAsk asks for what Elo cannot guess about a shader.
func installOrAsk(text i18n.Messages, run operations, order addon.Order, kind addon.Type) response {
	if kind == addon.Shader {
		return response{overlay: newShaderForm(text, run, order)}
	}
	return response{operation: run.install(order)}
}

// relate finds what the addons of the open instance need, when something changed.
func (p *workshopPage) relate() tea.Cmd {
	if p.opened.Name == "" || p.related.isAbout(p.opened) {
		return nil
	}
	p.related = related{instance: p.opened.Name, addons: p.opened.addons, needs: p.related.needs}
	return p.run.relate(p.opened)
}
