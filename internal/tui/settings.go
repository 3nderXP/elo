package tui

import (
	"cmp"
	"image"
	"image/color"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/scene"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
	"github.com/3nderXP/elo/internal/update"
)

const (
	groupTab  = "group"
	optionRow = "option"

	launcherButton     = "launcher"
	giveBackButton     = "give-back"
	guideButton        = "guide"
	lookForNewerButton = "look-for-newer"
	uninstallButton    = "uninstall"
)

// Groups of the settings, in the order of their tabs.
const (
	appearanceGroup = iota
	addonsGroup
	filesGroup
	minecraftGroup
	systemGroup
	aboutGroup
)

// settingsSource has what changes while the page is open.
type settingsSource struct {
	version     string
	preferences func() settings.Preferences
	// previewed is the theme with the cursor, while its menu is open.
	previewed func() theme.Theme
	// newer returns a version that waits to be installed, or nothing.
	newer func() update.Version
}

// settingsPage has everything that applies to all of Elo, one group at a time.
type settingsPage struct {
	*board
	run    operations
	source settingsSource
	data   loaded
	group  int
	// preferences are by group. The other groups have none.
	preferences  map[int][]preference
	contributors []contributor
	shown        shownTheme
}

// shownTheme is the theme in a small landscape, which stays the same from one option to another.
type shownTheme struct {
	theme   string
	size    image.Point
	wind    int
	profile colorprofile.Profile
	drawn   string
}

func newSettingsPage(s *board, run operations, themes theme.Catalog, source settingsSource) *settingsPage {
	text, isInstalled := s.text, run.core.Program.IsInstalled
	appearance := []preference{
		themePreference(text.Settings, themes),
		languagePreference(text.Settings),
		switchPreference(text.Settings, text.Settings.Animations, text.Settings.AnimationsPurpose, func(p *settings.Preferences) *bool { return &p.Animated }),
		switchPreference(text.Settings, text.Settings.Icons, text.Settings.IconsPurpose, func(p *settings.Preferences) *bool { return &p.Icons }),
		namesPreference(text),
	}
	system := []preference{afterPlayPreference(text.Settings)}
	if isInstalled {
		appearance = append(appearance, titleBarPreference(text.Settings))
		system = append(system, shortcutPreference(text, run), testVersionsPreference(text))
	}
	return &settingsPage{board: s, run: run, source: source, group: s.list(groupTab).chosen(), contributors: contributors, preferences: map[int][]preference{
		appearanceGroup: appearance, addonsGroup: {channelPreference(text)}, systemGroup: system,
	}}
}

// show keeps the focus on the same file, because a choice may change its position.
func (p *settingsPage) show(data loaded) {
	at := p.list(optionRow).chosen()
	var chosen link.Path
	if p.group == filesGroup && at < len(p.data.files) {
		chosen = p.data.files[at].Path
	}
	p.data = data
	next := slices.IndexFunc(data.files, func(file link.ExtraFile) bool { return file.Path == chosen })
	if chosen == "" || next < 0 {
		return
	}
	p.list(optionRow).choose(next)
	if p.focus.id == optionRow {
		p.focus.index = next
	}
}

func (p *settingsPage) tabs() (id string, parts []slot) {
	text := p.text.Settings
	return groupTab, []slot{
		{symbol: appearanceSymbol, label: text.Appearance}, {symbol: addonsSymbol, label: p.text.Interface.Addons}, {symbol: blockSymbol, label: text.Files},
		{symbol: folderSymbol, label: text.Minecraft}, {symbol: systemSymbol, label: text.System}, {symbol: helpSymbol, label: text.About},
	}
}

func (p *settingsPage) first() spot { return spot{groupTab, p.list(groupTab).chosen()} }

// focused opens a group as soon as its tab has the focus.
func (p *settingsPage) focused(spot) tea.Cmd {
	if chosen := p.list(groupTab).chosen(); chosen != p.group {
		p.group = chosen
		p.list(optionRow).choose(0)
	}
	if p.group == aboutGroup {
		return p.fetchPhotos()
	}
	return nil
}

// setting is a row of the page, with the option that is in use.
type setting struct {
	label   string
	purpose string
	tip     string
	value   string
	choice  choice
	// window is for a choice that needs more than a menu.
	window tea.Cmd
}

func (p *settingsPage) settings() []setting {
	if p.group == filesGroup {
		return p.files()
	}
	var rows []setting
	for _, one := range p.preferences[p.group] {
		current := p.source.preferences()
		row := setting{label: one.label, purpose: one.describe(p.data), tip: one.tip, value: one.value(current, p.data), window: one.window}
		if one.window == nil {
			row.choice = choice{options: one.options, chosen: one.chosen(current), isSwitch: one.isSwitch, hasThemes: one.hasThemes, choose: p.changing(one)}
		}
		rows = append(rows, row)
	}
	return rows
}

func (p *settingsPage) changing(one preference) func(position int) response {
	return func(position int) response {
		chosen := p.source.preferences()
		one.apply(&chosen, position)
		return prefer(chosen)
	}
}

// files are what each instance may have for itself beside the usual folders.
func (p *settingsPage) files() []setting {
	const isOwn, isCommon = 0, 1
	text := p.text.Settings
	var rows []setting
	for _, file := range p.data.files {
		row := setting{label: string(file.Path), purpose: text.NotChosenPurpose, tip: p.text.Tips.Files, value: text.NotChosen}
		row.choice = choice{options: []string{text.Separate, text.Shared}, chosen: -1, choose: func(position int) response {
			return response{effect: p.run.chooseOwnership(file.Path, position == isOwn)}
		}}
		switch file.Ownership {
		case instance.Own:
			row.value, row.purpose, row.choice.chosen = text.Separate, text.SeparatePurpose, isOwn
		case instance.Common:
			row.value, row.purpose, row.choice.chosen = text.Shared, text.SharedPurpose, isCommon
		}
		rows = append(rows, row)
	}
	return rows
}

func (p *settingsPage) settingAt(at spot) (row setting, found bool) {
	rows := p.settings()
	if at.id != optionRow || at.index < 0 || at.index >= len(rows) {
		return setting{}, false
	}
	return rows[at.index], true
}

func (p *settingsPage) choiceAt(at spot) (choice, bool) {
	row, found := p.settingAt(at)
	return row.choice, found && row.window == nil
}

func (p *settingsPage) use(at spot) response {
	if row, found := p.settingAt(at); found {
		return response{operation: row.window}
	}
	if address := links[at.id]; address != "" {
		return response{operation: p.run.openAddress(address)}
	}
	switch at.id {
	case giveBackButton:
		return response{operation: p.run.deactivate}
	case folderButton:
		return response{operation: p.run.changeFolder}
	case launcherButton:
		return response{operation: p.run.changeLauncher}
	case guideButton:
		return response{effect: requestGuide}
	case lookForNewerButton:
		return response{operation: p.run.updateProgram(p.source.version)}
	case uninstallButton:
		return response{operation: p.run.uninstallProgram}
	}
	return response{}
}

func requestGuide() tea.Msg { return guideRequested{} }

func (p *settingsPage) tip(at spot) tip {
	if row, found := p.settingAt(at); found {
		return tip{row.label, row.tip}
	}
	if p.group == minecraftGroup && slices.Contains([]string{giveBackButton, folderButton, launcherButton}, at.id) {
		return tip{p.text.Settings.Minecraft, p.text.Tips.StatusTable}
	}
	return tip{}
}

func (p *settingsPage) draw(b brush, size image.Point) widget.Block {
	if p.group == aboutGroup {
		return p.drawAbout(b, size)
	}
	draw := p.drawOptions
	if p.group == minecraftGroup {
		draw = p.drawMinecraft
	}
	if size.X < narrow {
		return draw(b, size)
	}
	side := sideWidth(size.X)
	return widget.Row(gutter, draw(b, image.Pt(size.X-side-gutter, size.Y)), p.drawExplanation(b, image.Pt(side, size.Y)))
}

// systemActions are about the program itself. One that was not installed has only the guide.
func (p *settingsPage) systemActions(b brush, width int) widget.Block {
	text := p.text.Program
	guide := button{id: guideButton, symbol: openSymbol, label: p.text.Guide.Title}
	if !p.run.core.Program.IsInstalled {
		return b.row(width, guide)
	}
	look := button{id: lookForNewerButton, symbol: repeatSymbol, label: text.LookForUpdate}
	if newer := p.source.newer(); newer != "" {
		look.label, look.weight = text.UpdateTo(string(newer)), primary
	}
	return b.actions(width, []string{text.Update, p.text.Guide.Title, text.Uninstall},
		look, guide, button{id: uninstallButton, symbol: closeSymbol, label: text.Uninstall, weight: danger},
	)
}

const (
	// aroundValue is what the menu of an option has beside a value. The option is as wide as its menu.
	aroundValue = 7
	// optionHeight has the three rows of a control, and half of one more.
	optionHeight = 4
)

func (p *settingsPage) drawOptions(b brush, size image.Point) widget.Block {
	space, options := inside(size), p.settings()
	actions := widget.Text("")
	if p.group == systemGroup {
		actions = p.systemActions(b, space.X)
	}
	height := space.Y - heightOf(actions)
	if len(options) == 0 {
		return b.wellOf(widget.Text("\n"+b.quiet(wrap(p.whyNoFiles(), space.X, height-1))), size)
	}
	l, fitting := p.list(optionRow), max(1, height/optionHeight)
	first, end := l.show(len(options), fitting, 1)
	widest := 0
	for _, option := range options {
		for _, value := range append([]string{option.value}, option.choice.options...) {
			widest = max(widest, widget.WidthOf(value)+aroundValue)
		}
	}
	var cards []widget.Block
	for i := first; i < end; i++ {
		cards = append(cards, p.option(b, i, options[i], space.X, min(widest, space.X/2)))
	}
	content := p.scrolled(b, l, widget.Stack(cards...), image.Pt(space.X, height), fitting)
	if actions.Text != "" {
		content = widget.Stack(content, actions)
	}
	return b.wellOf(content, size)
}

func (p *settingsPage) whyNoFiles() string {
	if p.data.waitsForMinecraft {
		return p.text.Folders.WaitingPurpose
	}
	return p.text.Files.None
}

// option answers in the whole card, and its value is always at the same side.
func (p *settingsPage) option(b brush, index int, option setting, width, valueWidth int) widget.Block {
	at, face, name := spot{optionRow, index}, b.card, b.title("  "+option.label)
	if index == p.list(optionRow).chosen() {
		face = b.lifted
	}
	if b.focus == at {
		name = b.subject("▸ " + option.label)
	}
	box := b.selector(at, option.value, valueWidth, face)
	if isActive := option.choice.chosen == isOn; option.choice.isSwitch {
		word := b.quiet(option.value)
		if isActive {
			word = ink(b.Accent).Bold(true).Render(option.value)
		}
		box = widget.Row(gutter, widget.Text("\n"+word), b.toggle(at, isActive, face))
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
	content.Text = widget.Paint(content.Text, image.Pt(width, sizeOf(content).Y), b.Text, face)
	return widget.Stack(content, widget.Text(b.edge("▀", width, face, b.well)))
}

// drawExplanation tells what the chosen option means. The windows hide the landscape, so the
// appearance has one of its own.
func (p *settingsPage) drawExplanation(b brush, size image.Point) widget.Block {
	space, options := inside(size), p.settings()
	title, text := p.text.Settings.Files, p.text.Tips.Files
	if p.group == minecraftGroup {
		title, text = p.text.Settings.Minecraft, p.text.Tips.StatusTable
	}
	if len(options) > 0 {
		option := options[min(p.list(optionRow).chosen(), len(options)-1)]
		title, text = option.label, cmp.Or(option.tip, option.purpose)
	}
	const around = 3
	words := b.slab(widget.Text("\n"+b.subject(title)+"\n"+wrap(text, space.X-2*padding, space.Y-around)), space.X, b.card)
	view := image.Pt(space.X, min(space.X/3, space.Y-sizeOf(words).Y))
	if !p.showsLand() || view.Y < 1 {
		return b.wellOf(words, size)
	}
	return b.wellOf(widget.Stack(p.drawPreview(view), words), size)
}

// showsLand is a group with a landscape of its own, where the wind blows too.
func (p *settingsPage) showsLand() bool {
	return slices.Contains([]int{appearanceGroup, aboutGroup}, p.group) && p.profile >= colorprofile.ANSI256
}

func (p *settingsPage) land(size image.Point) *lipgloss.Canvas {
	canvas := lipgloss.NewCanvas(size.X, size.Y)
	if p.showsLand() {
		scene.Draw(p.source.previewed().Scene, size, p.wind).Draw(canvas, canvas.Bounds())
	}
	return canvas
}

func (p *settingsPage) drawPreview(size image.Point) widget.Block {
	wanted := shownTheme{p.source.previewed().Name, size, p.wind, p.profile, p.shown.drawn}
	if wanted.drawn == "" || p.shown != wanted {
		wanted.drawn = p.makePreview(size)
	}
	p.shown = wanted
	return widget.Text(wanted.drawn)
}

// makePreview has a small window in the landscape, because a theme also changes the colors of Elo.
func (p *settingsPage) makePreview(size image.Point) string {
	const contentWidth, margin, sample = 22, 2, "Cozy Valley"
	canvas, palette := p.land(size), p.source.previewed().PaletteFor(p.profile)
	b := p.brushWith(palette, spot{})
	content := widget.Stack(
		widget.Text(b.subject("▸ "+p.text.Pages.Continue)+"\n"+b.quiet(sample)),
		b.button(button{id: playButton, symbol: playSymbol, label: p.text.Interface.Play, weight: primary, width: contentWidth}),
	)
	content.Text = widget.Paint(content.Text, image.Pt(contentWidth, sizeOf(content).Y), palette.Text, palette.Panel)
	window := widget.Window{Title: "Elo", Focused: true}.Around(sizeOf(content)).Draw(palette, content)
	if drawn := sizeOf(window); drawn.X+margin <= size.X && drawn.Y+margin <= size.Y {
		corner := size.Sub(drawn).Div(2)
		uv.NewStyledString(window.Text).Draw(canvas, image.Rectangle{Min: corner, Max: corner.Add(drawn)})
	}
	return canvas.Render()
}
