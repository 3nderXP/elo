package concept

import (
	"cmp"
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	themeSetting     = "theme"
	languageSetting  = "language"
	animationSetting = "animations"
	iconSetting      = "icons"
	nameSetting      = "hotbar-names"
)

// Groups of the settings, the same ones of the program.
const (
	appearanceGroup = iota
	addonsGroup
	filesGroup
	minecraftGroup
	systemGroup
	aboutGroup
)

// The values of a switch.
const (
	isOn = iota
	isOff
)

type setting struct {
	id      string
	label   string
	purpose string
	tip     string
	values  []string
	// isSwitch is what is only on or off.
	isSwitch bool
}

func (c *Concept) hasIcons() bool { return c.values[iconSetting] == isOn && c.brush().hasColor }

// settings are the ones of the chosen group.
func (c *Concept) settings() []setting {
	text, tips := c.text.Settings, c.text.Tips
	onOff := []string{text.On, text.Off}
	owners := []string{text.Separate, text.Shared}
	switch c.list(groupTab).chosen() {
	case appearanceGroup:
		var themes, languages []string
		for _, one := range c.themes {
			themes = append(themes, one.Name)
		}
		for _, one := range i18n.Languages() {
			languages = append(languages, one.Name())
		}
		return []setting{
			{id: themeSetting, label: text.Theme, purpose: text.ThemePurpose, values: themes},
			{id: languageSetting, label: text.Language, purpose: text.LanguagePurpose, values: languages},
			{id: animationSetting, label: text.Animations, purpose: text.AnimationsPurpose, values: onOff, isSwitch: true},
			{id: iconSetting, label: text.Icons, purpose: text.IconsPurpose, values: onOff, isSwitch: true},
			{
				id: nameSetting, label: c.text.Concept.HotbarNames, purpose: c.text.Concept.HotbarNamesPurpose, tip: c.text.Concept.HotbarNamesTip,
				values: onOff, isSwitch: true,
			},
		}
	case addonsGroup:
		var channels []string
		for _, channel := range addon.Channels() {
			channels = append(channels, explain.Channel(channel, c.text.Updates))
		}
		return []setting{{id: "channel", label: text.Channel, purpose: text.ChannelPurpose, tip: tips.Channels, values: channels}}
	case filesGroup:
		return []setting{
			{id: "schematics", label: "schematics", purpose: text.SeparatePurpose, tip: tips.Files, values: owners},
			{id: "journeymap", label: "journeymap", purpose: text.SeparatePurpose, tip: tips.Files, values: owners},
			{id: "screenshots", label: "screenshots", purpose: text.SharedPurpose, tip: tips.Files, values: []string{text.Shared, text.Separate}},
		}
	case systemGroup:
		return []setting{
			{
				id: "after", label: text.AfterPlay, purpose: text.AfterPlayPurpose, tip: c.text.Concept.AfterPlayTip,
				values: []string{text.StaysOpen, c.text.Concept.Minimizes, text.Closes},
			},
			{
				id: "shortcut", label: c.text.Shortcut.Title, purpose: text.ShortcutPurpose, tip: c.text.Guide.TerminalPurpose,
				values: []string{"Kitty", "GNOME Terminal", text.NoShortcut},
			},
		}
	}
	return nil
}

// optionAt finds none in the groups that only tell something.
func (c *Concept) optionAt(index int) (option setting, found bool) {
	options := c.settings()
	if index < 0 || index >= len(options) {
		return setting{}, false
	}
	return options[index], true
}

func (c *Concept) drawSettings(b brush, size image.Point) widget.Block {
	group := c.list(groupTab).chosen()
	if group == aboutGroup {
		return c.drawAbout(b, size)
	}
	draw := c.drawOptions
	if group == minecraftGroup {
		draw = c.drawMinecraft
	}
	if size.X < narrow {
		return draw(b, size)
	}
	side := sideWidth(size.X)
	return widget.Row(gutter, draw(b, image.Pt(size.X-side-gutter, size.Y)), c.drawExplanation(b, image.Pt(side, size.Y)))
}

func (c *Concept) systemActions(b brush, width int) widget.Block {
	text := c.text.Program
	return b.actions(width, []string{text.Update, c.text.Guide.Title, text.Uninstall},
		button{id: lookButton, symbol: "↻", label: text.LookForUpdate},
		button{id: guideButton, symbol: "→", label: c.text.Guide.Title},
		button{id: uninstallButton, symbol: "✕", label: text.Uninstall, weight: danger},
	)
}

// aroundValue is what the menu of an option has beside a value. The option is as wide as its menu.
const aroundValue = 7

// optionHeight has the three rows of a control, and half of one more.
const optionHeight = 4

func (c *Concept) drawOptions(b brush, size image.Point) widget.Block {
	space, options := inside(size), c.settings()
	actions := widget.Text("")
	if c.list(groupTab).chosen() == systemGroup {
		actions = c.systemActions(b, space.X)
	}
	height := space.Y - heightOf(actions)
	l, fitting := c.list(optionRow), max(1, height/optionHeight)
	first, end := l.show(len(options), fitting, 1)
	widest := 0
	for _, option := range options {
		for _, value := range option.values {
			widest = max(widest, widget.WidthOf(value)+aroundValue)
		}
	}
	var cards []widget.Block
	for i := first; i < end; i++ {
		cards = append(cards, c.option(b, i, options[i], space.X, min(widest, space.X/2)))
	}
	content := c.scrolled(b, l, widget.Stack(cards...), image.Pt(space.X, height), fitting)
	if actions.Text != "" {
		content = widget.Stack(content, actions)
	}
	return b.wellOf(content, size)
}

// option answers in the whole card, and its value is always at the same side.
func (c *Concept) option(b brush, index int, option setting, width, valueWidth int) widget.Block {
	at, face, name := spot{optionRow, index}, b.card, b.title("  "+option.label)
	if index == c.list(optionRow).chosen() {
		face = b.lifted
	}
	if b.focus == at {
		name = b.subject("▸ " + option.label)
	}
	value := option.values[c.values[option.id]%len(option.values)]
	box := b.selector(at, value, valueWidth, face)
	if option.isSwitch {
		word := b.quiet(value)
		if c.values[option.id] == isOn {
			word = ink(b.Accent).Bold(true).Render(value)
		}
		box = widget.Row(gutter, widget.Text("\n"+word), b.toggle(at, c.values[option.id] == isOn, face))
	}
	space := width - 2*padding - sizeOf(box).X
	words := widget.Text(fit("", space) + "\n" + fit(name, space) + "\n" + b.quiet(fit("  "+option.purpose, space-1)))
	card := b.slab(widget.Row(0, words, box), width, face)
	card.Targets = append(card.Targets, widget.Target{ID: optionRow, Index: index, Area: image.Rectangle{Max: sizeOf(card)}})
	return card
}

// slab is a card that starts at a whole row, so what is beside its text can be four pixels tall.
func (b brush) slab(content widget.Block, width int, face color.Color) widget.Block {
	content = widget.Row(0, widget.Text(strings.Repeat(" ", padding)), content)
	content.Text = paint(content.Text, image.Pt(width, sizeOf(content).Y), b.Text, face)
	return widget.Stack(content, widget.Text(b.edge("▀", width, face, b.well)))
}

// drawExplanation tells what the chosen option means. The windows hide the landscape, so the
// appearance has one of its own.
func (c *Concept) drawExplanation(b brush, size image.Point) widget.Block {
	space, options := inside(size), c.settings()
	title, text := c.text.Settings.Minecraft, c.text.Tips.StatusTable
	if len(options) > 0 {
		option := options[min(c.list(optionRow).chosen(), len(options)-1)]
		title, text = option.label, cmp.Or(option.tip, option.purpose)
	}
	const around = 3
	words := b.slab(widget.Text("\n"+b.subject(title)+"\n"+wrap(text, space.X-2*padding, space.Y-around)), space.X, b.card)
	view := image.Pt(space.X, min(space.X/3, space.Y-sizeOf(words).Y))
	if !c.showsLand() || view.Y < 1 {
		return b.wellOf(words, size)
	}
	return b.wellOf(widget.Stack(c.drawPreview(view), words), size)
}

// drawPreview has a small window in the landscape, because a theme also changes the colors of Elo.
func (c *Concept) drawPreview(size image.Point) widget.Block {
	const contentWidth, margin = 22, 2
	canvas, palette := c.land(size), c.previewed().PaletteFor(c.profile)
	b := newBrush(palette, spot{}, c.profile)
	content := widget.Stack(
		widget.Text(b.subject("▸ "+c.text.Concept.Continue)+"\n"+b.quiet("Cozy Valley")),
		b.button(button{id: playButton, symbol: "▷", label: c.text.Interface.Play, weight: primary, width: contentWidth}),
	)
	content.Text = paint(content.Text, image.Pt(contentWidth, sizeOf(content).Y), palette.Text, palette.Panel)
	sample := widget.Window{Title: "Elo", Focused: true}.Around(sizeOf(content)).Draw(palette, content)
	if drawn := sizeOf(sample); drawn.X+margin <= size.X && drawn.Y+margin <= size.Y {
		corner := size.Sub(drawn).Div(2)
		uv.NewStyledString(sample.Text).Draw(canvas, image.Rectangle{Min: corner, Max: corner.Add(drawn)})
	}
	return widget.Text(canvas.Render())
}

func (c *Concept) drawMinecraft(b brush, size image.Point) widget.Block {
	space, text := inside(size), c.text.Status
	actions := b.actions(space.X, []string{c.text.Settings.ChangeDirectory, c.text.Launchers.Change, c.text.Concept.ShortGiveBack},
		button{id: folderButton, symbol: "▤", label: c.text.Settings.ChangeDirectory},
		button{id: launcherButton, symbol: "▷", label: c.text.Launchers.Change},
		button{id: giveBackButton, symbol: "↺", label: c.text.Interface.RestoreOriginals},
	)
	inner := space.X - 2*padding
	facts := b.cardOf(widget.Text(strings.Join([]string{
		fit(text.Minecraft("~/.minecraft"), inner), fit(text.ActiveInstance(orDash(c.active)), inner), fit(c.text.Launchers.Current("Legacy Launcher"), inner),
	}, "\n")), space.X)

	table := b.cardOf(widget.Text(c.folders(b, inner)), space.X)
	above := largest(space.Y-sizeOf(actions).Y, func() widget.Block { return widget.Stack(facts, table) }, func() widget.Block { return table })
	return b.wellOf(apart(above, actions, space.Y), size)
}

// folders tells where Minecraft gets each folder from. The last column is the first one to go.
func (c *Concept) folders(b brush, width int) string {
	const folderWidth, leastWidth = 14, 9
	text := c.text.Status
	columns := min(3, max(1, (width-folderWidth)/leastWidth))
	columnWidth := (width - folderWidth) / columns
	row := func(style lipgloss.Style, cells ...string) string {
		var line strings.Builder
		line.WriteString(fit(cells[0], folderWidth))
		for _, cell := range cells[1 : 1+columns] {
			line.WriteString(fit(ansi.Truncate(cell, columnWidth-1, "…"), columnWidth))
		}
		return style.Render(line.String())
	}
	lines := []string{row(ink(b.Structure).Bold(true), text.FolderColumn, text.LinkColumn, text.StateColumn, text.OriginalColumn)}
	for _, folder := range []string{"mods", "resourcepacks", "shaderpacks", "config", "saves"} {
		cells := []string{folder, "-", text.States.Unmanaged, "-"}
		if c.active != "" {
			cells = []string{folder, c.active, text.States.Linked, text.Originals.BackedUp}
		}
		lines = append(lines, row(ink(b.Text), cells...))
	}
	return strings.Join(lines, "\n")
}

func orDash(text string) string {
	if text == "" {
		return "-"
	}
	return text
}

func (c *Concept) drawHelp(b brush, size image.Point) widget.Block {
	if size.X < narrow {
		return c.drawSteps(b, size)
	}
	side := min((size.X-gutter)/2, 48)
	return widget.Row(gutter, c.drawSteps(b, image.Pt(size.X-side-gutter, size.Y)), c.drawKeysAndMouse(b, image.Pt(side, size.Y)))
}

func (c *Concept) drawSteps(b brush, size image.Point) widget.Block {
	const number = 3
	space, text := inside(size), c.text.Concept
	guide := b.button(button{id: guideButton, symbol: "→", label: c.text.Guide.Title, width: space.X})
	step := func(i, width, lines int) widget.Block {
		return widget.Row(number-1, widget.Text(b.subject(string(rune('1'+i)))), widget.Text(wrap(text.Steps[i], width-number, lines)))
	}
	heading, inner := widget.Text(b.heading(text.HowItWorks)), space.X-2*padding
	apartCards := func() widget.Block {
		blocks := []widget.Block{heading}
		for i := range text.Steps {
			blocks = append(blocks, b.cardOf(step(i, inner, len(text.Steps[i])), space.X))
		}
		return widget.Stack(blocks...)
	}
	together := func(lines int) func() widget.Block {
		return func() widget.Block {
			var steps []widget.Block
			for i := range text.Steps {
				steps = append(steps, step(i, inner, lines))
			}
			return widget.Stack(heading, b.cardOf(widget.Stack(steps...), space.X))
		}
	}
	return b.wellOf(apart(largest(space.Y-sizeOf(guide).Y, apartCards, together(3), together(1)), guide, space.Y), size)
}

func (c *Concept) drawKeysAndMouse(b brush, size image.Point) widget.Block {
	space, text := inside(size), c.text.Concept
	card := func(title string, uses [][2]string) widget.Block {
		inner, first := space.X-2*padding, 13
		lines := []string{b.heading(title)}
		for _, use := range uses {
			lines = append(lines, b.title(fit(use[0], first))+b.quiet(fit(use[1], inner-first)))
		}
		return b.cardOf(widget.Text(strings.Join(lines, "\n")), space.X)
	}
	keyboard := card(text.Keyboard, text.KeyUses)
	both := func() widget.Block { return widget.Stack(keyboard, card(text.Mouse, text.MouseUses)) }
	return b.wellOf(largest(space.Y, both, func() widget.Block { return keyboard }), size)
}
