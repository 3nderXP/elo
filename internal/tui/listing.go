package tui

import (
	"image"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	listingRow = "listing-row"
	// markBox is the mark of a row, which a click changes at once.
	markBox = "listing-mark"

	listingWidth = 84
)

// record is a row of a listing. Its state tells what matters most about it.
type record struct {
	name   string
	state  string
	detail string
}

// listed is what a listing shows, and what can be done with it.
type listed interface {
	records() []record
	// details explains a row, because the row has only a few words.
	details(position int) string
	buttons(position int) []button
	// choose answers a button of a row. The listing closes unless the response has it.
	choose(button string, position int, open *listing) response
}

// markable is a list whose rows can be chosen many at a time.
type markable interface {
	listed
	isMarked(position int) bool
	mark(position int)
}

// offered opens a window when an operation has what it shows, or shows it again.
type offered struct{ window overlay }

func offer(window overlay) tea.Cmd { return func() tea.Msg { return offered{window: window} } }

// listing is a window with rows, the details of the chosen one, and buttons.
type listing struct {
	heading string
	content listed
	chosen  int
	cursor  widget.Cursor // of the details
}

func (l *listing) title() string { return l.heading }

func (l *listing) first() spot { return spot{listingRow, l.chosen} }

func (l *listing) leave() response { return response{} }

func (l *listing) focused(at spot) tea.Cmd {
	if at.id == listingRow && at.index != l.chosen {
		l.chosen, l.cursor = at.index, widget.Cursor{}
	}
	return nil
}

func (l *listing) use(at spot) response {
	content, canMark := l.content.(markable)
	switch {
	case canMark && (at.id == listingRow || at.id == markBox):
		content.mark(at.index)
		return response{overlay: l, focus: spot{listingRow, at.index}}
	case at.id == listingRow:
		return response{overlay: l, focus: l.firstButton()}
	}
	return l.content.choose(at.id, l.chosen, l)
}

func (l *listing) firstButton() spot {
	buttons := l.content.buttons(l.chosen)
	if len(buttons) == 0 {
		return spot{}
	}
	return spot{id: buttons[0].id}
}

func (l *listing) draw(b brush, size image.Point) widget.Block {
	const mostDetails, rowHeight = 7, 2
	width := min(listingWidth, size.X)
	records := l.content.records()
	l.chosen = max(0, min(l.chosen, len(records)-1))
	buttons := b.answers(width, l.content.buttons(l.chosen))
	details := b.reading(l.content.details(l.chosen), &l.cursor, width, min(mostDetails, size.Y/3)+edges)
	missing := min(mostDetails, size.Y/3) + edges - sizeOf(details).Y
	free := size.Y - sizeOf(buttons).Y - sizeOf(details).Y - missing
	itemHeight := rowHeight
	if free < 2*(rowHeight+1)+1+edges {
		itemHeight = 1
	}
	space := inside(image.Pt(width, min(free, len(records)*(itemHeight+1)+1+edges)))
	rows := b.board.rows(b, listingRow, space, len(records), itemHeight, l.recordRow(b, records, itemHeight))
	blocks := []widget.Block{b.wellOf(l.withMarks(rows), image.Pt(width, space.Y+edges)), details}
	if missing > 0 {
		blocks = append(blocks, widget.Text(strings.Repeat("\n", missing-1)))
	}
	return widget.Stack(append(blocks, buttons)...)
}

const markWidth = 4

func (l *listing) recordRow(b brush, records []record, height int) rowDrawing {
	marks, canMark := l.content.(markable)
	return func(index, width int, isChosen bool) []string {
		one, name, mark := records[index], b.title, ""
		if isChosen {
			name = b.subject
		}
		if canMark {
			mark = b.quiet("[ ] ")
			if marks.isMarked(index) {
				mark = ink(b.Accent).Bold(true).Render("[" + acceptSymbol + "] ")
			}
		}
		title := between(mark+name(one.name), one.state, width)
		if height == 1 {
			return []string{title}
		}
		return []string{title, b.quiet(fit(strings.Repeat(" ", widget.WidthOf(mark))+one.detail, width))}
	}
}

// withMarks lets a click on the mark choose the row, and one on the rest only select it.
func (l *listing) withMarks(rows widget.Block) widget.Block {
	if _, canMark := l.content.(markable); !canMark {
		return rows
	}
	for _, row := range rows.Targets {
		if row.ID == listingRow {
			row.ID, row.Area.Max.X = markBox, row.Area.Min.X+gutter+markWidth
			rows.Targets = append(rows.Targets, row)
		}
	}
	return rows
}
