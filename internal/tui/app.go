// Package tui is the interactive interface: windows over a landscape that call the
// same core as the command line.
package tui

import (
	"image"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/desktop"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	hintsHeight  = 1
	overlayWidth = 58
	toastWidth   = 44
)

type Options struct {
	Version  string
	Messages i18n.Messages
	Core     Core
	// SuggestedMinecraft fills the first setup, and the user may change it.
	SuggestedMinecraft string
}

type App struct {
	options Options
	run     operations
	look    look
	desktop *desktop.Desktop
	panels  map[string]panel
	count   int

	overlay overlay
	toast   *widget.Toast
	spinner spinner.Model
	working bool
}

func New(options Options) *App {
	run := operations{core: options.Core, text: options.Messages}
	a := &App{options: options, run: run, look: newLook(), spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot))}
	a.panels = map[string]panel{
		menuWindow:      a.newMenu(),
		instancesWindow: newInstancesPanel(options.Messages, run),
		statusWindow:    newStatusPanel(options.Messages),
	}
	text := options.Messages.Interface
	a.desktop = desktop.New(
		&desktop.Window{ID: statusWindow, Title: text.Status, Content: a.panels[statusWindow].draw},
		&desktop.Window{ID: instancesWindow, Title: text.Instances, Content: a.panels[instancesWindow].draw},
		&desktop.Window{ID: menuWindow, Title: "elo " + options.Version, Content: a.panels[menuWindow].draw},
	)
	return a
}

// Run shows the interface until the user leaves.
func (a *App) Run() error {
	_, err := tea.NewProgram(a).Run()
	return err
}

func (a *App) newMenu() *menuPanel {
	text := a.options.Messages.Interface
	open := func(window string) func() response {
		return func() response {
			a.desktop.Open(window)
			return response{effect: a.run.load}
		}
	}
	none := func() string { return "" }
	return &menuPanel{
		tagline: a.options.Messages.Commands.Root.Summary,
		items: []menuItem{
			{title: text.Instances, detail: func() string { return strconv.Itoa(a.count) }, choose: open(instancesWindow)},
			{title: text.Status, detail: none, choose: open(statusWindow)},
			{title: text.Theme, detail: func() string { return a.look.theme.Name }, choose: a.useNextTheme},
			{title: text.Help, detail: none, choose: a.openHelp},
			{title: text.Quit, detail: none, choose: quit},
		},
	}
}

func quit() response { return response{effect: tea.Quit} }

func (a *App) useNextTheme() response {
	a.look.useNextTheme()
	return response{}
}

func (a *App) openHelp() response {
	text := a.options.Messages.Interface
	return response{overlay: newNotice(text.Help, text.HelpText, text.Accept)}
}

func (a *App) Init() tea.Cmd { return a.run.load }

func (a *App) Update(message tea.Msg) (tea.Model, tea.Cmd) { return a, a.handle(message) }

func (a *App) handle(message tea.Msg) tea.Cmd {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		a.resize(image.Pt(message.Width, message.Height))
	case tea.ColorProfileMsg:
		a.look.adaptTo(message.Profile)
	case tea.FocusMsg:
		return a.reload()
	case tea.KeyPressMsg:
		return a.press(message)
	case tea.PasteMsg:
		return a.paste(message)
	case tea.MouseClickMsg:
		return a.click(image.Pt(message.X, message.Y))
	case tea.MouseWheelMsg:
		return a.scroll(message.Button)
	case spinner.TickMsg:
		return a.spin(message)
	default:
		return a.receive(message)
	}
	return nil
}

// receive handles the answers of the operations.
func (a *App) receive(message tea.Msg) tea.Cmd {
	text := a.options.Messages.Interface
	switch message := message.(type) {
	case loaded:
		a.count = len(message.instances)
		for _, panel := range a.panels {
			panel.show(message)
		}
	case setupNeeded:
		a.overlay = newSetupForm(text, a.options.SuggestedMinecraft, a.run)
	case asked:
		a.working = false
		a.overlay = newQuestion(message, text.Cancel)
	case finished:
		a.working = false
		a.overlay = nil
		a.toast = &widget.Toast{Title: "elo", Heading: text.Done, Message: message.notice}
		return a.run.load
	case failed:
		a.working = false
		a.showProblem(message.problem)
		return a.reload()
	}
	return nil
}

func (a *App) showProblem(err error) {
	var problems []string
	for _, problem := range explain.Separate(err) {
		problems = append(problems, explain.Error(problem, a.options.Messages))
	}
	explained := strings.Join(problems, "\n\n")
	if open, isForm := a.overlay.(*form); isForm {
		open.problem = explained
		return
	}
	text := a.options.Messages.Interface
	a.overlay = newNotice(text.Problem, explained, text.Accept)
}

// reload shows what changed outside of this window. A form is left alone, because
// a missing setup would open it again and lose what was typed.
func (a *App) reload() tea.Cmd {
	if _, isForm := a.overlay.(*form); isForm || a.working {
		return nil
	}
	return a.run.load
}

func (a *App) spin(tick spinner.TickMsg) tea.Cmd {
	if !a.working {
		return nil
	}
	var next tea.Cmd
	a.spinner, next = a.spinner.Update(tick)
	return next
}

func (a *App) follow(answer response) tea.Cmd {
	a.overlay = answer.overlay
	if answer.operation == nil {
		return answer.effect
	}
	a.working = true
	return tea.Batch(answer.operation, answer.effect, a.spinner.Tick)
}
