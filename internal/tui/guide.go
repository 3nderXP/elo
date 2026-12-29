package tui

import (
	"fmt"
	"image"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	guideRow   = "guide-row"
	guideField = "guide-field"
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
	options []option
	chosen  int
	choose  func(position int) tea.Cmd
	field   *textField
	// search is nil for what is not in the disk, and where the system has no file window.
	search *fileSearch
	// check returns what is wrong with the answer.
	check func() (problem string)
	// showsLand is for the themes, which are also in the landscape.
	showsLand bool
}

// guide asks for everything that Elo needs to know, one thing at a time.
type guide struct {
	*board
	run     operations
	themes  theme.Catalog
	before  settings.Preferences
	choices *guideChoices
	// exit is for who gives up on the questions.
	exit     tea.Cmd
	steps    []*guideStep
	position int
	// They live longer than the steps, because their answers may take long.
	programSearch, folderSearch *fileSearch
	problem                     string
}

func newGuide(s *board, run operations, choices *guideChoices, leave tea.Cmd) *guide {
	created := &guide{board: s, run: run, themes: run.themes(), before: choices.preferences, choices: choices, exit: leave}
	created.translate(run)
	created.list(guideRow).choose(created.step().chosen)
	return created
}

// translate asks the same question in another language.
func (g *guide) translate(run operations) {
	g.run = run
	if !g.choices.onlyPreferences {
		g.programSearch = run.searchFile(g.choices.launcher.other, run.text.Launchers.Field)
		g.folderSearch = run.searchFolder(g.choices.folder.other, run.text.Guide.Minecraft)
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
	if g.choices.asksTerminal && g.run.canHideTitleBar(g.choices.terminal) {
		g.steps = append(g.steps, g.askPreference(titleBarPreference(g.text.Settings)))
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
	step := &guideStep{heading: asked.label, purpose: asked.purpose, options: optionsOf(asked.options), showsLand: asked.hasThemes, choose: func(position int) tea.Cmd {
		asked.apply(&g.choices.preferences, position)
		return preview(g.choices.preferences)
	}}
	step.chosen = max(0, asked.chosen(g.choices.preferences))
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
		step.options = append(step.options, option{title: terminal.Name()})
	}
	step.options = append(step.options, optionsOf([]string{g.text.Program.OtherTerminal, g.text.Program.WithoutShortcut})...)
	step.chosen = g.choices.terminal.chosen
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
	step.options = append(g.run.launcherOptions(g.choices.launcher.found), option{title: g.text.Launchers.Another})
	if g.choices.savedLauncher == "" {
		step.options = append(step.options, option{title: g.text.Launchers.Later})
	}
	step.chosen = g.choices.launcher.chosen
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
	step.options = append(folderOptions(g.choices.folder.found, text), option{title: text.Another})
	if g.choices.minecraft == "" {
		step.options = append(step.options, option{title: text.None})
	}
	step.chosen = g.choices.folder.chosen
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
func (g *guide) isScenic() bool   { return g.step().showsLand }

func (g *guide) title() string {
	return fmt.Sprintf("%s · %d/%d", g.text.Guide.Title, g.position+1, len(g.steps))
}

func (g *guide) first() spot {
	if g.step().field != nil {
		return spot{id: guideField}
	}
	return spot{guideRow, g.step().chosen}
}

// leave goes back one question. The button of the window leaves all of them.
func (g *guide) leave() response { return g.goBack() }

func (g *guide) fieldAt(at spot) *textField {
	if at.id != guideField {
		return nil
	}
	return g.step().field
}

// focused shows what an option changes as soon as it has the cursor.
func (g *guide) focused(at spot) tea.Cmd {
	step := g.step()
	if at.id != guideRow || at.index == step.chosen || at.index >= len(step.options) {
		return nil
	}
	step.chosen = at.index
	return step.choose(at.index)
}

func (g *guide) use(at spot) response {
	switch at.id {
	case guideRow, guideField, acceptButton:
		return g.goOn()
	case backButton:
		return g.goBack()
	case browseButton:
		return response{overlay: g, effect: g.step().search.start()}
	case skipButton:
		return g.finish()
	}
	return response{overlay: g}
}

func (g *guide) receive(message tea.Msg) response {
	answer, isChosen := message.(fileChosen)
	if !isChosen {
		return response{overlay: g}
	}
	filled := answer.search.receive(answer)
	if answer.search != g.step().search {
		return response{overlay: g}
	}
	g.problem = answer.problem
	if filled {
		return response{overlay: g, focus: spot{id: acceptButton}}
	}
	return response{overlay: g}
}

// draw asks above, and has the answers and then the buttons below.
func (g *guide) draw(b brush, size image.Point) widget.Block {
	const widest, purposeLines = 60, 4
	step, width := g.step(), min(widest, size.X)
	inner := width - 2*padding
	question := b.boxOf(widget.Text(b.subject(fit(step.heading, inner))+"\n"+b.quiet(wrap(step.purpose, inner, purposeLines))), width)
	answers := b.answers(width, g.buttons())
	if g.problem != "" {
		answers = widget.Stack(b.wellOf(widget.Text(ink(b.Alert).Render(wrap(g.problem, inner, purposeLines))), image.Pt(width, heightOf(widget.Text(wrap(g.problem, inner, purposeLines)))+edges)), answers)
	}
	return widget.Stack(question, g.drawAnswer(b, width, size.Y-sizeOf(question).Y-sizeOf(answers).Y), answers)
}

func (g *guide) drawAnswer(b brush, width, height int) widget.Block {
	const around = 6
	step := g.step()
	if step.field == nil {
		return b.options(guideRow, step.options, width, height)
	}
	at := spot{id: guideField}
	return b.field(at, step.field.shown(b, width-around, b.focus == at), "", width)
}

func (g *guide) buttons() []button {
	next := button{id: acceptButton, symbol: openSymbol, label: g.text.Guide.Next, weight: primary}
	if g.isLast() {
		next.symbol, next.label = acceptSymbol, g.text.Guide.Finish
	}
	buttons := []button{next}
	if search := g.step().search; search != nil {
		buttons = append(buttons, search.button)
	}
	if g.position > 0 {
		buttons = append(buttons, button{id: backButton, label: g.text.Guide.Back})
	}
	if !g.isLast() && g.step().field == nil {
		buttons = append(buttons, button{id: skipButton, label: g.text.Guide.Skip})
	}
	return buttons
}

func (g *guide) goOn() response {
	if isWrong := g.returnTo(g.position); isWrong {
		return response{overlay: g, focus: g.first()}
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
	g.position, g.problem = position, ""
	g.list(guideRow).choose(g.step().chosen)
	return response{overlay: g, focus: g.first()}
}

// finish goes to the last step, where a problem can be corrected.
func (g *guide) finish() response {
	for position := range g.steps {
		if isWrong := g.returnTo(position); isWrong {
			return response{overlay: g, focus: g.first()}
		}
	}
	last := g.open(len(g.steps) - 1)
	last.operation = g.run.finishGuide(*g.choices)
	return last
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
	return response{effect: tea.Batch(preview(g.before), g.exit)}
}

func (g *guide) hold(problem string) { g.problem = problem }
