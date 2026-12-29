package concept

import (
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/tui/scene"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const repository = "github.com/3nderXP/elo"

// links are the buttons of the page about Elo, with where each one goes.
var links = map[string]string{
	codeButton:    repository,
	problemButton: repository + "/issues/new/choose",
	siteButton:    "elomc.netlify.app",
	newsButton:    repository + "/releases",
}

// library is something that Elo is made with.
type library struct {
	symbol, name, license, address string
}

var libraries = []library{
	{"●", "Bubble Tea", "MIT", "github.com/charmbracelet/bubbletea"},
	{"◆", "Lip Gloss", "MIT", "github.com/charmbracelet/lipgloss"},
	{"○", "Bubbles", "MIT", "github.com/charmbracelet/bubbles"},
	{"≈", "Harmonica", "MIT", "github.com/charmbracelet/harmonica"},
	{"≡", "BurntSushi/toml", "MIT", "github.com/BurntSushi/toml"},
	{"§", "Cobra", "Apache 2.0", "github.com/spf13/cobra"},
	{"G", "Go", "BSD", "go.dev"},
}

func (c *Concept) isAbout() bool {
	return !c.isHome() && c.section == settingsSection && c.list(groupTab).chosen() == aboutGroup
}

// showsLand is a page with a landscape of its own, where the wind blows too.
func (c *Concept) showsLand() bool { return c.isAbout() && c.profile >= colorprofile.ANSI256 }

func (c *Concept) drawAbout(b brush, size image.Point) widget.Block {
	text := c.text.Concept.About
	actions := b.row(size.X,
		button{id: codeButton, symbol: "◇", label: text.Code},
		button{id: problemButton, symbol: "!", label: text.Problem},
		button{id: newsButton, symbol: "✦", label: text.News},
		button{id: siteButton, symbol: "→", label: text.Site},
	)
	height := size.Y - sizeOf(actions).Y
	if size.X < narrow {
		return widget.Stack(c.drawAboutAlone(b, image.Pt(size.X, height)), actions)
	}
	side := sideWidth(size.X)
	return widget.Stack(widget.Row(gutter,
		c.drawAboutElo(b, image.Pt(size.X-side-gutter, height)),
		c.drawAboutProject(b, image.Pt(side, height)),
	), actions)
}

// drawAboutElo has the sign in its landscape, above what everybody asks first.
func (c *Concept) drawAboutElo(b brush, size image.Point) widget.Block {
	space := inside(size)
	who, promises := c.identity(b, space.X), c.promises(b, space.X)
	for _, cards := range []widget.Block{widget.Stack(who, promises), who} {
		if view, isWhole := c.drawView(image.Pt(space.X, space.Y-sizeOf(cards).Y)); isWhole {
			return b.wellOf(widget.Stack(view, cards), size)
		}
	}
	return b.wellOf(largest(space.Y, func() widget.Block { return widget.Stack(who, promises) }, func() widget.Block { return who }), size)
}

func (c *Concept) drawAboutAlone(b brush, size image.Point) widget.Block {
	space := inside(size)
	who, notice := c.identity(b, space.X), c.notice(b, space)
	names := func() widget.Block { return widget.Stack(who, c.names(b, space.X)) }
	cards := largest(space.Y-sizeOf(notice).Y, func() widget.Block { return widget.Stack(names(), c.promises(b, space.X)) }, names,
		func() widget.Block { return who }, func() widget.Block { return widget.Text(b.versionLine()) })
	if view, isWhole := c.drawView(image.Pt(space.X, space.Y-sizeOf(cards).Y-sizeOf(notice).Y)); isWhole {
		cards = widget.Stack(view, cards)
	}
	return b.wellOf(apart(cards, notice, space.Y), size)
}

func (c *Concept) identity(b brush, width int) widget.Block {
	inner := width - 2*padding
	return b.cardOf(widget.Text(fit(b.versionLine(), inner)+"\n"+b.quiet(wrap(c.text.Settings.AboutText, inner, 3))), width)
}

func (b brush) versionLine() string {
	return b.subject("Elo v0.13.0") + b.quiet(" · ") + linked("GPL-3.0", repository+"/blob/main/LICENSE") + b.quiet(" · ~/.elo")
}

// promises are beside each other where they fit.
func (c *Concept) promises(b brush, width int) widget.Block {
	inner := width - 2*padding
	var lines []string
	for _, promise := range c.text.Concept.About.Promises {
		said := ink(b.Accent).Bold(true).Render("✓ ") + promise
		last := len(lines) - 1
		if last >= 0 && lipgloss.Width(lines[last]+said)+gutter <= inner {
			lines[last] += strings.Repeat(" ", gutter) + said
			continue
		}
		lines = append(lines, ansi.Truncate(said, inner, "…"))
	}
	return b.cardOf(widget.Text(strings.Join(lines, "\n")), width)
}

// drawView is a small landscape with the sign. It is only whole where a sign fits in it.
func (c *Concept) drawView(size image.Point) (view widget.Block, isWhole bool) {
	const enough, margins = 14, 2
	logo, isWhole := c.signFor(image.Pt(size.X-margins, min(size.Y-margins, max(enough, size.Y/2))))
	if !isWhole {
		return widget.Block{}, false
	}
	canvas := lipgloss.NewCanvas(size.X, size.Y)
	if c.showsLand() {
		scene.Draw(c.themes[c.theme()].Scene, size, c.wind).Draw(canvas, canvas.Bounds())
	}
	logo.stamp(canvas, size.Sub(logo.art.cells()).Div(2))
	return widget.Text(canvas.Render()), true
}

// drawAboutProject has who makes Elo, and what with.
func (c *Concept) drawAboutProject(b brush, size image.Point) widget.Block {
	space := inside(size)
	notice := c.notice(b, space)
	left := space.Y - sizeOf(notice).Y
	made := c.madeWith(b, space.X)
	with := func(people func(brush, int) widget.Block) func() widget.Block {
		return func() widget.Block { return widget.Stack(people(b, space.X), made) }
	}
	return b.wellOf(apart(largest(left, with(c.portraits), with(c.names),
		func() widget.Block { return c.portraits(b, space.X) }, func() widget.Block { return c.names(b, space.X) },
	), notice, space.Y), size)
}

func (c *Concept) notice(b brush, space image.Point) widget.Block {
	return widget.Text(b.quiet(wrap(c.text.Concept.About.Notice, space.X, space.Y/2)))
}

type person struct {
	name, role string
	head       func() bitmap
}

func (c *Concept) people() []person {
	text := c.text.Concept.About
	return []person{{"3nderXP", text.Creator, wanderer}, {"DaviCostaL", text.Highlight, explorer}}
}

func (c *Concept) names(b brush, width int) widget.Block {
	var pairs [][2]string
	for _, one := range c.people() {
		pairs = append(pairs, [2]string{one.name, one.role})
	}
	return b.cardOf(widget.Stack(widget.Text(b.heading(c.text.Concept.About.People)), b.facts(width-2*padding, pairs...)), width)
}

// portraits are beside each other where the names fit.
func (c *Concept) portraits(b brush, width int) widget.Block {
	const between = 2
	inner, among := width-2*padding, c.people()
	each, widest := (inner-between)/len(among), 0
	drawn := make([]widget.Block, len(among))
	for i, one := range among {
		head := c.icon("head of "+one.name, 1, b.card, func() image.Image { return one.head().picture() })
		words := widget.Text(b.title(linked(one.name, "github.com/"+one.name)) + "\n" + b.quiet(one.role))
		drawn[i] = widget.Row(gutter-1, head, inTheMiddle(words, iconSide/2))
		widest = max(widest, sizeOf(drawn[i]).X)
	}
	title, blank := widget.Text(b.heading(c.text.Concept.About.People)), widget.Text("")
	if widest > each {
		return b.cardOf(widget.Stack(title, blank, drawn[0], blank, drawn[1]), width)
	}
	drawn[0].Text = paint(drawn[0].Text, image.Pt(each, sizeOf(drawn[0]).Y), b.Text, b.card)
	return b.cardOf(widget.Stack(title, blank, widget.Row(between, drawn...)), width)
}

const librarySlot = "library"

// madeWith has the libraries as the items of an inventory, and below them which one is chosen.
func (c *Concept) madeWith(b brush, width int) widget.Block {
	const slotHeight, gap = 3, 1
	inner, l, slotWidth := width-2*padding, c.list(librarySlot), 5
	if len(libraries)*(slotWidth+gap)-gap > inner {
		slotWidth = 3
	}
	columns := min(len(libraries), max(1, (inner+gap)/(slotWidth+gap)))
	l.show(len(libraries), len(libraries), columns)
	var rows []widget.Block
	for first := 0; first < len(libraries); first += columns {
		var row []widget.Block
		for i := first; i < min(first+columns, len(libraries)); i++ {
			row = append(row, b.librarySlot(i, i == l.chosen(), image.Pt(slotWidth, slotHeight)))
		}
		rows = append(rows, widget.Row(gap, row...))
	}
	about, chosen := c.text.Concept.About, libraries[l.chosen()]
	name := b.title(linked(chosen.name, chosen.address)) + b.quiet(" · "+chosen.license)
	rows = append(rows, widget.Text(between(name, b.quiet(about.Uses[l.chosen()]), inner)))
	return b.cardOf(widget.Stack(append([]widget.Block{widget.Text(b.heading(about.MadeWith))}, rows...)...), width)
}

func (b brush) librarySlot(index int, isChosen bool, size image.Point) widget.Block {
	face, style, label := b.well, ink(b.Structure), libraries[index].symbol
	if isChosen {
		face, style = b.Stone, ink(b.Text).Bold(true)
	}
	if b.has(librarySlot, index) {
		face, style = b.Selection, ink(b.Ink).Bold(true)
		label = "▸" + centered(label, size.X-2) + "◂"
	}
	return widget.Block{
		Text:    b.edge("▄", size.X, face, b.card) + "\n" + style.Background(face).Render(centered(label, size.X)) + "\n" + b.edge("▀", size.X, face, b.card),
		Targets: []widget.Target{{ID: librarySlot, Index: index, Area: image.Rectangle{Max: size}}},
	}
}

// linked can be opened by the terminal, which shows it as any other text where it cannot.
func linked(text, address string) string {
	return lipgloss.NewStyle().Hyperlink("https://" + address).Render(text)
}

// openLink only tells what the program would do.
func (c *Concept) openLink(address string) {
	c.toast = c.text.Concept.About.Opens(strings.TrimSuffix(address, "/new/choose"))
}

// The heads are characters made for Elo, and not portraits.
func wanderer() bitmap {
	return paintArt([]string{
		"kkkkkkkk",
		"kdkkkkdk",
		"kkkddkkk",
		"kkkkkkkk",
		"lpplllpp",
		"kkkkkkkk",
		"kkdkkdkk",
		"kkkkkkkk",
	}, map[rune]color.Color{'k': rgb("#17141C"), 'd': rgb("#2A2433"), 'l': rgb("#E9A8FF"), 'p': rgb("#B23BE0")})
}

func explorer() bitmap {
	return paintArt([]string{
		"gggggggg",
		"ghhhhhhg",
		"ghsshhsg",
		"gssssssg",
		"gwbsswbg",
		"gssssssg",
		"dgsmmsgd",
		"ddggggdd",
	}, map[rune]color.Color{
		'g': rgb("#4F8A5B"), 'd': rgb("#39664A"), 'h': rgb("#3B2A22"), 's': rgb("#D9A77F"), 'w': rgb("#F0F0EC"), 'b': rgb("#3D6FA8"), 'm': rgb("#A86B52"),
	})
}
