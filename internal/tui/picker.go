package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

const pickerRow = "picker-row"

// option is one of the answers of a picker.
type option struct {
	title  string
	detail string
}

// picker is a dialog with every answer to a question, such as the launchers that were found.
type picker struct {
	heading string
	// introduction is for a choice that the title does not explain.
	introduction string
	options      []option
	chosen       int
	choose       func(position int) response
	// cancel runs when nothing is chosen.
	cancel tea.Cmd
}

func newPicker(title string, options []string, chosen int, choose func(position int) response) *picker {
	return newDetailedPicker(title, optionsOf(options), chosen, choose)
}

func newDetailedPicker(title string, options []option, chosen int, choose func(position int) response) *picker {
	return &picker{heading: title, options: options, chosen: chosen, choose: choose}
}

func optionsOf(names []string) []option {
	options := make([]option, len(names))
	for i, name := range names {
		options[i].title = name
	}
	return options
}

func (p *picker) title() string { return p.heading }

func (p *picker) first() spot { return spot{pickerRow, p.chosen} }

func (p *picker) leave() response { return response{effect: p.cancel} }

func (p *picker) use(at spot) response { return p.choose(at.index) }

func (p *picker) draw(b brush, size image.Point) widget.Block {
	const widest = 64
	width := min(widest, size.X)
	list := func(height int) widget.Block { return b.options(pickerRow, p.options, width, height) }
	if p.introduction == "" {
		return list(size.Y)
	}
	words := b.boxOf(widget.Text(wrap(p.introduction, width-2*padding, max(1, size.Y/3))), width)
	return widget.Stack(words, list(size.Y-sizeOf(words).Y))
}

// options is a well with answers, each one with what helps to choose it.
func (b brush) options(id string, options []option, width, highest int) widget.Block {
	itemHeight := 1
	for _, one := range options {
		if one.detail != "" {
			itemHeight = 2
		}
	}
	if len(options)*(itemHeight+1)+1+edges > highest {
		itemHeight = 1
	}
	space := inside(image.Pt(width, min(highest, len(options)*(itemHeight+1)+1+edges)))
	draw := func(index, width int, isChosen bool) []string {
		one, name := options[index], b.title
		if isChosen {
			name = b.subject
		}
		if itemHeight == 1 {
			return []string{between(name(one.title), b.quiet(fitDetail(one, width)), width)}
		}
		return []string{fit(name(one.title), width), b.quiet(fit(one.detail, width))}
	}
	return b.wellOf(b.board.rows(b, id, space, len(options), itemHeight, draw), image.Pt(width, space.Y+edges))
}

// fitDetail leaves the space of the name.
func fitDetail(one option, width int) string {
	space := width - widget.WidthOf(one.title) - gutter
	if one.detail == "" || space < 1 {
		return ""
	}
	return fit(one.detail, min(space, widget.WidthOf(one.detail)))
}
