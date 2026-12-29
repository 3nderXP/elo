package concept

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	moreRow      = "more-row"
	acceptButton = "accept"
	cancelButton = "cancel"
)

type choice struct {
	symbol string
	label  string
	// isDangerous is for what cannot be undone, which has another color.
	isDangerous bool
}

type choices struct {
	title string
	items []choice
}

// moreChoices has everything that is not the main action, by what the user wants to do.
func (c *Concept) moreChoices() []choices {
	text := c.text.Workshop
	return []choices{
		{text.Update, []choice{
			{symbol: "↻", label: text.UpdateAddons}, {symbol: "▥", label: text.UpdateModpack}, {symbol: "▣", label: text.ChangeVersion},
		}},
		{c.text.Concept.Repair, []choice{
			{symbol: "⌕", label: text.CheckProblems}, {symbol: "≡", label: text.CleanUp}, {symbol: "↺", label: text.UndoLast},
		}},
		{c.text.Concept.Organize, []choice{
			{symbol: "◩", label: text.ChangeIcon}, {symbol: "⧉", label: c.text.Replicas.Duplicate}, {symbol: "↑", label: c.text.Exports.Export},
			{symbol: "✕", label: c.text.Interface.RemoveInstance, isDangerous: true},
		}},
	}
}

func (c *Concept) drawOverlay() widget.Placed {
	b := c.brush()
	title, content := c.text.Concept.MoreOptions, c.drawMore(b)
	if c.overlay == playOverlay {
		title, content = c.text.Interface.Play, c.drawPlay(b)
	}
	content = widget.Stack(widget.Text(""), widget.Row(0, widget.Text(" "), content, widget.Text(" ")), widget.Text(""))
	window := widget.Window{
		Title: title, Size: widget.WindowSize(sizeOf(content)), Focused: true,
		Controls: widget.OnlyClose, Material: widget.Wood,
	}
	block := window.Draw(b.Palette, content)
	corner := c.size.Sub(sizeOf(block)).Div(2)
	return placeAt(block, image.Pt(max(0, corner.X), max(0, corner.Y)))
}

// drawMore has the groups side by side, or one below the other in a narrow terminal.
func (c *Concept) drawMore(b brush) widget.Block {
	const width, isNarrow = 30, 104
	var columns []widget.Block
	index := 0
	for _, group := range c.moreChoices() {
		lines := []widget.Block{widget.Text(b.heading(fit(group.title, width))), widget.Text(b.quiet(strings.Repeat("─", width)))}
		for _, item := range group.items {
			lines = append(lines, b.choice(index, item, width))
			index++
		}
		columns = append(columns, widget.Stack(lines...))
	}
	if c.size.X < isNarrow {
		return widget.Stack(columns...)
	}
	return widget.Row(gapX+1, columns...)
}

func (b brush) choice(index int, item choice, width int) widget.Block {
	style, marker := ink(b.Text), "  "
	if item.isDangerous {
		style = ink(b.Alert)
	}
	if b.has(moreRow, index) {
		style, marker = ink(b.Ink).Background(b.Selection).Bold(true), "▸ "
	}
	return widget.Block{
		Text:    style.Render(fit(marker+item.symbol+" "+item.label, width)),
		Targets: []widget.Target{{ID: moreRow, Index: index, Area: image.Rect(0, 0, width, 1)}},
	}
}

func (c *Concept) drawPlay(b brush) widget.Block {
	const width = 50
	shown := c.selected()
	words := widget.Stack(
		widget.Text(ink(b.Selection).Bold(true).Render(shown.name)),
		widget.Text(b.quiet(c.describe(shown))),
		widget.Text(""),
		widget.Text(wrap(c.text.Concept.PlayAnswer, width-iconSide-gapX-1, 5)),
	)
	return widget.Stack(
		widget.Row(gapX+1, c.icons.ofInstance(shown, 1, b.Panel), words),
		widget.Text(""),
		widget.Row(gapX,
			b.button(button{id: acceptButton, symbol: "▷", label: c.text.Interface.Play, weight: primary, width: 30}),
			b.button(button{id: cancelButton, label: c.text.Interface.Cancel, width: width - 30 - gapX}),
		),
	)
}

// drawDownload is the experience bar of the game. It never covers what the user does.
func (c *Concept) drawDownload() widget.Placed {
	b, area := c.brush(), c.hotbarArea()
	width := min(c.size.X, max(60, area.Dx()))
	label := " " + c.text.Interface.Downloading + " " + sampleAddons[5].name + " "
	amount := " " + strconv.Itoa(c.percent()) + "% "
	space := max(1, width-lipgloss.Width(label)-lipgloss.Width(amount))
	filled := space * c.percent() / 100
	bar := func(face color.Color, count int) string {
		return ink(face).Background(b.Ink).Render(strings.Repeat("▬", count))
	}
	words := ink(b.Text).Background(b.Ink)
	line := words.Render(label) + bar(b.Accent, filled) + bar(b.Stone, space-filled) + ink(b.Accent).Background(b.Ink).Bold(true).Render(amount)
	return placeAt(widget.Text(line), image.Pt((c.size.X-width)/2, max(0, area.Min.Y-1)))
}

func (c *Concept) drawToast() widget.Placed {
	const width = 44
	toast := widget.Toast{
		Heading: c.text.Interface.Done,
		Message: c.text.Browser.Installed(sampleAddons[5].name, sampleInstances[0].name),
	}.Draw(c.palette(), min(width, c.size.X))
	return placeAt(toast, image.Pt(max(0, c.size.X-sizeOf(toast).X-1), 1))
}

// drawKeys says what can be compared. It is of the sketch, and not of the design.
func (c *Concept) drawKeys() widget.Placed {
	b := c.brush()
	text := " " + c.text.Concept.Keys + " "
	return placeAt(widget.Text(ink(b.Ink).Background(b.Structure).Render(fit(text, min(c.size.X, lipgloss.Width(text))))), image.Point{})
}

func number(value int) string { return strconv.Itoa(value) }
