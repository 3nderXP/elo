package concept

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"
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

type setting struct {
	id      string
	label   string
	purpose string
	tip     string
	values  []string
}

func (c *Concept) hasIcons() bool { return c.values[iconSetting] == 0 && c.brush().hasColor }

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
			{themeSetting, text.Theme, text.ThemePurpose, "", themes},
			{languageSetting, text.Language, text.LanguagePurpose, "", languages},
			{animationSetting, text.Animations, text.AnimationsPurpose, "", onOff},
			{iconSetting, text.Icons, text.IconsPurpose, "", onOff},
		}
	case addonsGroup:
		var channels []string
		for _, channel := range addon.Channels() {
			channels = append(channels, explain.Channel(channel, c.text.Updates))
		}
		return []setting{{"channel", text.Channel, text.ChannelPurpose, tips.Channels, channels}}
	case filesGroup:
		return []setting{
			{"schematics", "schematics", text.SeparatePurpose, tips.Files, owners},
			{"journeymap", "journeymap", text.SeparatePurpose, tips.Files, owners},
			{"screenshots", "screenshots", text.SharedPurpose, tips.Files, []string{text.Shared, text.Separate}},
		}
	case systemGroup:
		return []setting{
			{"after", text.AfterPlay, text.AfterPlayPurpose, "", []string{text.StaysOpen, text.Closes}},
			{"shortcut", c.text.Shortcut.Title, text.ShortcutPurpose, c.text.Guide.TerminalPurpose, []string{"Kitty", "GNOME Terminal", text.NoShortcut}},
		}
	}
	return nil
}

func (c *Concept) drawSettings(b brush, size image.Point) widget.Block {
	text := c.text.Settings
	tabs := c.tabs(b, groupTab, []slot{
		{symbol: "◐", label: text.Appearance}, {symbol: "◈", label: c.text.Interface.Addons}, {symbol: "▣", label: text.Files},
		{symbol: "▤", label: text.Minecraft}, {symbol: "◫", label: text.System}, {symbol: "?", label: text.About},
	}, size.X)
	tabs = aired(tabs, size.Y)
	size.Y -= sizeOf(tabs).Y
	group := c.list(groupTab).chosen()
	if group == aboutGroup {
		return widget.Stack(tabs, c.drawAbout(b, size))
	}
	draw := c.drawOptions
	if group == minecraftGroup {
		draw = c.drawMinecraft
	}
	if size.X < narrow {
		return widget.Stack(tabs, draw(b, size))
	}
	side := sideWidth(size.X)
	return widget.Stack(tabs, widget.Row(gutter, draw(b, image.Pt(size.X-side-gutter, size.Y)), c.drawExplanation(b, image.Pt(side, size.Y))))
}

func (c *Concept) systemActions(b brush, width int) widget.Block {
	text := c.text.Program
	return b.actions(width, []string{text.Update, c.text.Guide.Title, text.Uninstall},
		button{id: lookButton, symbol: "↻", label: text.LookForUpdate},
		button{id: guideButton, symbol: "→", label: c.text.Guide.Title},
		button{id: uninstallButton, symbol: "✕", label: text.Uninstall, weight: danger},
	)
}

const optionHeight = 2 + edges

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
			widest = max(widest, sizeOf(widget.Text(value)).X)
		}
	}
	var cards []widget.Block
	for i := first; i < end; i++ {
		cards = append(cards, c.option(b, i, options[i], space.X, min(widest, space.X/3)))
	}
	content := c.scrolled(b, l, widget.Stack(cards...), image.Pt(space.X, height), fitting)
	if actions.Text != "" {
		content = widget.Stack(content, actions)
	}
	return b.wellOf(content, size)
}

// option has the arrows at the same place in every card.
func (c *Concept) option(b brush, index int, option setting, width, valueWidth int) widget.Block {
	const arrows = 6
	face, label, chip, marker := b.card, ink(b.Text).Bold(true), ink(b.Text).Background(b.Stone), "  "
	if index == c.list(optionRow).chosen() {
		face = b.lifted
	}
	if b.has(optionRow, index) {
		label, chip, marker = ink(b.Selection).Bold(true), ink(b.Ink).Background(b.Selection).Bold(true), "▸ "
	}
	space := width - 2*padding
	value := chip.Render(" ◂ " + centered(option.values[c.values[option.id]%len(option.values)], valueWidth) + " ▸ ")
	left := space - valueWidth - arrows
	block := b.area(widget.Text(
		fit(label.Render(marker+option.label), left)+value+"\n"+b.quiet(fit("  "+option.purpose, space)),
	), image.Pt(width, optionHeight), face, b.well)
	at := padding + left
	half := (valueWidth + arrows) / 2
	block.Targets = []widget.Target{
		{ID: optionRow, Index: index, Area: image.Rectangle{Max: sizeOf(block)}},
		{ID: previousValue, Index: index, Area: image.Rect(at, 1, at+half, 2)},
		{ID: nextValue, Index: index, Area: image.Rect(at+half, 1, width-padding, 2)},
	}
	return block
}

// drawExplanation tells more about the chosen option, with all of its values.
func (c *Concept) drawExplanation(b brush, size image.Point) widget.Block {
	space, options := inside(size), c.settings()
	inner := space.X - 2*padding
	if len(options) == 0 {
		card := b.cardOf(widget.Text(b.subject(c.text.Settings.Minecraft)+"\n\n"+wrap(c.text.Tips.StatusTable, inner, space.Y-edges-2)), space.X)
		return b.wellOf(card, size)
	}
	option := options[min(c.list(optionRow).chosen(), len(options)-1)]
	blocks := []widget.Block{b.cardOf(widget.Text(b.subject(option.label)+"\n"+wrap(option.purpose, inner, 3)), space.X)}
	left := space.Y - sizeOf(blocks[0]).Y
	chosen := c.values[option.id] % len(option.values)
	if most := left - edges - 1; most > 0 {
		lines := []string{b.heading(c.text.Concept.Choices)}
		first := max(0, min(chosen-most/2, len(option.values)-most))
		for i := first; i < min(first+most, len(option.values)); i++ {
			line := b.quiet("○ " + option.values[i])
			if i == chosen {
				line = ink(b.Accent).Bold(true).Render("● " + option.values[i])
			}
			lines = append(lines, line)
		}
		blocks = append(blocks, b.cardOf(widget.Text(strings.Join(lines, "\n")), space.X))
		left -= sizeOf(blocks[1]).Y
	}
	if option.tip != "" && left > edges+1 {
		blocks = append(blocks, b.cardOf(widget.Text(b.quiet(wrap(option.tip, inner, left-edges))), space.X))
	}
	return b.wellOf(widget.Stack(blocks...), size)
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

func (c *Concept) drawAbout(b brush, size image.Point) widget.Block {
	space, text := inside(size), c.text.Settings
	width := space.X
	inner := width - 2*padding
	about := b.cardOf(widget.Text(wrap(text.AboutText, inner, 4)), width)
	facts := b.cardOf(b.facts(inner,
		[2]string{text.VersionLabel, "v0.13.0"}, [2]string{text.DataLabel, "~/.elo"}, [2]string{text.ProjectLabel, "github.com/3nderXP/elo"},
	), width)
	return b.wellOf(cut(widget.Stack(about, facts), space.Y), size)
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
	guide := b.button(button{id: guideButton, symbol: "→", label: c.text.Guide.Title, shape: widget.Flat, width: space.X})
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
