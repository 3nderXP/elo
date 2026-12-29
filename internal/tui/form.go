package tui

import (
	"image"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

const formField = "form-field"

// form asks for values. It stays open until the operation succeeds, so a mistake
// does not cost what was typed.
type form struct {
	heading      string
	introduction string
	fields       []field
	buttons      []button
	submit       func(values []string) tea.Cmd
	exit         tea.Cmd
	problem      string
	// search is nil when no field has a path.
	search *fileSearch
}

// searchable adds a button that opens the file window of the system, if there is one.
func (f *form) searchable(search *fileSearch) *form {
	if search != nil {
		f.search = search
		f.buttons = slices.Insert(f.buttons, 1, search.button)
	}
	return f
}

func (f *form) title() string { return f.heading }

func (f *form) first() spot { return spot{id: formField} }

func (f *form) leave() response { return response{effect: f.exit} }

func (f *form) hold(problem string) { f.problem = problem }

func (f *form) values() []string {
	values := make([]string, len(f.fields))
	for i, field := range f.fields {
		values[i] = field.value()
	}
	return values
}

func (f *form) fieldAt(at spot) *textField {
	if at.id != formField || at.index >= len(f.fields) {
		return nil
	}
	typed, _ := f.fields[at.index].(*textField)
	return typed
}

func (f *form) choiceAt(at spot) (choice, bool) {
	if at.id != formField || at.index >= len(f.fields) {
		return choice{}, false
	}
	options, isChoice := f.fields[at.index].(*choiceField)
	if !isChoice {
		return choice{}, false
	}
	return options.choice(), true
}

func (f *form) use(at spot) response {
	switch at.id {
	case formField:
		return response{overlay: f, focus: f.after(at.index)}
	case acceptButton:
		return response{overlay: f, operation: f.submit(f.values())}
	case browseButton:
		return response{overlay: f, effect: f.search.start()}
	case cancelButton:
		return f.leave()
	}
	return response{overlay: f}
}

// after goes on to the next field. A path that is ready needs nothing else.
func (f *form) after(index int) spot {
	isReady := f.search != nil && f.fieldAt(spot{formField, index}) == f.search.field && f.search.field.value() != ""
	if isReady || index+1 >= len(f.fields) {
		return spot{id: acceptButton}
	}
	return spot{formField, index + 1}
}

func (f *form) receive(message tea.Msg) response {
	answer, isChosen := message.(fileChosen)
	if !isChosen || answer.search != f.search {
		return response{overlay: f}
	}
	f.problem = answer.problem
	if f.search.receive(answer) {
		return response{overlay: f, focus: spot{id: acceptButton}}
	}
	return response{overlay: f}
}

// draw explains the field that has the focus, so nobody has to know the words before.
func (f *form) draw(b brush, size image.Point) widget.Block {
	const widest, explanation = 64, 3
	width := min(widest, size.X)
	blocks := []widget.Block{}
	if f.introduction != "" {
		blocks = append(blocks, b.boxOf(widget.Text(b.quiet(wrap(f.introduction, width-2*padding, size.Y/3))), width))
	}
	answers := b.answers(width, f.buttons)
	free := size.Y - sizeOf(answers).Y
	for _, block := range blocks {
		free -= sizeOf(block).Y
	}
	explained := f.explain(b, width-2*padding, explanation)
	rowHeight := 1 + edges
	needed := func() int { return len(f.fields)*rowHeight + explanation + edges }
	if needed() > free {
		rowHeight--
	}
	hasExplanation := needed() <= free || f.problem != ""
	if hasExplanation {
		blocks = append(blocks, f.drawFields(b, width, free-explanation-edges, rowHeight), b.wellOf(widget.Text(explained), image.Pt(width, explanation+edges)))
	}
	if !hasExplanation {
		blocks = append(blocks, f.drawFields(b, width, free, rowHeight))
	}
	return cut(widget.Stack(append(blocks, answers)...), max(1, size.Y))
}

// drawFields is a list, so the fields that do not fit are still reached.
func (f *form) drawFields(b brush, width, height, rowHeight int) widget.Block {
	l := b.board.list(formField)
	first, end := l.show(len(f.fields), max(1, height/rowHeight), 1)
	labelWidth := 0
	for _, one := range f.fields {
		labelWidth = max(labelWidth, widget.WidthOf(one.label())+gutter)
	}
	labelWidth = min(labelWidth, width/2)
	var rows []widget.Block
	for i := first; i < end; i++ {
		drawn := f.drawField(b, i, labelWidth, width)
		if rowHeight < 1+edges {
			drawn = withoutTop(drawn)
		}
		rows = append(rows, drawn)
	}
	if len(rows) == 0 {
		return widget.Text("")
	}
	return widget.Stack(rows...)
}

func (f *form) drawField(b brush, index, labelWidth, width int) widget.Block {
	const around = 6
	at, one := spot{formField, index}, f.fields[index]
	label := b.quiet(fit(one.label(), labelWidth))
	if typed, isText := one.(*textField); isText {
		return b.field(at, label+typed.shown(b, width-labelWidth-around, b.focus == at), "", width)
	}
	return b.field(at, label+b.title(one.value()), b.caret(at), width)
}

func (f *form) explain(b brush, width, height int) string {
	if f.problem != "" {
		return ink(b.Alert).Render(wrap(f.problem, width, height))
	}
	if b.focus.id != formField || b.focus.index >= len(f.fields) {
		return ""
	}
	return b.quiet(wrap(f.fields[b.focus.index].tip(), width, height))
}

// withoutTop makes a field one row lower, for the smallest terminals.
func withoutTop(field widget.Block) widget.Block {
	_, field.Text, _ = strings.Cut(field.Text, "\n")
	field.Targets[0].Area.Max.Y--
	return field
}

// answers are the buttons of a dialog, one below the other where their names do not fit.
func (b brush) answers(width int, buttons []button) widget.Block {
	if hasAllNames(buttons, width) {
		return b.row(width, buttons...)
	}
	rows := make([]widget.Block, len(buttons))
	for i, one := range buttons {
		rows[i] = b.row(width, one)
	}
	return widget.Stack(rows...)
}
