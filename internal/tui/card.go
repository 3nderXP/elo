package tui

import (
	"cmp"
	"fmt"
	"image"
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// What can be done with an instance from anywhere.
const (
	playButton     = "play"
	activateButton = "activate"
	openButton     = "open"
	moreButton     = "more"
	removeButton   = "remove"
	folderButton   = "folder"
)

const (
	narrow = 66  // below this there is only one column
	wide   = 108 // from this on there are three
)

// sideWidth is the column with the details of what is chosen.
func sideWidth(width int) int {
	const least, most, share = 34, 52, 36
	return max(least, min(width*share/100, most))
}

// library is what the pages with instances know: the instances, and what the game is using.
type library struct {
	*board
	run  operations
	data loaded
}

func targetOf(shown instance.Instance) string {
	return string(shown.MinecraftVersion) + " · " + string(cmp.Or(shown.Loader, instance.Vanilla))
}

// isWrong tells that the folders of the game are not what Elo left there.
func (l *library) isWrong() bool {
	return !l.data.waitsForMinecraft && (l.data.statusProblem != nil || !l.data.status.IsConsistent())
}

func (l *library) situation(b brush, shown listedInstance) string {
	text := l.text.Interface
	switch {
	case l.data.waitsForMinecraft:
		return b.quiet(deactivateSymbol + " " + l.text.Folders.Waiting)
	case shown.Active && l.isWrong():
		return ink(b.Alert).Bold(true).Render(warningSymbol + " " + text.Attention(string(shown.Name)))
	case shown.Active:
		return ink(b.Accent).Render(activateSymbol + " " + text.Active)
	}
	return b.quiet(deactivateSymbol + " " + text.Inactive)
}

func (l *library) describe(b brush, shown listedInstance) []string {
	return []string{b.subject(string(shown.Name)), b.quiet(targetOf(shown.Instance)), l.situation(b, shown), b.quiet(l.played(shown.UsedAt))}
}

// played counts nights, as people do, and not hours.
func (l *library) played(at time.Time) string {
	text := l.text.Pages
	if at.IsZero() {
		return text.NeverPlayed
	}
	day := func(moment time.Time) time.Time {
		year, month, day := moment.Local().Date()
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}
	days := int(day(time.Now()).Sub(day(at)) / (24 * time.Hour))
	if days < 1 {
		return text.PlayedToday
	}
	return text.Played(days)
}

func (l *library) contentsOf(shown listedInstance) string {
	has := shown.contents
	return fmt.Sprintf("%s · %d %s", l.text.Pages.Addons(has.Mods+has.ResourcePacks+has.Shaders), has.Worlds, strings.ToLower(l.text.Interface.WorldsLabel))
}

func (l *library) counts(b brush, shown listedInstance, width int) widget.Block {
	text, has := l.text.Interface, shown.contents
	return b.cardOf(b.facts(width-2*padding,
		[2]string{text.ModsLabel, fmt.Sprint(has.Mods)}, [2]string{text.ResourcePacksLabel, fmt.Sprint(has.ResourcePacks)},
		[2]string{text.ShadersLabel, fmt.Sprint(has.Shaders)}, [2]string{text.WorldsLabel, fmt.Sprint(has.Worlds)},
	), width)
}

// play is the main button. Who has no Minecraft yet chooses its folder there.
func (l *library) play() button {
	if l.data.waitsForMinecraft {
		return button{id: folderButton, symbol: folderSymbol, label: l.text.Folders.Choose, weight: primary}
	}
	return button{id: playButton, symbol: playSymbol, label: l.text.Interface.Play, weight: primary}
}

// activation is short, because it is beside others.
func (l *library) activation(shown listedInstance) button {
	if shown.Active {
		return button{id: activateButton, symbol: deactivateSymbol, label: l.text.Pages.Deactivate}
	}
	return button{id: activateButton, symbol: activateSymbol, label: l.text.Pages.Activate}
}

// useInstance does what a button says. The keys work without the buttons.
func (l *library) useInstance(shown listedInstance, id string) response {
	if l.data.waitsForMinecraft && (id == playButton || id == activateButton) {
		id = folderButton
	}
	if id == folderButton {
		return response{operation: l.run.changeFolder}
	}
	if shown.Name == "" {
		return response{}
	}
	switch id {
	case playButton:
		return response{operation: l.run.play(shown.Name)}
	case activateButton:
		if shown.Active {
			return response{operation: l.run.deactivate}
		}
		return response{operation: l.run.activate(shown.Name)}
	case openButton:
		return response{effect: openInstance(shown.Name)}
	case moreButton:
		return response{operation: l.run.offerMore(shown, l.data.waitsForMinecraft)}
	case removeButton:
		return response{operation: l.run.remove(shown.Name)}
	}
	return response{}
}

func (l *library) tipOfInstance(shown listedInstance, at spot) tip {
	tips := l.text.Tips
	change := map[bool]tip{
		true:  {l.text.Interface.Deactivate, tips.Deactivate},
		false: {l.text.Interface.Activate, tips.Activate},
	}[shown.Active]
	return map[string]tip{
		playButton: {l.text.Interface.Play, tips.Play}, activateButton: change, folderButton: {l.text.Folders.Choose, l.text.Folders.WaitingPurpose},
	}[at.id]
}

// drawInstance is the same in the list and in the page of the instance: who it is, what it has,
// and at the bottom what can be done, with Play first.
func (l *library) drawInstance(b brush, shown listedInstance, size image.Point, others ...button) widget.Block {
	space := inside(size)
	play := l.play()
	play.width = space.X
	actions := widget.Stack(b.button(play), b.row(space.X, others...))
	words, inner := l.describe(b, shown), space.X-2*padding

	above := func(scale int) func() widget.Block {
		return func() widget.Block {
			blocks := []widget.Block{widget.Centered(inner, l.large(portraitOf(shown.Instance), scale, b.card))}
			if scale > 1 {
				blocks = append(blocks, widget.Text(""))
			}
			for _, line := range words {
				blocks = append(blocks, widget.Text(centered(line, inner)))
			}
			return b.cardOf(widget.Stack(blocks...), space.X)
		}
	}
	beside := func() widget.Block {
		return b.cardOf(widget.Row(gutter, l.large(portraitOf(shown.Instance), 1, b.card), widget.Text(strings.Join(words, "\n"))), space.X)
	}
	only := func() widget.Block { return b.cardOf(widget.Text(strings.Join(words[:3], "\n")), space.X) }
	with := func(card func() widget.Block) func() widget.Block {
		return func() widget.Block { return widget.Stack(card(), l.counts(b, shown, space.X)) }
	}
	const enoughForBeside, enoughForLarge = 30, 32
	small := beside
	if space.X < enoughForBeside {
		small = above(1)
	}
	variants := []func() widget.Block{with(small), small, only}
	if space.X >= enoughForLarge && !l.isCompact() {
		variants = append([]func() widget.Block{with(above(2))}, variants...)
	}
	return b.wellOf(apart(largest(space.Y-sizeOf(actions).Y, variants...), actions, space.Y), size)
}

// drawBanner is the instance in one line, where there is no space for its column.
func (l *library) drawBanner(b brush, shown listedInstance, width int, others ...button) widget.Block {
	const height, leastWords = 3, 14
	space := width - 2*padding
	icon := l.small(portraitOf(shown.Instance), rowIcon, b.well)
	if width < narrow {
		icon = widget.Text("")
	}
	buttons := append([]button{l.play()}, others...)
	left := sizeOf(icon).X
	if left > 0 {
		left += gutter
	}
	actions := b.row(min(naturalWidth(buttons)+4, space-left-leastWords-gutter), buttons...)
	lines := slices.Clone(l.describe(b, shown)[:height])
	for i := range lines {
		lines[i] = fit(lines[i], space-left-sizeOf(actions).X-gutter)
	}
	content := widget.Row(gutter, widget.Text(strings.Join(lines, "\n")), actions)
	if left > 0 {
		content = widget.Row(gutter, icon, content)
	}
	return b.wellOf(content, image.Pt(width, height+edges))
}

func heightOf(block widget.Block) int {
	if block.Text == "" {
		return 0
	}
	return lipgloss.Height(block.Text)
}

func kindName(kind addon.Type, messages i18n.Messages) string {
	text := messages.Browser
	return map[addon.Type]string{addon.Mod: text.Mod, addon.ResourcePack: text.ResourcePack, addon.Shader: text.Shader, addon.Modpack: messages.Pages.ShortPack}[kind]
}
