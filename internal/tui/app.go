// Package tui is the interactive interface: windows over a landscape that call the
// same core as the command line.
package tui

import (
	"cmp"
	"context"
	"errors"
	"image"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/desktop"
	"github.com/3nderXP/elo/internal/tui/motion"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

type Options struct {
	Version  string
	Messages i18n.Messages
	Core     Core
	// SuggestedMinecraft fills the first setup, and the user may change it.
	SuggestedMinecraft string
	// Animated is false for people who prefer no motion, and in tests.
	Animated bool
	// Icons shows pictures of addons and instances where there are enough colors.
	Icons bool
}

type App struct {
	options Options
	run     operations
	look    look
	home    *home
	desktop *desktop.Desktop
	panels  map[string]panel
	browser *browserPanel
	opening *instancePanel
	data    loaded
	loads   int           // only the answer of the last one counts
	created instance.Name // selected when the next answer arrives
	opened  instance.Name // shown in the window of an instance

	overlay       overlay
	overlayMotion motion.Area
	toast         *widget.Toast
	toastMotion   motion.Area

	spinner   spinner.Model
	icons     *icons
	working   bool
	progress  *progressed // of the operation that is running, if it tells
	animating bool
	mouse     mouse
	// reactive has what the last frame drew that answers to the mouse.
	reactive []widget.Placed
	frame    string
	isStale  bool // the frame does not show the last change
}

func New(options Options) *App {
	run := operations{core: options.Core, text: options.Messages, work: newWork()}
	a := &App{options: options, run: run, look: newLook(), spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot))}
	a.icons = newIcons(run, options.Icons)
	a.home = a.newHome()
	a.browser = newBrowserPanel(options.Messages, run, a.icons)
	a.opening = newInstancePanel(options.Messages, run, a.icons)
	a.panels = map[string]panel{
		instancesWindow: newInstancesPanel(options.Messages, run, a.icons),
		instanceWindow:  a.opening,
		browserWindow:   a.browser,
		statusWindow:    newStatusPanel(options.Messages, run),
	}
	arranged := make([]*desktop.Window, len(windows))
	for i, window := range windows {
		arranged[i] = &desktop.Window{ID: window, Title: a.titleOf(window), HasTip: true, Content: a.panels[window].draw}
	}
	a.desktop = desktop.New(options.Animated, arranged...)
	return a
}

func (a *App) titleOf(window string) string {
	text := a.options.Messages.Interface
	return map[string]string{
		instancesWindow: text.Instances,
		instanceWindow:  string(a.opened),
		browserWindow:   text.Addons,
		statusWindow:    text.Status,
	}[window]
}

// Run shows the interface until the user leaves, or closes the terminal.
func (a *App) Run() error {
	program := tea.NewProgram(a)
	hungUp, stop := signal.NotifyContext(context.Background(), syscall.SIGHUP)
	defer stop()
	forget := context.AfterFunc(hungUp, program.Quit)
	defer forget()
	_, err := program.Run()
	a.run.work.end()
	return err
}

func (a *App) newHome() *home {
	const themeButton, helpButton, quitButton = "theme", "help", "quit"
	text, tips := a.options.Messages.Interface, a.options.Messages.Tips
	fixed := func(label string) func() string { return func() string { return label } }
	open := func(window string) func() response { return func() response { return a.openWindow(window) } }
	return &home{
		title:   "elo " + a.options.Version,
		tagline: a.options.Messages.Commands.Root.Summary,
		summary: a.summary,
		rows: [][]homeButton{
			{{id: instancesWindow, label: fixed(text.Instances), tip: tips.Instances, choose: open(instancesWindow)}},
			{{id: browserWindow, label: fixed(text.Addons), tip: tips.Addons, choose: func() response { return response{effect: browse(a.data.status.Active)} }}},
			{
				{id: statusWindow, label: fixed(text.Status), tip: tips.Status, choose: open(statusWindow)},
				{id: themeButton, label: func() string { return text.Theme + ": " + a.look.theme.Name }, tip: tips.Theme, choose: a.useNextTheme},
			},
			{{id: helpButton, label: fixed(text.Help), choose: a.openHelp}, {id: quitButton, label: fixed(text.Quit), choose: quit}},
		},
	}
}

// openWindow makes the window grow from the button that opens it.
func (a *App) openWindow(window string) response {
	block, area := a.drawHome()
	origin := area
	for _, target := range block.Targets {
		if target.ID == window {
			origin = target.Area.Add(area.Min)
		}
	}
	a.desktop.Open(window, origin)
	return response{effect: a.load()}
}

func (a *App) load() tea.Cmd {
	a.loads++
	return a.run.load(a.loads, a.opened, a.created)
}

func (a *App) openInstance(name instance.Name) tea.Cmd {
	if name != a.opened {
		a.opening.clear()
	}
	a.opened = name
	a.desktop.Rename(instanceWindow, string(name))
	return a.openWindow(instanceWindow).effect
}

func (a *App) openBrowser(target instance.Name) tea.Cmd {
	return tea.Batch(a.openWindow(browserWindow).effect, a.browser.open(target))
}

// summary tells what the game is using, so that it is known without opening a
// window.
func (a *App) summary(palette theme.Palette) string {
	text, active := a.options.Messages.Interface, string(a.data.status.Active)
	if a.data.statusProblem != nil || !a.data.status.IsConsistent() {
		return lipgloss.NewStyle().Foreground(palette.Alert).Render(text.Attention(cmp.Or(active, "elo")))
	}
	if active == "" {
		return lipgloss.NewStyle().Foreground(palette.Muted).Render(text.Idle)
	}
	return lipgloss.NewStyle().Foreground(palette.Accent).Render(text.Playing(active))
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

func (a *App) Init() tea.Cmd { return a.load() }

func (a *App) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if moved, isMotion := message.(tea.MouseMotionMsg); isMotion && a.ignores(image.Pt(moved.X, moved.Y)) {
		return a, nil
	}
	a.isStale = true
	next := a.handle(message)
	return a, tea.Batch(next, a.animate())
}

func (a *App) handle(message tea.Msg) tea.Cmd {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		a.resize(image.Pt(message.Width, message.Height))
	case tea.ColorProfileMsg:
		a.look.adaptTo(message.Profile)
		a.icons.adaptTo(message.Profile)
	case tea.FocusMsg:
		return a.reload()
	case tea.KeyPressMsg:
		return a.press(message)
	case tea.MouseClickMsg:
		if message.Button == tea.MouseLeft {
			return a.click(image.Pt(message.X, message.Y))
		}
	case tea.MouseMotionMsg:
		return a.moveMouse(image.Pt(message.X, message.Y))
	case tea.MouseReleaseMsg:
		a.releaseMouse()
	case tea.MouseWheelMsg:
		return a.turnWheel(message.Button, image.Pt(message.X, message.Y))
	case frame:
		a.step(message)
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
		if message.request == a.loads {
			a.show(message)
			return a.icons.requestInstalled(message)
		}
	case iconArrived:
		return a.icons.receive(message)
	case iconsSettled:
		a.icons.settle(message)
	case instanceChosen:
		return a.openInstance(message.name)
	case browseRequested:
		return a.openBrowser(message.target)
	case found:
		if problem := a.browser.receive(message); problem != "" {
			a.notify(&widget.Toast{Title: "elo", Heading: text.Problem, Message: problem})
		}
		return a.icons.requestResults(message.page.Results)
	case progressed:
		a.progress = &message
		return message.next
	case setupNeeded:
		a.open(newSetupForm(a.options.Messages, a.options.SuggestedMinecraft, a.run))
	case asked:
		a.stopWorking()
		a.open(newQuestion(message, text.Cancel))
		// What comes before a question may have changed something.
		return a.load()
	case finished:
		a.stopWorking()
		a.overlay = nil
		a.notify(&widget.Toast{Title: "elo", Heading: text.Done, Message: message.notice})
		a.created = message.created
		return tea.Batch(a.load(), a.icons.requestKeys(message.installed))
	case failed:
		a.stopWorking()
		a.showProblem(message)
		return a.reload()
	default:
		return a.passToOverlay(message)
	}
	return nil
}

func (a *App) show(data loaded) {
	a.data, a.created = data, ""
	for _, panel := range a.panels {
		panel.show(data)
	}
	if a.opened != "" && data.opened.Name == "" && data.libraryProblem == nil {
		a.opened = ""
		a.desktop.Dismiss(instanceWindow)
	}
}

func (a *App) stopWorking() { a.working, a.progress = false, nil }

func (a *App) showProblem(failure failed) {
	separated := explain.Separate(failure.problem)
	isMore := func(problem error) bool { return !errors.Is(problem, context.Canceled) }
	if !slices.ContainsFunc(separated, isMore) {
		text := a.options.Messages
		a.notify(&widget.Toast{Title: "elo", Heading: text.Interface.Cancelled, Message: text.Errors.Interrupted})
		return
	}
	var problems []string
	for _, problem := range separated {
		problems = append(problems, explain.Error(problem, a.options.Messages))
	}
	if failure.advice != "" {
		problems = append(problems, failure.advice)
	}
	explained := strings.Join(problems, "\n\n")
	if open, isForm := a.overlay.(*form); isForm {
		open.problem = explained
		return
	}
	text := a.options.Messages.Interface
	a.open(newNotice(text.Problem, explained, text.Accept))
}

// reload shows what changed outside of this window. A form is left alone, because
// a missing setup would open it again and lose what was typed.
func (a *App) reload() tea.Cmd {
	if _, isForm := a.overlay.(*form); isForm || a.working {
		return nil
	}
	return a.load()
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
	a.open(answer.overlay)
	if answer.operation == nil {
		return answer.effect
	}
	a.working = true
	return tea.Batch(a.run.work.begin(answer.operation), answer.effect, a.spinner.Tick)
}
