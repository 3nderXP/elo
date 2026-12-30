package tui

import (
	"image"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	acceptButton  = "accept"
	cancelButton  = "cancel"
	anotherButton = "another"
)

// question is a dialog that runs an operation when it is accepted.
type question struct {
	heading string
	text    string
	buttons []button
	focused spot
	cursor  widget.Cursor
	accept  tea.Cmd
	another tea.Cmd
	dismiss tea.Cmd
}

func newQuestion(ask asked, cancel string) *question {
	buttons := []button{{id: acceptButton, symbol: acceptSymbol, label: ask.accept, weight: primary}}
	focused := spot{id: acceptButton}
	if ask.destructive {
		buttons[0].symbol, buttons[0].weight, buttons[0].takesSpare = closeSymbol, danger, true
		focused.id = cancelButton
	}
	if ask.another.label != "" {
		buttons = append(buttons, button{id: anotherButton, label: ask.another.label})
	}
	return &question{
		heading: ask.title, text: ask.question, focused: focused,
		buttons: append(buttons, button{id: cancelButton, label: cancel}),
		accept:  ask.apply, another: ask.another.ask, dismiss: ask.dismiss,
	}
}

// newNotice makes a dialog that only has to be read.
func newNotice(text i18n.Messages, title, message string) *question {
	return &question{
		heading: title, text: message, focused: spot{id: cancelButton},
		buttons: []button{{id: cancelButton, label: text.Interface.Accept}},
	}
}

func (q *question) title() string { return q.heading }

func (q *question) first() spot { return q.focused }

func (q *question) leave() response { return response{effect: q.dismiss} }

func (q *question) view() *widget.Scroll { return &q.cursor.Scroll }

func (q *question) use(at spot) response {
	switch at.id {
	case acceptButton:
		return response{operation: q.accept}
	case anotherButton:
		return response{operation: q.another}
	}
	return q.leave()
}

func (q *question) draw(b brush, size image.Point) widget.Block {
	const widest = 60
	width := min(widest, size.X)
	answers := b.answers(width, q.buttons)
	return widget.Stack(b.reading(q.text, &q.cursor, width, size.Y-sizeOf(answers).Y), answers)
}

// reading is a well with a text, which scrolls where it does not fit.
func (b brush) reading(text string, cursor *widget.Cursor, width, highest int) widget.Block {
	inner := image.Pt(width-2*padding, max(1, highest-edges))
	lines := strings.Split(ansi.Wrap(text, max(1, inner.X), ""), "\n")
	inner.Y = min(inner.Y, len(lines))
	first, end := cursor.Show(len(lines), inner.Y, 1)
	for i, line := range lines {
		if strings.HasPrefix(line, warningSymbol) {
			lines[i] = ink(b.Alert).Render(line)
		}
	}
	shown := widget.Block{
		Text:    widget.Paint(strings.Join(lines[first:end], "\n"), inner, b.Text, b.well),
		Targets: []widget.Target{{ID: widget.ScrollArea, Area: image.Rectangle{Max: inner}, Scroll: &cursor.Scroll}},
	}
	if len(lines) > inner.Y {
		shown = widget.Row(0, shown, cursor.Bar(b.Palette, inner.Y))
	}
	return b.wellOf(shown, image.Pt(width, inner.Y+edges))
}

// drawOverlay puts a dialog in its window, which is as large as what is in it.
func (a *App) drawOverlay() widget.Placed {
	content := a.overlay.draw(a.brushWith(a.palette(), a.focused()), image.Pt(a.size.X-4, a.dialogHeight()))
	window := widget.Window{
		Title: a.overlay.title(), Focused: true, Controls: widget.OnlyClose, Material: widget.Wood, Footer: a.drawDialogFooter, IsTall: a.hasTallBars(),
	}
	drawn, space := window.Around(sizeOf(content)).Draw(a.palette(), content), a.workspace()
	if a.isHome() {
		space = a.homeSpace()
	}
	if sizeOf(drawn).Y > space.Y || a.isScenic() {
		space = a.size
	}
	return placeInTheMiddle(drawn, space)
}

func (a *App) drawMovingOverlay() widget.Placed {
	placed := a.drawOverlay()
	a.dialogAtRest = placed
	if !a.reveal.IsMoving() {
		return placed
	}
	visible := a.reveal.Current()
	return widget.Placed{Block: widget.Reveal(placed.Block, visible.Dy()), Area: visible}
}

func (s *board) dialogHeight() int {
	const margins, taller = 4, 5
	if s.hasTallBars() {
		return s.size.Y - taller
	}
	return s.size.Y - margins
}

func (a *App) drawDialogFooter(width int) string {
	text := a.text.Pages.Hints
	if a.isWorking {
		return fit(ink(a.palette().Accent).Bold(true).Render(a.spinner.View()+" "+a.text.Interface.Working), width)
	}
	if _, hasPages := a.overlay.(pageable); hasPages {
		return fit(text.Change+" · "+text.Back, width)
	}
	hints := text.Move + " · " + text.Choose + " · " + text.Back
	if widget.WidthOf(hints) > width {
		hints = text.Choose + " · " + text.Back
	}
	return fit(hints, width)
}
