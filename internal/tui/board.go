package tui

import (
	"image"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// board is what pages and dialogs share: the language, what the terminal can show, the pictures,
// and the lists, with what is chosen in each one.
type board struct {
	look
	text     i18n.Messages
	focus    spot
	lists    map[string]*list
	gallery  *gallery
	icons    *icons
	albums   *albums
	drawings drawings
	// pageWidth is the inside of the window, as it was last drawn.
	pageWidth int
}

// isNarrow has no space for the details beside a list.
func (s *board) isNarrow() bool { return s.pageWidth < narrow }

func newBoard(text i18n.Messages, icons *icons, look look) *board {
	return &board{
		look: look, text: text, icons: icons, lists: map[string]*list{}, gallery: newGallery(image.Point{}), drawings: newDrawings(),
	}
}

// brush has the focus where the user sees it. A field keeps it while its menu is open.
func (s *board) brush() brush { return s.brushWith(s.palette(), s.focus) }

func (s *board) brushWith(palette theme.Palette, focus spot) brush {
	made := newBrush(palette, focus, s.profile)
	made.board = s
	return made
}

// isCompact is a usual terminal on a small screen, such as one with 768 rows of pixels. What is
// only large leaves its place to the content.
func (s *board) isCompact() bool {
	const roomy = 48
	return s.size.Y < roomy
}

// content is a page or a dialog. The application knows where everything was drawn, so a content
// only tells what each thing does.
type content interface {
	draw(b brush, size image.Point) widget.Block
	// first is what has the focus when it opens.
	first() spot
	// use is enter, or a click, on something that has the focus.
	use(at spot) response
}

// page is the inside of the window.
type page interface {
	content
	show(data loaded)
	// tip explains what has the focus, or is empty when its name is enough.
	tip(at spot) tip
}

// overlay is a window over everything else, which takes all the input while it is open.
type overlay interface {
	content
	title() string
	// leave is esc, or the button that closes it.
	leave() response
}

// typist has text fields. The answer is nil for everything else.
type typist interface{ fieldAt(at spot) *textField }

// chooser has fields with options.
type chooser interface{ choiceAt(at spot) (choice, bool) }

// observer does something when the focus changes, such as asking for the next results.
type observer interface{ focused(at spot) tea.Cmd }

// scroller asks for more when the user only moves the view.
type scroller interface{ wheeled() tea.Cmd }

// endless has a list whose next rows are asked for while the user gets to them.
type endless interface {
	goesOnAfter(at spot) bool
	nextPage() tea.Cmd
}

// keyed has keys that use something of the page from anywhere in it.
type keyed interface{ keys() map[string]spot }

// listener receives the answers to commands of its own.
type listener interface {
	receive(message tea.Msg) response
}

// stepped is an overlay where esc only goes back a step, and the button of the window leaves all.
type stepped interface{ abandon() response }

// scenic is an overlay that may need the landscape without a window in front of it.
type scenic interface{ isScenic() bool }

// asking is an overlay with answers of the user, which a problem must not throw away.
type asking interface{ hold(problem string) }

// choice is a field with options: a switch when there are two opposite ones, or a menu.
type choice struct {
	options  []string
	chosen   int
	isSwitch bool
	choose   func(position int) response
	// hasThemes shows the theme with the cursor in the landscape of the page. Elo only changes when
	// the user chooses it.
	hasThemes bool
}

// response tells what the application does after some input.
type response struct {
	overlay   overlay // nil closes the one that is open
	operation tea.Cmd // changes files, so the application waits for it
	effect    tea.Cmd // anything else, such as leaving
	focus     spot    // empty when it stays where it is
}

// tip explains something whose name is not enough.
type tip struct {
	title string
	text  string
}

func (t tip) exists() bool { return t.text != "" }

// tipOf explains a button that has a text in texts.
func tipOf(buttons []button, at spot, texts map[string]string) tip {
	focused := slices.IndexFunc(buttons, func(one button) bool { return one.id == at.id })
	if focused < 0 || texts[at.id] == "" {
		return tip{}
	}
	return tip{title: buttons[focused].label, text: texts[at.id]}
}
