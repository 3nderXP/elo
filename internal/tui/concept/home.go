package concept

import (
	"image"
	"strings"

	"github.com/3nderXP/elo/internal/tui/widget"
)

type placedLogo struct {
	art    bitmap
	corner image.Point
}

// drawHome is the title screen: what was played last, one key away.
func (c *Concept) drawHome() (widget.Placed, placedLogo) {
	const gap, margin = 1, 1
	b, space := c.brush(), c.workspace()
	window := c.drawFirstWindow(b, space)
	size := sizeOf(window)

	logo := placedLogo{art: c.icons.logo(b.Palette, c.theme(), 2)}
	if space.Y < size.Y+logo.art.cells().Y+gap+2*margin {
		logo.art = c.icons.logo(b.Palette, c.theme(), 1)
	}
	height := logo.art.cells().Y + gap + size.Y
	if height > space.Y {
		logo.art, height = newBitmap(image.Point{}), size.Y
	}
	top := max(0, (space.Y-height)/2)
	logo.corner = image.Pt((space.X-logo.art.size.X)/2, top)
	return placeAt(window, image.Pt((space.X-size.X)/2, top+height-size.Y)), logo
}

func (c *Concept) drawFirstWindow(b brush, space image.Point) widget.Block {
	const widest, frame = 72, 4
	width := min(widest, space.X-frame)
	title, content := c.text.Concept.Continue, c.drawLastPlayed(b, width, space.Y-frame)
	if c.options.IsNew {
		title, content = c.text.Concept.Start, c.drawStart(b, width, space.Y-frame)
	}
	window := widget.Window{
		Title: title, Focused: c.isHome() && c.overlay == noOverlay, Controls: widget.OnlyClose, Footer: c.drawFooter,
	}
	return window.Around(sizeOf(content)).Draw(b.Palette, content)
}

func (c *Concept) drawLastPlayed(b brush, width, height int) widget.Block {
	last, text := c.playing(), c.text.Interface
	buttons := b.row(width,
		button{id: playButton, symbol: "▷", label: text.Play, weight: primary},
		button{id: openButton, symbol: "→", label: text.Open},
		button{id: switchButton, symbol: "▦", label: c.text.Concept.Switch},
		button{id: secretButton, symbol: "✦"},
	)
	space := inside(image.Pt(width, height-sizeOf(buttons).Y))
	words := append(c.describe(b, last), b.quiet(c.contentsOf(last)))
	facts := func(height int) widget.Block { return widget.Text(strings.Join(words[:min(height, len(words))], "\n")) }
	content := largest(space.Y,
		func() widget.Block {
			return widget.Row(padding+1, c.icon(last.name, 2, b.well, last.picture), inTheMiddle(facts(len(words)), iconSide))
		},
		func() widget.Block {
			return widget.Row(padding, c.icon(last.name, 1, b.well, last.picture), facts(iconSide/2))
		},
	)
	const tall = 24
	if height < tall {
		content = widget.Row(padding, c.icon(last.name, 1, b.well, last.picture), facts(iconSide/2))
	}
	return widget.Stack(b.boxOf(content, width), buttons)
}

// inTheMiddle puts a block beside something taller.
func inTheMiddle(block widget.Block, height int) widget.Block {
	above := (height - sizeOf(block).Y) / 2
	if above <= 0 {
		return block
	}
	return widget.Stack(widget.Text(strings.Repeat("\n", above-1)), block)
}

// drawStart is the first time: the ways to have an instance, the easiest one first.
func (c *Concept) drawStart(b brush, width, height int) widget.Block {
	text := c.text.Concept
	options := []choiceCard{
		{id: packButton, symbol: "⌕", label: c.text.Interface.FindModpack, purpose: text.PackPurpose},
		{id: captureButton, symbol: "⧉", label: c.text.Replicas.FromMinecraft, purpose: text.CapturePurpose},
		{id: createButton, symbol: "+", label: c.text.Interface.Create, purpose: text.CreatePurpose},
	}
	var cards []widget.Block
	for _, option := range options {
		cards = append(cards, b.choice(option, width))
	}
	content := widget.Stack(cards...)
	purpose := widget.Text(indented(wrap(text.StartPurpose, width-2*padding, 3), padding))
	if intro := widget.Stack(widget.Text(""), purpose); sizeOf(intro).Y+sizeOf(content).Y <= height {
		return widget.Stack(intro, content)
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
