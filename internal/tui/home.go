package tui

import (
	"cmp"
	"image"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/tui/widget"
	"github.com/3nderXP/elo/internal/update"
)

const (
	switchButton = "switch"
	secretButton = "secret"
	updateButton = "update-elo"
)

// titleScreen is what Elo opens with: what was played last, one key away, below the sign of Elo,
// which is part of the landscape.
type titleScreen struct {
	library
	version  string
	newer    update.Version
	isLoaded bool
	signed   signedLand
}

// signedLand is the landscape with the sign on it, which stays the same while only the card changes.
type signedLand struct {
	land       *lipgloss.Canvas
	size, logo image.Point
	corner     image.Point
	canvas     *lipgloss.Canvas
}

func newTitleScreen(s *board, run operations, version string) *titleScreen {
	return &titleScreen{library: library{board: s, run: run}, version: version}
}

func (p *titleScreen) show(data loaded) { p.data, p.isLoaded = data, p.isLoaded || data.request > 0 }

func (p *titleScreen) isNew() bool {
	return p.isLoaded && len(p.data.instances) == 0 && p.data.libraryProblem == nil
}

// last is the instance that the game uses, or the one of the last time.
func (p *titleScreen) last() listedInstance {
	if len(p.data.instances) == 0 {
		return listedInstance{}
	}
	return slices.MaxFunc(p.data.instances, func(first, second listedInstance) int {
		rank := map[bool]int{true: 1}
		return cmp.Or(cmp.Compare(rank[first.Active], rank[second.Active]), first.UsedAt.Compare(second.UsedAt))
	})
}

func (p *titleScreen) first() spot {
	if p.isNew() {
		return spot{id: packButton}
	}
	return spot{id: p.play().id}
}

func (p *titleScreen) keys() map[string]spot {
	if p.last().Name == "" {
		return nil
	}
	return map[string]spot{"p": {id: playButton}}
}

func (p *titleScreen) use(at spot) response {
	switch at.id {
	case switchButton:
		return response{effect: openSection(instancesSection)}
	case secretButton:
		return response{overlay: newUnlockForm(p.text, p.run)}
	case updateButton:
		return response{operation: p.run.updateProgram(p.version)}
	}
	if answer, isStart := p.begin(at.id); isStart {
		return answer
	}
	return p.useInstance(p.last(), at.id)
}

func (p *titleScreen) tip(at spot) tip {
	switch at.id {
	case secretButton:
		return tip{p.text.Gifts.Code, p.text.Gifts.Purpose + "."}
	case updateButton:
		return tip{p.text.Program.UpdateTo(string(p.newer)), p.text.Interface.UpdatePurpose}
	}
	return p.tipOfInstance(p.last(), at)
}

// draw is the inside of the card.
func (p *titleScreen) draw(b brush, size image.Point) widget.Block {
	switch {
	case p.isNew():
		return p.drawFirstTime(b, size)
	case p.data.libraryProblem != nil:
		words := wrap(explain.Error(p.data.libraryProblem, p.text), size.X-2*padding, size.Y-edges)
		return b.boxOf(widget.Text(ink(b.Alert).Render(words)), size.X)
	}
	return p.drawLastPlayed(b, size)
}

// secret twinkles sometimes, for who looks at it.
func (p *titleScreen) secret() button {
	if p.twinkles() {
		return button{id: secretButton, symbol: twinkleSymbol}
	}
	return button{id: secretButton, symbol: secretSymbol}
}

// drawFirstTime also has what does not need an instance: a gift, and a newer version.
func (p *titleScreen) drawFirstTime(b brush, size image.Point) widget.Block {
	others := []button{p.secret()}
	if p.newer != "" {
		others = append(others, button{id: updateButton, symbol: repeatSymbol, label: p.text.Program.UpdateTo(string(p.newer))})
	}
	return p.drawStart(b, size.X, size.Y, others...)
}

// arrange puts the card below the sign, and returns the landscape with the sign on it.
func (p *titleScreen) arrange(b brush, space image.Point, isFocused bool, footer func(width int) string) (background *lipgloss.Canvas, card widget.Placed) {
	const gap, margin = 1, 1
	window := p.drawCard(b, space, isFocused, footer)
	size := sizeOf(window)
	height := size.Y
	logo, hasLogo := p.signFor(image.Pt(space.X-2*margin, space.Y-size.Y-gap-margin))
	if hasLogo {
		height += logo.art.cells().Y + gap
	}
	top := max(0, (space.Y-height)/2)
	p.sign(logo, image.Pt((space.X-logo.art.cells().X)/2, top))
	return p.signed.canvas, placeAt(window, image.Pt((space.X-size.X)/2, top+height-size.Y))
}

// sign puts the logo on the landscape. An empty one leaves it as it is.
func (p *titleScreen) sign(logo sign, corner image.Point) {
	wanted := signedLand{land: p.landscape, size: p.size, logo: logo.art.size, corner: corner, canvas: p.signed.canvas}
	if p.signed == wanted && wanted.canvas != nil {
		return
	}
	wanted.canvas = lipgloss.NewCanvas(p.size.X, p.size.Y)
	if p.landscape != nil {
		p.landscape.Draw(wanted.canvas, wanted.canvas.Bounds())
	}
	logo.stamp(wanted.canvas, corner)
	p.signed = wanted
}

func (p *titleScreen) drawCard(b brush, space image.Point, isFocused bool, footer func(width int) string) widget.Block {
	const widest, margins, enoughForTall = 72, 4, 38
	window := widget.Window{Title: p.cardTitle(), Focused: isFocused, Controls: widget.OnlyClose, Footer: footer, IsTall: p.size.Y >= enoughForTall}
	content := p.draw(b, image.Pt(min(widest, space.X-margins), space.Y-window.Around(image.Point{}).Size.Y))
	return window.Around(sizeOf(content)).Draw(b.Palette, content)
}

func (p *titleScreen) cardTitle() string {
	if p.isNew() {
		return p.text.Pages.Start
	}
	return p.text.Pages.Continue
}

func (p *titleScreen) drawLastPlayed(b brush, size image.Point) widget.Block {
	last, text := p.last(), p.text.Interface
	buttons := []button{
		p.play(),
		{id: openButton, symbol: openSymbol, label: text.Open},
		{id: switchButton, symbol: instancesSymbol, label: p.text.Pages.Switch},
		p.secret(),
	}
	actions := b.row(size.X, buttons...)
	if p.newer != "" {
		actions = p.withUpdate(b, size, buttons)
	}
	space := inside(image.Pt(size.X, size.Y-sizeOf(actions).Y))
	words := append(p.describe(b, last), b.quiet(p.contentsOf(last)))
	facts := func(height int) widget.Block { return widget.Text(strings.Join(words[:min(height, len(words))], "\n")) }
	small := func() widget.Block {
		return withIcon(p.large(portraitOf(last.Instance), 1, b.well), padding, facts(iconSide/2))
	}
	content := largest(space.Y, func() widget.Block {
		return withIcon(p.large(portraitOf(last.Instance), 2, b.well), padding+1, inTheMiddle(facts(len(words)), iconSide))
	}, small)
	if p.isCompact() || !p.icons.areShown() {
		content = cut(small(), space.Y)
	}
	return widget.Stack(b.boxOf(content, size.X), actions)
}

// withUpdate offers the newer version in a row of its own, or in the place of the last buttons.
func (p *titleScreen) withUpdate(b brush, size image.Point, buttons []button) widget.Block {
	const enough = 14
	offer := button{id: updateButton, symbol: repeatSymbol, label: p.text.Program.UpdateTo(string(p.newer))}
	if size.Y >= enough {
		return widget.Stack(b.row(size.X, buttons...), b.row(size.X, offer))
	}
	return b.row(size.X, buttons[0], buttons[1], offer)
}

// withIcon leaves no space for an icon that is not shown.
func withIcon(icon widget.Block, gap int, words widget.Block) widget.Block {
	if icon.Text == "" {
		return words
	}
	return widget.Row(gap, icon, words)
}

// begin answers the ways to have an instance.
func (l *library) begin(id string) (answer response, isStart bool) {
	switch id {
	case packButton:
		return response{effect: browse(browseRequested{kind: addon.Modpack})}, true
	case captureButton:
		return response{operation: l.run.findInMinecraft}, true
	case createButton:
		return response{overlay: newInstanceForm(l.text, l.run)}, true
	case importButton:
		return response{overlay: newPackFileForm(l.text, l.run, "")}, true
	}
	return response{}, false
}

// drawStart is the first time: the ways to have an instance, the easiest one first. Who has no
// Minecraft yet has nothing to copy.
func (l *library) drawStart(b brush, width, height int, others ...button) widget.Block {
	importing := button{id: importButton, symbol: fileSymbol, label: l.text.Interface.Import, takesSpare: true}
	last := b.row(width, append([]button{importing}, others...)...)
	return widget.Stack(l.drawWays(b, width, height-sizeOf(last).Y), last)
}

func (l *library) drawWays(b brush, width, height int) widget.Block {
	text := l.text.Pages
	options := []choiceCard{
		{id: packButton, symbol: searchSymbol, label: l.text.Interface.FindModpack, purpose: text.PackPurpose},
		{id: captureButton, symbol: copySymbol, label: l.text.Replicas.FromMinecraft, purpose: text.CapturePurpose},
		{id: createButton, symbol: createSymbol, label: l.text.Interface.Create, purpose: text.CreatePurpose},
	}
	if l.data.waitsForMinecraft {
		options[1] = choiceCard{id: folderButton, symbol: folderSymbol, label: l.text.Folders.Choose, purpose: l.text.Folders.Waiting}
	}
	var cards []widget.Block
	for _, option := range options {
		cards = append(cards, b.choice(option, width))
	}
	content := widget.Stack(cards...)
	purpose := widget.Text(indented(wrap(text.StartPurpose, width-2*padding, 3), padding))
	above := widget.Stack(widget.Text(""), purpose)
	for _, intro := range []widget.Block{widget.Stack(above, widget.Text("")), above} {
		if sizeOf(intro).Y+sizeOf(content).Y <= height {
			return widget.Stack(intro, content)
		}
	}
	if sizeOf(content).Y <= height {
		return content
	}
	buttons := make([]widget.Block, len(options))
	for i, option := range options {
		buttons[i] = b.button(button{id: option.id, symbol: option.symbol, label: option.label, width: width})
	}
	return widget.Stack(buttons...)
}

// inTheMiddle puts a block beside something taller.
func inTheMiddle(block widget.Block, height int) widget.Block {
	above := (height - sizeOf(block).Y) / 2
	if above <= 0 {
		return block
	}
	return widget.Stack(widget.Text(strings.Repeat("\n", above-1)), block)
}

func indented(text string, columns int) string {
	space := strings.Repeat(" ", columns)
	return space + strings.ReplaceAll(text, "\n", "\n"+space)
}

// choiceCard is a button that needs a sentence to be understood.
type choiceCard struct {
	id      string
	index   int
	symbol  string
	label   string
	purpose string
}

func (b brush) choice(option choiceCard, width int) widget.Block {
	face, title, purpose := b.well, ink(b.Text).Bold(true), ink(b.Muted)
	marker := "  "
	if b.has(option.id, option.index) {
		face, title, purpose = b.Selection, ink(b.Ink).Background(b.Selection).Bold(true), ink(b.Ink).Background(b.Selection)
		marker = "▸ "
	}
	space := width - 2*padding
	block := b.area(widget.Text(
		title.Render(fit(marker+option.symbol+" "+option.label, space))+"\n"+purpose.Render(fit("    "+option.purpose, space)),
	), image.Pt(width, edges+2), face, b.Panel)
	block.Targets = []widget.Target{{ID: option.id, Index: option.index, Area: image.Rectangle{Max: sizeOf(block)}}}
	return block
}
