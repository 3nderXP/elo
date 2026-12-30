package tui

import (
	"image"
	"image/color"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/github"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// contributor is somebody who helped to make Elo, as GitHub tells.
type contributor struct {
	name string
	role role
}

type role int

const (
	helper role = iota
	creator
	first
	second
	third
)

type person struct {
	name, role string
	// head is shown until the photo arrives, or without internet.
	head func() bitmap
}

func (p person) key() addon.Key { return addon.NewKey(github.AccountsName, p.name) }

// crowd is who makes Elo: some with a face, and the others only with a name.
type crowd struct {
	faces []person
	names []string
}

func (p *settingsPage) personOf(one contributor) person {
	text := p.text.Pages.About
	switch one.role {
	case creator:
		return person{one.name, text.Creator, wanderer}
	case first, second, third:
		return person{one.name, text.Places[one.role-first], explorer}
	}
	return person{name: one.name, head: explorer}
}

// everyone has a face while they are few, because each one is a photo to download.
func (p *settingsPage) everyone() crowd {
	const mostFaces = 12
	if len(p.contributors) > mostFaces {
		return p.highlights()
	}
	var all crowd
	for _, one := range p.contributors {
		all.faces = append(all.faces, p.personOf(one))
	}
	return all
}

// highlights gives a face only to who has a role.
func (p *settingsPage) highlights() crowd {
	var some crowd
	for _, one := range p.contributors {
		if one.role == helper {
			some.names = append(some.names, one.name)
			continue
		}
		some.faces = append(some.faces, p.personOf(one))
	}
	return some
}

// fetchPhotos asks for the ones that people show on their accounts.
func (p *settingsPage) fetchPhotos() tea.Cmd {
	var keys []addon.Key
	for _, one := range p.everyone().faces {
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

func (p *settingsPage) portraits(b brush, width int) widget.Block {
	return p.gather(b, width, image.Pt(iconSide, iconSide/2), p.everyone())
}

func (p *settingsPage) smallPortraits(b brush, width int) widget.Block {
	return p.gather(b, width, rowIcon, p.everyone())
}

func (p *settingsPage) fewPortraits(b brush, width int) widget.Block {
	return p.gather(b, width, rowIcon, p.highlights())
}

// names has nobody's face.
func (p *settingsPage) names(b brush, width int) widget.Block {
	inner, some := width-2*padding, p.highlights()
	pairs := make([][2]string, len(some.faces))
	for i, one := range some.faces {
		pairs[i] = [2]string{one.name, one.role}
	}
	card := []widget.Block{widget.Text(b.heading(p.text.Pages.About.People)), b.facts(inner, pairs...)}
	return b.cardOf(widget.Stack(append(card, b.mention(some.names, inner)...)...), width)
}

// gather puts the faces beside each other where the names fit, and the other names below.
func (p *settingsPage) gather(b brush, width int, size image.Point, people crowd) widget.Block {
	inner := width - 2*padding
	rows, isWide := p.faces(b, inner, size, people.faces)
	rows = append(rows, b.mention(people.names, inner)...)
	card := []widget.Block{widget.Text(b.heading(p.text.Pages.About.People))}
	for i, row := range rows {
		if i > 0 || isWide || size != rowIcon {
			card = append(card, widget.Text(""))
		}
		card = append(card, row)
	}
	return b.cardOf(widget.Stack(card...), width)
}

func (p *settingsPage) faces(b brush, width int, size image.Point, people []person) (rows []widget.Block, isWide bool) {
	const between = 2
	drawn, widest := make([]widget.Block, len(people)), 0
	for i, one := range people {
		words := b.introduce(one, width-size.X-gutter+1)
		drawn[i] = widget.Row(gutter-1, p.faceOf(b, one, size), inTheMiddle(words, size.Y))
		widest = max(widest, sizeOf(drawn[i]).X)
	}
	half := (width - between) / 2
	if widest > half {
		return drawn, false
	}
	for pair := range slices.Chunk(drawn, 2) {
		pair[0].Text = widget.Paint(pair[0].Text, image.Pt(half, sizeOf(pair[0]).Y), b.Text, b.card)
		rows = append(rows, widget.Row(between, pair...))
	}
	return rows, true
}

func (b brush) introduce(one person, width int) widget.Block {
	name := b.title(linked(ansi.Truncate(one.name, width, "…"), "github.com/"+one.name))
	if one.role == "" {
		return widget.Text(name)
	}
	return widget.Text(name + "\n" + b.quiet(one.role))
}

// mention is for who has no face. The site has whoever does not fit.
func (b brush) mention(names []string, width int) []widget.Block {
	const most = 3
	lines := inLines(names, width)
	if len(lines) == 0 {
		return nil
	}
	if len(lines) > most {
		lines = lines[:most]
		lines[most-1] = strings.TrimSuffix(lines[most-1], ",") + "…"
	}
	return []widget.Block{widget.Text(b.quiet(strings.Join(lines, "\n")))}
}

// inLines never divides a name, as wrap does where it has a hyphen.
func inLines(names []string, width int) []string {
	var lines []string
	for i, name := range names {
		if i < len(names)-1 {
			name += ","
		}
		name = ansi.Truncate(name, width, "…")
		last := len(lines) - 1
		if last >= 0 && widget.WidthOf(lines[last]+" "+name) <= width {
			lines[last] += " " + name
			continue
		}
		lines = append(lines, name)
	}
	return lines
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
