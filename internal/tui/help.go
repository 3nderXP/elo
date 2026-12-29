package tui

import (
	"image"
	"strings"

	"github.com/3nderXP/elo/internal/tui/widget"
)

// helpPage tells how Elo works, and which keys there are.
type helpPage struct{ *board }

func newHelpPage(s *board) *helpPage { return &helpPage{s} }

func (p *helpPage) show(loaded) {}

func (p *helpPage) tip(spot) tip { return tip{} }

func (p *helpPage) first() spot { return spot{id: guideButton} }

func (p *helpPage) use(at spot) response {
	if at.id == guideButton {
		return response{effect: requestGuide}
	}
	return response{}
}

func (p *helpPage) draw(b brush, size image.Point) widget.Block {
	if size.X < narrow {
		return p.drawSteps(b, size)
	}
	side := min((size.X-gutter)/2, 48)
	return widget.Row(gutter, p.drawSteps(b, image.Pt(size.X-side-gutter, size.Y)), p.drawKeysAndMouse(b, image.Pt(side, size.Y)))
}

func (p *helpPage) drawSteps(b brush, size image.Point) widget.Block {
	const number = 3
	space, text := inside(size), p.text.Pages
	guide := b.button(button{id: guideButton, symbol: openSymbol, label: p.text.Guide.Title, width: space.X})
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

func (p *helpPage) drawKeysAndMouse(b brush, size image.Point) widget.Block {
	space, text := inside(size), p.text.Pages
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
