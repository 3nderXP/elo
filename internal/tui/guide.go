package tui

import (
	"cmp"
	"fmt"
	"image"
	"runtime"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
	"github.com/3nderXP/elo/internal/update"
)

const (
	guideList  = "guide"
	backButton = "back"
	skipButton = "skip"
)

// previewed shows preferences that are not saved yet.
type previewed struct{ chosen settings.Preferences }

type guideRequested struct{}

// guideStep is a question with either options or a text to type.
type guideStep struct {
	heading string
	purpose string
	options []widget.Item
	cursor  widget.Cursor
	choose  func(position int) tea.Cmd
	field   *textField
	// search is nil for what is not in the disk, and where the system has no file window.
	search *fileSearch
	// check returns what is wrong with the answer.
	check func() (problem string)
}

// guide asks for everything that Elo needs to know, one thing at a time.
type guide struct {
	text     i18n.Messages
	run      operations
	themes   theme.Catalog
	before   settings.Preferences
	choices  *guideChoices
	leave    tea.Cmd
	steps    []*guideStep
	position int
	// They live longer than the steps, because their answers may take long.
	programSearch, folderSearch *fileSearch
	// focused is 0 for the question, and then one for each button.
	focused int
	problem string
}

func newGuide(text i18n.Messages, run operations, choices *guideChoices, leave tea.Cmd) *guide {
	created := &guide{run: run, themes: run.themes(), before: choices.preferences, choices: choices, leave: leave}
	created.translate(text)
	return created
}

// translate asks the same question in another language.
func (g *guide) translate(text i18n.Messages) {
	g.text, g.run.text = text, text
	if !g.choices.onlyPreferences {
		for _, field := range []*textField{g.choices.terminal.other, g.choices.launcher.other, g.choices.folder.other} {
			field.setFocus(true)
		}
		g.programSearch = g.run.searchFile(g.choices.launcher.other, text.Launchers.Field)
		g.folderSearch = g.run.searchFolder(g.choices.folder.other, text.Guide.Minecraft)
	}
	g.arrange()
}

// arrange keeps the position, because only the steps after the current one change.
func (g *guide) arrange() {
	g.steps = []*guideStep{g.askPreference(languagePreference(g.text.Settings)), g.askPreference(themePreference(g.text.Settings, g.themes))}
	if g.choices.onlyPreferences {
		return
	}
	if g.choices.asksTerminal {
		g.steps = append(g.steps, g.askTerminal())
	}
	if g.choices.asksTerminal && g.choices.terminal.isOther() {
		g.steps = append(g.steps, g.askOtherTerminal())
	}
	g.steps = append(g.steps, g.askLauncher())
	if g.choices.launcher.isOther() {
		g.steps = append(g.steps, g.askOtherLauncher())
	}
	g.steps = append(g.steps, g.askFolder())
	if g.choices.folder.isOther() {
		g.steps = append(g.steps, g.askOtherFolder())
	}
}

func (g *guide) askPreference(asked preference) *guideStep {
	step := &guideStep{heading: asked.label, purpose: asked.purpose, options: itemsOf(asked.options), choose: func(position int) tea.Cmd {
		asked.apply(&g.choices.preferences, position)
		return preview(g.choices.preferences)
	}}
	step.cursor.MoveTo(max(0, asked.chosen(g.choices.preferences)), len(step.options))
	return step
}

func preview(chosen settings.Preferences) tea.Cmd {
	return func() tea.Msg { return previewed{chosen: chosen} }
}

func (g *guide) askTerminal() *guideStep {
	step := &guideStep{heading: g.text.Guide.Terminal, purpose: g.text.Guide.TerminalPurpose, choose: func(position int) tea.Cmd {
		g.choices.terminal.chosen = position
		g.arrange()
		return nil
	}}
	for _, terminal := range g.choices.terminal.found {
		step.options = append(step.options, widget.Item{Title: cmp.Or(terminal.Label, terminal.Command)})
	}
	step.options = append(step.options, itemsOf([]string{g.text.Program.OtherTerminal, g.text.Program.WithoutShortcut})...)
	step.cursor.MoveTo(g.choices.terminal.chosen, len(step.options))
	return step
}

func (g *guide) askOtherTerminal() *guideStep {
	field := g.choices.terminal.other
	return &guideStep{heading: g.text.Guide.OtherTerminal, purpose: g.text.Guide.OtherTerminalPurpose, field: field, check: func() string {
		if _, exists := g.run.findTerminal(field.value()); exists {
			return ""
		}
		return g.text.Guide.TerminalMissing(strings.TrimSpace(field.value()))
	}}
}

func (g *guide) askLauncher() *guideStep {
	step := &guideStep{heading: g.text.Guide.Launcher, purpose: g.text.Guide.LauncherPurpose, choose: func(position int) tea.Cmd {
		g.choices.launcher.chosen = position
		g.choices.follow(g.run.launcherOf(g.choices))
		g.arrange()
		return nil
	}}
	if len(g.choices.launcher.found) == 0 {
		step.purpose = g.text.Launchers.NoneFound
	}
	step.options = append(g.run.launcherItems(g.choices.launcher.found), widget.Item{Title: g.text.Launchers.Another})
	if g.choices.savedLauncher == "" {
		step.options = append(step.options, widget.Item{Title: g.text.Launchers.Later})
	}
	step.cursor.MoveTo(g.choices.launcher.chosen, len(step.options))
	return step
}

func (g *guide) askOtherLauncher() *guideStep {
	field := g.choices.launcher.other
	purpose := g.text.Launchers.WhatToLookFor.In(runtime.GOOS)
	return &guideStep{heading: g.text.Guide.Program, purpose: purpose, field: field, search: g.programSearch, check: func() string {
		if strings.TrimSpace(field.value()) == "" {
			return g.text.Guide.NothingTyped
		}
		found, err := g.run.findLauncher(field.value())
		if err != nil {
			return explain.Error(err, g.text)
		}
		g.choices.follow(found)
		return ""
	}}
}

func (g *guide) askFolder() *guideStep {
	text := g.text.Folders
	step := &guideStep{heading: g.text.Guide.Minecraft, purpose: g.text.Guide.MinecraftPurpose, choose: func(position int) tea.Cmd {
		g.choices.folder.chosen = position
		g.arrange()
		return nil
	}}
	if len(g.choices.folder.found) == 0 {
		step.purpose = text.NoneFound
	}
	step.options = append(folderItems(g.choices.folder.found, text), widget.Item{Title: text.Another})
	if g.choices.minecraft == "" {
		step.options = append(step.options, widget.Item{Title: text.None})
	}
	step.cursor.MoveTo(g.choices.folder.chosen, len(step.options))
	return step
}

func (g *guide) askOtherFolder() *guideStep {
	field := g.choices.folder.other
	purpose := g.text.Folders.WhatToLookFor.In(runtime.GOOS)
	return &guideStep{heading: g.text.Guide.Folder, purpose: purpose, field: field, search: g.folderSearch, check: func() string {
		if strings.TrimSpace(field.value()) == "" {
			return g.text.Guide.NothingTyped
		}
		return ""
	}}
}

func (g *guide) step() *guideStep { return g.steps[g.position] }
func (g *guide) isLast() bool     { return g.position == len(g.steps)-1 }

func (g *guide) buttons() []widget.Button {
	next := widget.Button{ID: acceptButton, Symbol: openSymbol, Label: g.text.Guide.Next}
	if g.isLast() {
		next.Symbol, next.Label = acceptSymbol, g.text.Guide.Finish
	}
	buttons := []widget.Button{next}
	if search := g.step().search; search != nil {
		buttons = append(buttons, search.button)
	}
	if g.position > 0 {
		buttons = append(buttons, widget.Button{ID: backButton, Label: g.text.Guide.Back})
	}
	if !g.isLast() && g.step().field == nil {
		buttons = append(buttons, widget.Button{ID: skipButton, Label: g.text.Guide.Skip})
	}
	return buttons
}

func (g *guide) draw(palette theme.Palette, size image.Point) widget.Block {
	width := widget.Window{Size: image.Pt(size.X, 0)}.ContentSize().X
	step, wrapped := g.step(), lipgloss.NewStyle().Width(width)
	words := wrapped.Foreground(palette.Selection).Bold(true).Render(step.heading) + "\n" +
		wrapped.Foreground(palette.Muted).Render(step.purpose)
	above := widget.Stack(widget.Text(""), widget.Text(words), widget.Text(""))
	below := []widget.Block{widget.Text("")}
	if g.problem != "" {
		below = append(below, widget.Text(wrapped.Foreground(palette.Alert).Render(g.problem)), widget.Text(""))
	}
	below = append(below, actionButtons(palette, widget.ShapeFor(size.Y), width, g.focused-1, g.buttons()...))
	rest := widget.Stack(below...)
	used := lipgloss.Height(above.Text) + lipgloss.Height(rest.Text) + widget.WindowSize(image.Point{}).Y
	content := widget.Stack(above, step.draw(palette, image.Pt(width, max(1, size.Y-used)), g.focused == 0), rest)
	window := widget.Window{
		Title:   fmt.Sprintf("%s · %d/%d", g.text.Guide.Title, g.position+1, len(g.steps)),
		Focused: true, Controls: widget.OnlyClose, Material: widget.Wood,
		Size: widget.WindowSize(image.Pt(width, lipgloss.Height(content.Text))),
	}
	return window.Draw(palette, content)
}

func (s *guideStep) draw(palette theme.Palette, space image.Point, focused bool) widget.Block {
	if s.field != nil {
		const mark = "▸ "
		return widget.Text(lipgloss.NewStyle().Foreground(palette.Selection).Render(mark) + s.field.draw(palette, space.X-lipgloss.Width(mark)))
	}
	list := widget.List{ID: guideList, Items: s.options, Cursor: &s.cursor}
	return list.Draw(palette, image.Pt(space.X, min(space.Y, len(s.options))), focused)
}

func (g *guide) update(message tea.Msg) response {
	if answer, chosen := message.(fileChosen); chosen {
		g.receive(answer)
		return response{overlay: g}
	}
	key, pressed := message.(tea.KeyPressMsg)
	if pressed {
		if handled, answer := g.press(key.String()); handled {
			return answer
		}
	}
	if field := g.step().field; field != nil && g.focused == 0 {
		return response{overlay: g, effect: field.update(message)}
	}
	return response{overlay: g}
}

func (g *guide) receive(answer fileChosen) {
	filled := answer.search.receive(answer)
	if answer.search != g.step().search {
		return
	}
	g.problem = answer.problem
	if filled {
		g.focused = 0
	}
}

func (g *guide) press(key string) (handled bool, answer response) {
	buttons, onButtons := g.buttons(), g.focused > 0
	switch {
	case key == "esc":
		return true, g.goBack()
	case key == "enter" && onButtons:
		return true, g.pick(buttons[g.focused-1].ID)
	case key == "enter":
		return true, g.goOn()
	case key == "tab", key == "right" && onButtons:
		g.focused = (g.focused + 1) % (len(buttons) + 1)
		return true, response{overlay: g}
	case key == "shift+tab", key == "left" && onButtons:
		g.focused = (g.focused + len(buttons)) % (len(buttons) + 1)
		return true, response{overlay: g}
	}
	if rows, vertical := rowsOf(key); vertical && g.step().field == nil {
		step := g.step()
		g.focused = 0
		step.cursor.MoveBy(rows, len(step.options))
		return true, response{overlay: g, effect: step.choose(step.cursor.Position())}
	}
	return false, response{}
}

func (g *guide) click(target widget.Target) response {
	if target.ID != guideList {
		return g.pick(target.ID)
	}
	step := g.step()
	g.focused = 0
	step.cursor.MoveTo(target.Index, len(step.options))
	return response{overlay: g, effect: step.choose(target.Index)}
}

func (g *guide) pick(button string) response {
	switch button {
	case acceptButton:
		return g.goOn()
	case backButton:
		return g.goBack()
	case browseButton:
		return response{overlay: g, effect: g.step().search.start()}
	case skipButton:
		return g.finish()
	case widget.CloseButton:
		return g.abandon()
	}
	return response{overlay: g}
}

func (g *guide) goOn() response {
	if isWrong := g.returnTo(g.position); isWrong {
		return response{overlay: g}
	}
	if g.isLast() {
		return g.finish()
	}
	return g.open(g.position + 1)
}

func (g *guide) goBack() response {
	if g.position == 0 {
		return g.abandon()
	}
	return g.open(g.position - 1)
}

func (g *guide) open(position int) response {
	g.arrange()
	g.position, g.focused, g.problem = position, 0, ""
	return response{overlay: g}
}

// finish goes to the last step, where a problem can be corrected.
func (g *guide) finish() response {
	for position := range g.steps {
		if isWrong := g.returnTo(position); isWrong {
			return response{overlay: g}
		}
	}
	g.open(len(g.steps) - 1)
	return response{overlay: g, operation: g.run.finishGuide(*g.choices)}
}

// returnTo opens a step only when its answer is wrong.
func (g *guide) returnTo(position int) (isWrong bool) {
	check := g.steps[position].check
	if check == nil {
		return false
	}
	problem := check()
	if problem == "" {
		return false
	}
	g.open(position)
	g.problem = problem
	return true
}

func (g *guide) abandon() response {
	return response{effect: tea.Batch(preview(g.before), g.leave)}
}

func (g *guide) hold(problem string) { g.problem = problem }

// suggestedTerminal keeps the last choice, or takes the terminal in use.
func suggestedTerminal(terminals []update.Terminal, saved update.Shortcut) int {
	if !saved.IsEnabled {
		return len(terminals) + 1
	}
	return max(0, slices.IndexFunc(terminals, func(terminal update.Terminal) bool { return terminal.Command == saved.Terminal.Command }))
}
