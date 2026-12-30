package tui

import (
	"image"
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/github"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	codeButton    = "code"
	problemButton = "problem"
	siteButton    = "site"
	newsButton    = "news"
)

const repository = "github.com/3nderXP/elo"

// links are the buttons of the page about Elo, with where each one goes.
var links = map[string]string{
	codeButton:    repository,
	problemButton: repository + "/issues/new/choose",
	siteButton:    "elomc.netlify.app",
	newsButton:    repository + "/releases",
}

// dependency is something that Elo is made with.
type dependency struct{ name, license, address string }

var dependencies = []dependency{
	{"Go", "BSD", "go.dev"},
	{"Bubble Tea", "MIT", "github.com/charmbracelet/bubbletea"},
	{"Lip Gloss", "MIT", "github.com/charmbracelet/lipgloss"},
	{"Bubbles", "MIT", "github.com/charmbracelet/bubbles"},
	{"Harmonica", "MIT", "github.com/charmbracelet/harmonica"},
	{"Cobra", "Apache 2.0", "github.com/spf13/cobra"},
	{"BurntSushi/toml", "MIT", "github.com/BurntSushi/toml"},
}

func (p *settingsPage) drawAbout(b brush, size image.Point) widget.Block {
	text := p.text.Pages.About
	actions := b.row(size.X,
		button{id: codeButton, symbol: externalSymbol, label: text.Code},
		button{id: problemButton, symbol: "!", label: text.Problem},
		button{id: newsButton, symbol: secretSymbol, label: text.News},
		button{id: siteButton, symbol: openSymbol, label: text.Site},
	)
	height := size.Y - sizeOf(actions).Y
	if size.X < narrow {
		return widget.Stack(p.drawAboutAlone(b, image.Pt(size.X, height)), actions)
	}
	side := sideWidth(size.X)
	return widget.Stack(widget.Row(gutter,
		p.drawAboutElo(b, image.Pt(size.X-side-gutter, height)),
		p.drawAboutProject(b, image.Pt(side, height)),
	), actions)
}

// drawAboutElo has the sign in its landscape, above what everybody asks first.
func (p *settingsPage) drawAboutElo(b brush, size image.Point) widget.Block {
	space := inside(size)
	who, promises := p.identity(b, space.X), p.promises(b, space.X)
	for _, cards := range []widget.Block{widget.Stack(who, promises), who} {
		if view, isWhole := p.drawView(image.Pt(space.X, space.Y-sizeOf(cards).Y)); isWhole {
			return b.wellOf(widget.Stack(view, cards), size)
		}
	}
	return b.wellOf(largest(space.Y, func() widget.Block { return widget.Stack(who, promises) }, func() widget.Block { return who }), size)
}

func (p *settingsPage) drawAboutAlone(b brush, size image.Point) widget.Block {
	space := inside(size)
	who, notice := p.identity(b, space.X), p.notice(b, space)
	names := func() widget.Block { return widget.Stack(who, p.names(b, space.X)) }
	cards := largest(space.Y-sizeOf(notice).Y, func() widget.Block { return widget.Stack(names(), p.promises(b, space.X)) }, names,
		func() widget.Block { return who }, func() widget.Block { return widget.Text(p.versionLine(b)) })
	if view, isWhole := p.drawView(image.Pt(space.X, space.Y-sizeOf(cards).Y-sizeOf(notice).Y)); isWhole {
		cards = widget.Stack(view, cards)
	}
	return b.wellOf(apart(cards, notice, space.Y), size)
}

func (p *settingsPage) identity(b brush, width int) widget.Block {
	inner := width - 2*padding
	return b.cardOf(widget.Text(fit(p.versionLine(b), inner)+"\n"+b.quiet(wrap(p.text.Settings.AboutText, inner, 3))), width)
}

func (p *settingsPage) versionLine(b brush) string {
	return b.subject("Elo "+p.source.version) + b.quiet(" · ") + linked("GPL-3.0", repository+"/blob/main/LICENSE") + b.quiet(" · "+shortPath(string(p.run.core.Home)))
}

// promises are beside each other where they fit.
func (p *settingsPage) promises(b brush, width int) widget.Block {
	inner := width - 2*padding
	var lines []string
	for _, promise := range p.text.Pages.About.Promises {
		said := ink(b.Accent).Bold(true).Render("✓ ") + promise
		last := len(lines) - 1
		if last >= 0 && widget.WidthOf(lines[last]+said)+gutter <= inner {
			lines[last] += strings.Repeat(" ", gutter) + said
			continue
		}
		lines = append(lines, ansi.Truncate(said, inner, "…"))
	}
	return b.cardOf(widget.Text(strings.Join(lines, "\n")), width)
}

// drawView is a small landscape with the sign. It is only whole where a sign fits in it.
func (p *settingsPage) drawView(size image.Point) (view widget.Block, isWhole bool) {
	const enough, margins = 14, 2
	logo, isWhole := p.signFor(image.Pt(size.X-margins, min(size.Y-margins, max(enough, size.Y/2))))
	if !isWhole {
		return widget.Block{}, false
	}
	canvas := p.land(size)
	logo.stamp(canvas, size.Sub(logo.art.cells()).Div(2))
	return widget.Text(canvas.Render()), true
}

// drawAboutProject has who makes Elo, and what with.
func (p *settingsPage) drawAboutProject(b brush, size image.Point) widget.Block {
	space := inside(size)
	notice := p.notice(b, space)
	type part = func(brush, int) widget.Block
	with := func(parts ...part) func() widget.Block {
		return func() widget.Block {
			var cards []widget.Block
			for _, draw := range parts {
				cards = append(cards, draw(b, space.X))
			}
			return widget.Stack(cards...)
		}
	}
	return b.wellOf(apart(largest(space.Y-sizeOf(notice).Y,
		with(p.portraits, p.madeWith), with(p.portraits, p.madeWithInShort), with(p.smallPortraits, p.madeWithInShort), with(p.names, p.madeWith), with(p.names, p.madeWithInShort), with(p.names),
	), notice, space.Y), size)
}

func (p *settingsPage) notice(b brush, space image.Point) widget.Block {
	return widget.Text(b.quiet(wrap(p.text.Pages.About.Notice, space.X, space.Y/2)))
}

type person struct {
	name, role string
	// head is shown until the photo arrives, or without internet.
	head func() bitmap
}

func (p person) key() addon.Key { return addon.NewKey(github.AccountsName, p.name) }

// fetchPhotos asks for the ones that people show on their accounts.
func (p *settingsPage) fetchPhotos() tea.Cmd {
	var keys []addon.Key
	for _, one := range p.people() {
		keys = append(keys, one.key())
	}
	return p.icons.requestKeys(keys)
}

func (p *settingsPage) faceOf(b brush, one person, size image.Point) widget.Block {
	if photo := p.icons.pictures[one.key()]; photo != nil {
		return p.photo("photo of "+one.name, size, b.card, func() image.Image { return photo })
	}
	return p.photo("head of "+one.name, size, b.card, func() image.Image { return one.head().picture() })
}

func (p *settingsPage) people() []person {
	text := p.text.Pages.About
	return []person{{"3nderXP", text.Creator, wanderer}, {"DaviCostaL", text.Highlight, explorer}}
}

func (p *settingsPage) names(b brush, width int) widget.Block {
	var pairs [][2]string
	for _, one := range p.people() {
		pairs = append(pairs, [2]string{one.name, one.role})
	}
	return b.cardOf(widget.Stack(widget.Text(b.heading(p.text.Pages.About.People)), b.facts(width-2*padding, pairs...)), width)
}

func (p *settingsPage) portraits(b brush, width int) widget.Block {
	return p.faces(b, width, image.Pt(iconSide, iconSide/2))
}

func (p *settingsPage) smallPortraits(b brush, width int) widget.Block {
	return p.faces(b, width, rowIcon)
}

// faces are beside each other where the names fit.
func (p *settingsPage) faces(b brush, width int, size image.Point) widget.Block {
	const between = 2
	inner, among := width-2*padding, p.people()
	each, widest := (inner-between)/len(among), 0
	drawn := make([]widget.Block, len(among))
	for i, one := range among {
		words := widget.Text(b.title(linked(one.name, "github.com/"+one.name)) + "\n" + b.quiet(one.role))
		drawn[i] = widget.Row(gutter-1, p.faceOf(b, one, size), inTheMiddle(words, size.Y))
		widest = max(widest, sizeOf(drawn[i]).X)
	}
	title, blank := widget.Text(b.heading(p.text.Pages.About.People)), widget.Text("")
	if widest > each && size == rowIcon {
		return b.cardOf(widget.Stack(title, drawn[0], blank, drawn[1]), width)
	}
	if widest > each {
		return b.cardOf(widget.Stack(title, blank, drawn[0], blank, drawn[1]), width)
	}
	drawn[0].Text = widget.Paint(drawn[0].Text, image.Pt(each, sizeOf(drawn[0]).Y), b.Text, b.card)
	return b.cardOf(widget.Stack(title, blank, widget.Row(between, drawn...)), width)
}

func (p *settingsPage) madeWith(b brush, width int) widget.Block {
	pairs := make([][2]string, len(dependencies))
	for i, one := range dependencies {
		pairs[i] = [2]string{linked(one.name, one.address), one.license}
	}
	return b.cardOf(widget.Stack(widget.Text(b.heading(p.text.Pages.About.MadeWith)), b.facts(width-2*padding, pairs...)), width)
}

// madeWithInShort leaves out the licenses.
func (p *settingsPage) madeWithInShort(b brush, width int) widget.Block {
	names := make([]string, len(dependencies))
	for i, one := range dependencies {
		names[i] = one.name
	}
	words := wrap(strings.Join(names, ", ")+".", width-2*padding, len(names))
	return b.cardOf(widget.Text(b.heading(p.text.Pages.About.MadeWith)+"\n"+b.quiet(words)), width)
}

// linked can be opened by the terminal, which shows it as any other text where it cannot.
func linked(text, address string) string {
	return lipgloss.NewStyle().Hyperlink("https://" + address).Render(text)
}

// The heads are characters made for Elo. They only take the place of the photos.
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
