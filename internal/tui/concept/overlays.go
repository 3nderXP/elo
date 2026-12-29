package concept

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

type overlay int

const (
	noOverlay overlay = iota
	moreOverlay
	playOverlay
	questionOverlay
	orderOverlay
	formOverlay
	addonOverlay // the column of an addon, where there is no space for it
	tipOverlay
)

// question is asked before what cannot be undone.
type question struct {
	title  string
	text   string
	detail string
	label  string
	accept func()
}

// form creates an instance.
type form struct {
	name    string
	version string
	problem string
}

// tip explains what has the focus.
type tip struct{ title, text string }

func (c *Concept) tip() tip {
	text, tips := c.text, c.text.Tips
	switch c.focus.id {
	case playButton:
		return tip{text.Interface.Play, tips.Play}
	case activateButton:
		if c.selected().name == c.active {
			return tip{text.Interface.Deactivate, tips.Deactivate}
		}
		return tip{text.Interface.Activate, tips.Activate}
	case captureButton:
		return tip{text.Replicas.FromMinecraft, tips.FromMinecraft}
	case importButton:
		return tip{text.Interface.Import, tips.Import}
	case addonRow, pinButton, adoptButton, restoreButton:
		return tip{text.Interface.Addons, tips.AddonStates}
	case relationRow:
		return tip{text.Workshop.Relations, tips.Relations}
	case addHereButton:
		return tip{text.Browser.AddHere, tips.AddHere}
	case secretButton:
		return tip{text.Gifts.Code, text.Gifts.Purpose + "."}
	}
	return tip{}
}

type choice struct {
	symbol string
	label  string
	tip    string
	// isDangerous is for what cannot be undone, which has another color.
	isDangerous bool
}

type choices struct {
	title string
	items []choice
}

// moreChoices has everything that is not on the screen, by what the user wants to do.
func (c *Concept) moreChoices() []choices {
	text, tips := c.text.Workshop, c.text.Tips
	return []choices{
		{text.Update, []choice{
			{symbol: "↻", label: text.UpdateAddons, tip: tips.UpdateAddons},
			{symbol: "▥", label: text.UpdateModpack, tip: tips.UpdateModpack},
			{symbol: "↓", label: text.AddModpackFile, tip: tips.AddModpackFile},
			{symbol: "▣", label: text.ChangeVersion, tip: tips.ChangeVersion},
		}},
		{c.text.Concept.Repair, []choice{
			{symbol: "⌕", label: text.CheckProblems, tip: tips.CheckProblems},
			{symbol: "✓", label: text.Recognize, tip: tips.Recognize},
			{symbol: "≡", label: text.CleanUp, tip: tips.CleanUp},
			{symbol: "↺", label: text.UndoLast, tip: tips.UndoLast},
		}},
		{c.text.Concept.Organize, []choice{
			{symbol: "◩", label: text.ChangeIcon, tip: tips.ImageFile},
			{symbol: "⧉", label: c.text.Replicas.Duplicate, tip: tips.Duplicate},
			{symbol: "↑", label: c.text.Exports.Export, tip: tips.Export},
			{symbol: "✕", label: c.text.Interface.RemoveInstance, tip: c.text.Interface.ConfirmRemoval(c.selected().name), isDangerous: true},
		}},
	}
}

func (c *Concept) drawMovingOverlay() widget.Placed {
	placed := c.drawOverlay()
	if !c.reveal.IsMoving() {
		return placed
	}
	visible := c.reveal.Current()
	return widget.Placed{Block: widget.Reveal(placed.Block, visible.Dy()), Area: visible}
}

func (c *Concept) drawOverlay() widget.Placed {
	b := c.brush()
	title, content := "", widget.Block{}
	switch c.overlay {
	case moreOverlay:
		title, content = c.selected().name+" · "+c.text.Concept.MoreOptions, c.drawMore(b)
	case playOverlay:
		title, content = c.text.Interface.Play, c.drawPlay(b)
	case questionOverlay:
		title, content = c.question.title, c.drawQuestion(b)
	case orderOverlay:
		title, content = c.text.Sorting.Title, c.drawOrders(b)
	case formOverlay:
		title, content = c.text.Interface.NewInstance, c.drawForm(b)
	case addonOverlay:
		title, content = c.text.Workshop.Selected, c.drawAddonAlone(b)
	case tipOverlay:
		title, content = c.shown.title, c.drawTip(b)
	}
	window := widget.Window{
		Title: title, Focused: true, Controls: widget.OnlyClose, Material: widget.Wood, Footer: c.drawDialogFooter, IsTall: c.hasTallBars(),
	}
	drawn, space := window.Around(sizeOf(content)).Draw(b.Palette, content), c.workspace()
	if c.isHome() {
		space = c.homeSpace()
	}
	if sizeOf(drawn).Y > space.Y {
		space = c.size
	}
	return placeInTheMiddle(drawn, space)
}

func (c *Concept) drawDialogFooter(width int) string {
	text := c.text.Concept.Hints
	hints := text.Move + " · " + text.Choose + " · " + text.Back
	if lipgloss.Width(hints) > width {
		hints = text.Choose + " · " + text.Back
	}
	return fit(hints, width)
}

// dialogWidth leaves the frame out.
func (c *Concept) dialogWidth(wanted int) int { return min(wanted, c.size.X-4) }

func (c *Concept) dialogHeight() int {
	const margins, taller = 4, 5
	if c.hasTallBars() {
		return c.size.Y - taller
	}
	return c.size.Y - margins
}

// drawMore has a card for each group, and below them what the chosen one does. The rows are farther
// from each other where there is space.
func (c *Concept) drawMore(b brush) widget.Block {
	const columnWidth, explanation = 32, 4
	columns := 1
	for _, fitting := range []int{2, 3} {
		if fitting*columnWidth+(fitting-1)*gutter <= c.dialogWidth(c.size.X) {
			columns = fitting
		}
	}
	if columns == 1 {
		return c.drawMoreInOneColumn(b)
	}
	groups := func(isAiry bool) widget.Block { return c.drawGroups(b, columns, columnWidth, isAiry) }
	explained := func(isAiry bool) func() widget.Block {
		return func() widget.Block {
			content := groups(isAiry)
			width := sizeOf(content).X
			words := wrap(strings.ReplaceAll(c.focusedChoice().tip, "\n\n", " "), width-2*padding, explanation)
			return widget.Stack(content, b.wellOf(widget.Text(b.quiet(words)), image.Pt(width, explanation+edges)))
		}
	}
	return largest(c.dialogHeight(), explained(true), explained(false),
		func() widget.Block { return groups(true) }, func() widget.Block { return groups(false) })
}

func (c *Concept) focusedChoice() choice {
	var all []choice
	for _, group := range c.moreChoices() {
		all = append(all, group.items...)
	}
	return all[max(0, min(c.focus.index, len(all)-1))]
}

func (c *Concept) drawGroups(b brush, columns, width int, isAiry bool) widget.Block {
	var cards []widget.Block
	index, inner := 0, width-2*padding
	for _, group := range c.moreChoices() {
		title := widget.Text(b.heading(fit(group.title, inner)))
		cards = append(cards, b.boxOf(widget.Stack(title, b.choiceRows(moreRow, index, group.items, inner, isAiry)), width))
		index += len(group.items)
	}
	content := widget.Row(gutter, cards[:columns]...)
	if columns < len(cards) {
		content = widget.Stack(content, cards[columns])
	}
	return content
}

func (c *Concept) drawMoreInOneColumn(b brush) widget.Block {
	width := c.dialogWidth(40)
	var all []choice
	for _, group := range c.moreChoices() {
		all = append(all, group.items...)
	}
	fitting := c.dialogHeight()
	first := max(0, min(c.focus.index-fitting/2, len(all)-fitting))
	return b.choiceRows(moreRow, first, all[first:min(first+fitting, len(all))], width, false)
}

// choiceRows has half of a row around each item where it is airy, so it is easy to click.
func (b brush) choiceRows(id string, first int, items []choice, width int, isAiry bool) widget.Block {
	var rows []widget.Block
	isAt := func(i int) bool { return i >= 0 && i < len(items) && b.has(id, first+i) }
	for i, item := range items {
		if isAiry {
			rows = append(rows, b.halfRow(isAt(i-1), isAt(i), width))
		}
		rows = append(rows, b.choiceRow(id, first+i, item, width))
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

func (b brush) choiceRow(id string, index int, item choice, width int) widget.Block {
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

func (c *Concept) answers(b brush, width int, accept button) widget.Block {
	accept.id = acceptButton
	return b.row(width, accept, button{id: cancelButton, label: c.text.Interface.Cancel})
}

func (c *Concept) drawPlay(b brush) widget.Block {
	width, shown := c.dialogWidth(60), c.playing()
	inner := width - 2*padding
	answers := c.answers(b, width, button{symbol: "▷", label: c.text.Interface.Play, weight: primary})
	facts := strings.Join(c.describe(b, shown), "\n")
	who := b.boxOf(widget.Row(gutter, c.icon(shown.name, 1, b.well, shown.picture), widget.Text(facts)), width)
	starts := c.text.Launchers.Starts("Legacy Launcher", c.text.Launchers.WithLoader(shown.version, shown.loader))
	left := c.dialogHeight() - sizeOf(answers).Y - sizeOf(who).Y - edges
	if left < 2 {
		return widget.Stack(who, answers)
	}
	return widget.Stack(who, b.boxOf(widget.Text(wrap(starts, inner, left)), width), answers)
}

func (c *Concept) drawQuestion(b brush) widget.Block {
	width := c.dialogWidth(56)
	inner := width - 2*padding
	asked := b.boxOf(widget.Text(wrap(c.question.text, inner, 6)), width)
	answers := c.answers(b, width, button{symbol: "✕", label: c.question.label, weight: danger})
	if c.question.detail == "" {
		return widget.Stack(asked, answers)
	}
	detail := ink(b.Alert).Render(wrap(c.question.detail, inner, 3))
	return widget.Stack(asked, b.boxOf(widget.Text(detail), width), answers)
}

func (c *Concept) drawOrders(b brush) widget.Block {
	width := c.dialogWidth(46)
	id := orderRow(c.sorting)
	var items []choice
	for i, label := range c.orderLabels() {
		symbol := "○"
		if i == c.sorted {
			symbol = "●"
		}
		items = append(items, choice{symbol: symbol, label: label})
	}
	box := func(isAiry bool) func() widget.Block {
		return func() widget.Block { return b.boxOf(b.choiceRows(id, 0, items, width-2*padding, isAiry), width) }
	}
	return largest(c.dialogHeight(), box(true), box(false))
}

func (c *Concept) drawTip(b brush) widget.Block {
	width := c.dialogWidth(60)
	accept := b.button(button{id: acceptButton, label: c.text.Interface.Accept, width: width})
	text := wrap(c.shown.text, width-2*padding, c.dialogHeight()-sizeOf(accept).Y-edges)
	return widget.Stack(b.boxOf(widget.Text(text), width), accept)
}

func (c *Concept) drawAddonAlone(b brush) widget.Block {
	const highest = 22
	shown, _ := c.selectedAddon()
	space := image.Pt(c.dialogWidth(56), min(highest, c.dialogHeight()))
	described := c.installedSubject(b, shown, inside(space))
	if c.section == addonsSection {
		shown, _ = c.selectedResult()
		described = c.foundSubject(b, shown, inside(space))
	}
	return b.wellOf(c.drawSubject(b, described, inside(space)), space)
}

// drawForm explains the field that has the focus, so nobody has to know the words before.
func (c *Concept) drawForm(b brush) widget.Block {
	const explanation, buttons = 2, 3
	width, text, tips := c.dialogWidth(56), c.text.Interface, c.text.Tips
	settings := []string{text.CurrentSettings, text.DefaultSettings}
	loaders := sampleLoaders
	isRoomy := c.dialogHeight() >= 1+4*3+explanation+edges+buttons
	field := func(id, label, value string, isChoice bool) widget.Block {
		name, line := b.quiet("  "+label), b.well
		if b.has(id, 0) {
			name, line = b.subject("▸ "+label), b.Selection
		}
		shown := ink(b.Text).Render(value)
		if isChoice {
			shown = b.heading("◂ ") + b.title(value) + b.heading(" ▸")
		}
		if !isChoice && b.has(id, 0) {
			shown += b.cursor()
		}
		lines := []string{fit(name, width), paint("  "+shown, image.Pt(width, 1), b.Text, b.well)}
		if isRoomy {
			lines = append(lines, b.edge("▀", width, line, b.Panel))
		}
		return widget.Block{
			Text:    strings.Join(lines, "\n"),
			Targets: []widget.Target{{ID: id, Area: image.Rect(0, 0, width, 2)}},
		}
	}
	fields := widget.Stack(
		field(nameField, text.NameField, c.form.name, false),
		field(versionField, text.VersionField, c.form.version, false),
		field(loaderField, text.LoaderField, loaders[c.values[loaderField]%len(loaders)], true),
		field(gameField, text.GameSettingsField, settings[c.values[gameField]%len(settings)], true),
	)
	answers := c.answers(b, width, button{symbol: "✓", label: text.Save, weight: primary})
	explained := b.quiet(wrap(map[string]string{
		nameField: tips.Name, versionField: tips.Version, loaderField: tips.Loader, gameField: tips.GameSettings,
	}[c.focus.id], width-2*padding, explanation))
	if c.form.problem != "" {
		explained = ink(b.Alert).Render(wrap(c.form.problem, width-2*padding, explanation))
	}
	if !isRoomy {
		return widget.Stack(fields, answers)
	}
	return widget.Stack(widget.Text(""), fields, b.area(widget.Text(explained), image.Pt(width, explanation+edges), b.well, b.Panel), answers)
}

func (c *Concept) drawToast() widget.Placed {
	const width, margin = 44, 2
	toast := widget.Toast{Heading: c.text.Interface.Done, Message: c.toast}.Draw(c.palette(), min(width, c.size.X))
	return placeAt(toast, image.Pt(max(0, c.size.X-sizeOf(toast).X-margin), 1))
}
