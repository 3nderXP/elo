package tui

import (
	"image"
	"slices"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	listingRow  = "listing:row"
	listingMark = "listing:mark"

	listingWidth = 76
)

// listed is what a listing shows, and what can be done with it.
type listed interface {
	columns() []string
	rows() [][]string
	// details explains a row, because the table has only a few words.
	details(position int) string
	buttons(position int) []widget.Button
	// choose answers a button of a row. The listing closes unless the response has it.
	choose(button string, position int, open *listing) response
}

// markable is a list whose rows can be chosen many at a time. Its rows start with the mark.
type markable interface {
	listed
	mark(position int)
}

// offered opens a window when an operation has what it shows, or shows it again.
type offered struct{ window overlay }

func offer(window overlay) tea.Cmd { return func() tea.Msg { return offered{window: window} } }

// listing is a window with a table, the details of the selected row, and buttons.
type listing struct {
	title   string
	content listed
	cursor  widget.Cursor
	button  int
}

func (l *listing) width() int { return listingWidth }

func (l *listing) draw(palette theme.Palette, size image.Point) widget.Block {
	width := widget.Window{Size: image.Pt(size.X, 0)}.ContentSize().X
	buttons := actionButtons(palette, shapeForTools(size.Y), width, l.focusedButton(), l.buttons()...)
	details := lipgloss.NewStyle().Foreground(palette.Muted).Width(width).Render(l.content.details(l.cursor.Position()))

	const gaps, usualDetails = 3, 4
	free := size.Y - widget.WindowSize(image.Pt(0, gaps)).Y - lipgloss.Height(buttons.Text)
	detailsHeight := min(max(usualDetails, lipgloss.Height(details)), free/2)
	table := widget.Table{ID: listingRow, Columns: l.content.columns(), Rows: l.content.rows(), Cursor: &l.cursor}
	space := image.Pt(width, min(free-detailsHeight, len(table.Rows)+widget.TableHeaderHeight))

	content := widget.Stack(
		widget.Text(""),
		l.withMarks(table.Draw(palette, space, true)),
		widget.Text(""),
		widget.Text(lipgloss.NewStyle().Height(detailsHeight).MaxHeight(detailsHeight).Render(details)),
		widget.Text(""),
		widget.Centered(width, buttons),
	)
	return widget.Window{
		Title: l.title, Focused: true, Controls: widget.OnlyClose, Material: widget.Wood,
		Size: widget.WindowSize(image.Pt(width, lipgloss.Height(content.Text))),
	}.Draw(palette, content)
}

// withMarks lets a click on the mark choose the row, and one on the rest only select it.
func (l *listing) withMarks(table widget.Block) widget.Block {
	if _, canMark := l.content.(markable); !canMark {
		return table
	}
	const cursorAndMark = 6
	for _, row := range table.Targets {
		if row.ID == listingRow {
			row.ID, row.Area.Max.X = listingMark, row.Area.Min.X+cursorAndMark
			table.Targets = append(table.Targets, row)
		}
	}
	return table
}

func (l *listing) buttons() []widget.Button { return l.content.buttons(l.cursor.Position()) }

// focusedButton is within the buttons of the selected row, which may be fewer.
func (l *listing) focusedButton() int { return max(0, min(l.button, len(l.buttons())-1)) }

func (l *listing) update(message tea.Msg) response {
	key, pressed := message.(tea.KeyPressMsg)
	if !pressed {
		return response{overlay: l}
	}
	if rows, vertical := rowsOf(key.String()); vertical {
		l.cursor.MoveBy(rows, len(l.content.rows()))
		return response{overlay: l}
	}
	return l.press(key.String())
}

func (l *listing) press(key string) response {
	buttons, focused := l.buttons(), l.focusedButton()
	switch key {
	case "esc":
		return response{}
	case "space":
		l.mark(l.cursor.Position())
	case "enter":
		return l.choose(focused)
	case "right", "tab":
		l.button = (focused + 1) % max(1, len(buttons))
	case "left", "shift+tab":
		l.button = (focused + len(buttons) - 1) % max(1, len(buttons))
	}
	return response{overlay: l}
}

func (l *listing) choose(button int) response {
	buttons := l.buttons()
	if len(buttons) == 0 {
		return response{overlay: l}
	}
	return l.content.choose(buttons[button].ID, l.cursor.Position(), l)
}

// clickButton ignores the other parts of the window, such as its title.
func (l *listing) clickButton(id string) response {
	isButton := slices.ContainsFunc(l.buttons(), func(button widget.Button) bool { return button.ID == id })
	if !isButton {
		return response{overlay: l}
	}
	return l.content.choose(id, l.cursor.Position(), l)
}

func (l *listing) mark(position int) {
	if content, canMark := l.content.(markable); canMark {
		content.mark(position)
	}
}

func (l *listing) click(target widget.Target) response {
	switch target.ID {
	case widget.CloseButton:
		return response{}
	case listingRow, listingMark:
		l.cursor.MoveTo(target.Index, len(l.content.rows()))
	default:
		return l.clickButton(target.ID)
	}
	if target.ID == listingMark {
		l.mark(target.Index)
	}
	return response{overlay: l}
}
