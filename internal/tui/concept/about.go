package concept

import (
	"image"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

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

// madeWith has the libraries that Elo asks for, with their licenses.
const madeWith = "Bubble Tea, Lip Gloss, Bubbles, Harmonica, BurntSushi/toml (MIT), Cobra (Apache 2.0), Go (BSD)"

// topic is a card about Elo. Where not all of them fit, the ones with the lowest rank stay.
type topic struct {
	rank  int
	drawn widget.Block
}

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
		return widget.Stack(c.drawAboutElo(b, image.Pt(size.X, height), true), actions)
	}
	side := sideWidth(size.X)
	return widget.Stack(widget.Row(gutter,
		c.drawAboutElo(b, image.Pt(size.X-side-gutter, height), false),
		c.drawAboutProject(b, image.Pt(side, height)),
	), actions)
}

func (c *Concept) people(b brush, width int) widget.Block {
	about := c.text.Concept.About
	names := b.facts(width-2*padding, [2]string{"3nderXP", about.Creator}, [2]string{"DaviCostaL", about.Highlight})
	return b.cardOf(widget.Stack(widget.Text(b.heading(about.People)), names), width)
}

// roomyAbout is the height from which the people are beside, or else they are with the facts.
const roomyAbout = 14

// drawAboutElo has the sign above what everybody asks first.
func (c *Concept) drawAboutElo(b brush, size image.Point, isAlone bool) widget.Block {
	space, text, about := inside(size), c.text.Settings, c.text.Concept.About
	inner := space.X - 2*padding
	pairs := [][2]string{
		{text.VersionLabel, b.title("v0.13.0")},
		{about.License, linked("GPL-3.0", repository+"/blob/main/LICENSE")},
		{about.Code, linked(repository, repository)},
		{about.Site, linked(links[siteButton], links[siteButton])},
		{text.DataLabel, "~/.elo"},
	}
	facts := b.cardOf(b.facts(inner, pairs...), space.X)
	if sizeOf(facts).Y > space.Y {
		facts = b.facts(space.X, pairs...)
	}
	topics := []topic{{2, b.cardOf(widget.Text(wrap(text.AboutText, inner, 4)), space.X)}, {0, facts}}
	switch {
	case isAlone:
		topics = append(topics, topic{1, b.paragraph(about.Notice, about.NoticeText, space.X)})
	case space.Y < roomyAbout:
		topics = append(topics, topic{1, c.people(b, space.X)})
	}
	cards := fittingTopics(topics, space.Y)
	const margin = 1
	sign := c.sign(b, image.Pt(space.X, space.Y-heightOf(cards)-margin))
	if sign.Text == "" {
		return b.wellOf(cards, size)
	}
	return b.wellOf(widget.Stack(widget.Centered(space.X, sign), widget.Text(""), cards), size)
}

func (c *Concept) drawAboutProject(b brush, size image.Point) widget.Block {
	space, about := inside(size), c.text.Concept.About
	topics := []topic{
		{2, b.paragraph(about.License, about.LicenseText, space.X)}, {3, b.paragraph(about.Privacy, about.PrivacyText, space.X)},
	}
	if space.Y >= roomyAbout {
		terms := about.LicenseText + " " + about.PrivacyText
		topics = []topic{{1, c.people(b, space.X)}, {2, b.paragraph(about.License+" · "+about.Privacy, terms, space.X)}}
	}
	return b.wellOf(fittingTopics(append(topics, []topic{
		{4, b.paragraph(about.MadeWith, madeWith, space.X)},
		{0, b.paragraph(about.Notice, about.NoticeText, space.X)},
	}...), space.Y), size)
}

func (b brush) paragraph(title, text string, width int) widget.Block {
	const most = 8
	return b.cardOf(widget.Text(b.heading(title)+"\n"+wrap(text, width-2*padding, most)), width)
}

// fittingTopics chooses by rank, and keeps the order.
func fittingTopics(topics []topic, height int) widget.Block {
	ranked := slices.Clone(topics)
	slices.SortFunc(ranked, func(one, other topic) int { return one.rank - other.rank })
	fitting := map[int]bool{}
	for _, one := range ranked {
		if needed := sizeOf(one.drawn).Y; needed <= height {
			fitting[one.rank] = true
			height -= needed
		}
	}
	var cards []widget.Block
	for _, one := range topics {
		if fitting[one.rank] {
			cards = append(cards, one.drawn)
		}
	}
	return widget.Stack(cards...)
}

// linked can be opened by the terminal, which shows it as any other text where it cannot.
func linked(text, address string) string {
	return lipgloss.NewStyle().Hyperlink("https://" + address).Render(text)
}

// sign is the logo on a surface, or empty where it does not fit.
func (c *Concept) sign(b brush, space image.Point) widget.Block {
	shown := c.logoFor(space)
	switch {
	case shown.cells == image.Point{} || !c.hasIcons():
		return widget.Text("")
	case c.gallery.isOpen():
		return widget.Text(c.gallery.hang(shown.name, shown.cells, smooth(shown.art)))
	}
	return widget.Text(c.icons.mosaicOver(shown, b.well))
}

// openLink only tells what the program would do.
func (c *Concept) openLink(id string) {
	c.toast = c.text.Concept.About.Opens(strings.TrimSuffix(links[id], "/new/choose"))
}
