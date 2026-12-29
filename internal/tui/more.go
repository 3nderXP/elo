package tui

import (
	"image"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const moreRow = "more-row"

// entry is a row of a menu.
type entry struct {
	symbol string
	label  string
	tip    string
	// isDangerous is for what cannot be undone, which has another color.
	isDangerous bool
	choose      func() response
}

type entries struct {
	title string
	items []entry
}

// moreWindow has everything else that can be done with an instance, by what the user wants.
type moreWindow struct {
	heading string
	groups  []entries
}

// offerMore reads the instance first, because only some actions make sense for each one.
func (o operations) offerMore(listed listedInstance, waits bool) tea.Cmd {
	return func() tea.Msg { return offered{window: newMoreWindow(o, o.inspect(listed), waits)} }
}

func newMoreWindow(run operations, opened openedInstance, waits bool) *moreWindow {
	options := moreOptions{run: run, opened: opened, waits: waits}
	text := run.text
	groups := []entries{
		{text.Workshop.Update, options.updates()}, {text.Pages.Repair, options.repairs()}, {text.Pages.Organize, options.organizing()},
	}
	return &moreWindow{
		heading: string(opened.Name) + " · " + text.Pages.MoreOptions,
		groups:  slices.DeleteFunc(groups, func(group entries) bool { return len(group.items) == 0 }),
	}
}

// moreOptions knows which actions an instance has.
type moreOptions struct {
	run    operations
	opened openedInstance
	waits  bool
}

func starting(work tea.Cmd) func() response {
	return func() response { return response{operation: work} }
}

func showing(window func() overlay) func() response {
	return func() response { return response{overlay: window()} }
}

func (m moreOptions) has(state addon.State) bool {
	return slices.ContainsFunc(m.opened.addons, func(installed addon.Installed) bool { return installed.State == state })
}

func (m moreOptions) updates() []entry {
	text, tips, name := m.run.text, m.run.text.Tips, m.opened.Name
	var items []entry
	if m.has(addon.Managed) {
		items = append(items, entry{symbol: repeatSymbol, label: text.Workshop.UpdateAddons, tip: tips.UpdateAddons, choose: starting(m.run.findUpdates(name))})
	}
	if m.opened.modpack.Modpack != "" {
		items = append(items, entry{symbol: packSymbol, label: text.Workshop.UpdateModpack, tip: tips.UpdateModpack, choose: m.updateModpack})
	}
	return append(items,
		entry{symbol: fileSymbol, label: text.Workshop.AddModpackFile, tip: tips.AddModpackFile, choose: showing(func() overlay { return newPackFileForm(text, m.run, name) })},
		entry{symbol: blockSymbol, label: text.Workshop.ChangeVersion, tip: tips.ChangeVersion, choose: showing(func() overlay { return newVersionForm(text, m.run, m.opened.Instance) })},
	)
}

func (m moreOptions) repairs() []entry {
	text, tips, name := m.run.text.Workshop, m.run.text.Tips, m.opened.Name
	var items []entry
	if len(m.opened.addons) > 0 {
		items = append(items, entry{symbol: searchSymbol, label: text.CheckProblems, tip: tips.CheckProblems, choose: starting(m.run.check(name))})
	}
	if m.has(addon.External) {
		items = append(items, entry{symbol: acceptSymbol, label: text.Recognize, tip: tips.Recognize, choose: starting(m.run.recognize(name))})
	}
	if len(m.opened.addons) > 0 {
		items = append(items, entry{symbol: cleanSymbol, label: text.CleanUp, tip: tips.CleanUp, choose: starting(m.run.cleanUp(name))})
	}
	if m.opened.canUndo {
		items = append(items, entry{symbol: restoreSymbol, label: text.UndoLast, tip: tips.UndoLast, choose: starting(m.run.undo(name))})
	}
	return items
}

func (m moreOptions) organizing() []entry {
	text, tips, name := m.run.text, m.run.text.Tips, m.opened.Name
	return []entry{
		m.activation(),
		{symbol: pictureSymbol, label: text.Workshop.ChangeIcon, tip: tips.ImageFile, choose: m.changeIcon},
		{symbol: copySymbol, label: text.Replicas.Duplicate, tip: tips.Duplicate, choose: showing(func() overlay { return newDuplicateForm(text, m.run, name) })},
		{symbol: exportSymbol, label: text.Exports.Export, tip: tips.Export, choose: showing(func() overlay { return newExportPicker(text, m.run, m.opened.Instance) })},
		{symbol: closeSymbol, label: text.Interface.RemoveInstance, tip: text.Interface.ConfirmRemoval(string(name)), isDangerous: true, choose: starting(m.run.remove(name))},
	}
}

// activation is also here for the smallest terminals, which have no button for it.
func (m moreOptions) activation() entry {
	text, tips := m.run.text, m.run.text.Tips
	switch {
	case m.waits:
		return entry{symbol: folderSymbol, label: text.Folders.Choose, tip: text.Folders.WaitingPurpose, choose: starting(m.run.changeFolder)}
	case m.opened.Active:
		return entry{symbol: deactivateSymbol, label: text.Interface.Deactivate, tip: tips.Deactivate, choose: starting(m.run.deactivate)}
	}
	return entry{symbol: activateSymbol, label: text.Interface.Activate, tip: tips.Activate, choose: starting(m.run.activate(m.opened.Name))}
}

// updateModpack asks for a file when the modpack did not come from a provider.
func (m moreOptions) updateModpack() response {
	if !modpack.IsFromProvider(m.opened.modpack) {
		return response{overlay: newPackUpdateForm(m.run.text, m.run, m.opened.Name)}
	}
	return response{operation: m.run.updatePack(modpack.UpdateOrder{Instance: m.opened.Name})}
}

// changeIcon asks what to do only when there is something to undo.
func (m moreOptions) changeIcon() response {
	text, name := m.run.text, m.opened.Name
	another := response{overlay: newIconForm(text, m.run, name)}
	if m.opened.iconChosenAt.IsZero() {
		return another
	}
	options := []string{text.Workshop.AnotherImage, text.Workshop.DefaultIcon}
	return response{overlay: newPicker(text.Workshop.ChangeIcon, options, 0, func(position int) response {
		if position == 0 {
			return another
		}
		return response{operation: m.run.removeIcon(name)}
	})}
}

func (w *moreWindow) title() string { return w.heading }

func (w *moreWindow) first() spot { return spot{id: moreRow} }

func (w *moreWindow) leave() response { return response{} }

func (w *moreWindow) all() []entry {
	var all []entry
	for _, group := range w.groups {
		all = append(all, group.items...)
	}
	return all
}

func (w *moreWindow) use(at spot) response { return w.all()[at.index].choose() }

// draw has a card for each group, and below them what the chosen one does. The rows are farther
// from each other where there is space.
func (w *moreWindow) draw(b brush, size image.Point) widget.Block {
	const columnWidth, explanation = 32, 4
	columns := 1
	for fitting := 2; fitting <= len(w.groups); fitting++ {
		if fitting*columnWidth+(fitting-1)*gutter <= size.X {
			columns = fitting
		}
	}
	if columns == 1 {
		return w.drawInOneColumn(b, size)
	}
	groups := func(isAiry bool) widget.Block { return w.drawGroups(b, columns, columnWidth, isAiry) }
	explained := func(isAiry bool) func() widget.Block {
		return func() widget.Block {
			content := groups(isAiry)
			width := sizeOf(content).X
			words := wrap(strings.ReplaceAll(w.all()[w.chosen(b)].tip, "\n\n", " "), width-2*padding, explanation)
			return widget.Stack(content, b.wellOf(widget.Text(b.quiet(words)), image.Pt(width, explanation+edges)))
		}
	}
	return largest(size.Y, explained(true), explained(false),
		func() widget.Block { return groups(true) }, func() widget.Block { return groups(false) })
}

func (w *moreWindow) chosen(b brush) int { return max(0, min(b.focus.index, len(w.all())-1)) }

func (w *moreWindow) drawGroups(b brush, columns, width int, isAiry bool) widget.Block {
	var cards []widget.Block
	index, inner := 0, width-2*padding
	for _, group := range w.groups {
		title := widget.Text(b.heading(fit(group.title, inner)))
		cards = append(cards, b.boxOf(widget.Stack(title, b.entryRows(moreRow, index, group.items, inner, isAiry)), width))
		index += len(group.items)
	}
	content := widget.Row(gutter, cards[:columns]...)
	for _, card := range cards[columns:] {
		content = widget.Stack(content, card)
	}
	return content
}

func (w *moreWindow) drawInOneColumn(b brush, size image.Point) widget.Block {
	const widest = 40
	all := w.all()
	fitting := min(len(all), size.Y)
	first := max(0, min(w.chosen(b)-fitting/2, len(all)-fitting))
	return b.entryRows(moreRow, first, all[first:first+fitting], min(widest, size.X), false)
}

// entryRows has half of a row around each item where it is airy, so it is easy to click.
func (b brush) entryRows(id string, first int, items []entry, width int, isAiry bool) widget.Block {
	var rows []widget.Block
	isAt := func(i int) bool { return i >= 0 && i < len(items) && b.has(id, first+i) }
	for i, item := range items {
		if isAiry {
			rows = append(rows, b.halfRow(isAt(i-1), isAt(i), width))
		}
		rows = append(rows, b.entryRow(id, first+i, item, width))
	}
	if !isAiry {
		return widget.Stack(rows...)
	}
	block := widget.Stack(append(rows, b.halfRow(isAt(len(items)-1), false, width))...)
	for i := range block.Targets {
		block.Targets[i].Area.Min.Y--
	}
	return block
}

// halfRow belongs to the chosen item above or below it.
func (b brush) halfRow(isBelow, isAbove bool, width int) widget.Block {
	switch {
	case isBelow:
		return widget.Text(b.edge("▀", width, b.Selection, b.well))
	case isAbove:
		return widget.Text(b.edge("▄", width, b.Selection, b.well))
	}
	return widget.Text(strings.Repeat(" ", width))
}

func (b brush) entryRow(id string, index int, item entry, width int) widget.Block {
	style, marker := ink(b.Text), "  "
	if item.isDangerous {
		style = ink(b.Alert)
	}
	if b.has(id, index) {
		style, marker = ink(b.Ink).Background(b.Selection).Bold(true), "▸ "
	}
	return widget.Block{
		Text:    style.Render(fit(marker+item.symbol+" "+item.label, width)),
		Targets: []widget.Target{{ID: id, Index: index, Area: image.Rect(0, 0, width, 1)}},
	}
}
