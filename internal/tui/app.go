// Package tui is the interactive interface: windows over a landscape that call the
// same core as the command line.
package tui

import (
	"cmp"
	"context"
	"errors"
	"fmt"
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
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/desktop"
	"github.com/3nderXP/elo/internal/tui/motion"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
	"github.com/3nderXP/elo/internal/update"
)

type Options struct {
	Version  string
	Messages i18n.Messages
	// MessagesIn returns the texts of a language that the user chose, or of the system
	// when it is empty.
	MessagesIn func(language string) i18n.Messages
	Core       Core
	// SuggestedMinecraft fills the first setup, and the user may change it.
	SuggestedMinecraft string
	Preferences        settings.Preferences
	// WithoutMotion and WithoutIcons win over the preferences, and are not saved.
	WithoutMotion bool
	WithoutIcons  bool
	// AsksPreferences opens the guide for who never chose them.
	AsksPreferences bool
}

type App struct {
	options     Options
	preferences settings.Preferences
	run         operations
	look        look
	home        *home
	desktop     *desktop.Desktop
	panels      map[string]panel
	browser     *browserPanel
	opening     *instancePanel
	settings    *settingsPanel
	data        loaded
	loads       int            // only the answer of the last one counts
	created     instance.Name  // selected when the next answer arrives
	opened      instance.Name  // shown in the window of an instance
	newer       update.Version // waits to be installed
	// guide opens after the first answer.
	guide pendingGuide
	// leave runs after the interface closes, to start again or to say goodbye.
	leave func() error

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
	run := operations{core: options.Core, text: options.Messages, work: newWork(), saves: &saves{}}
	a := &App{
		options: options, preferences: options.Preferences, run: run,
		look: newLook(theme.Named(options.Preferences.Theme)), spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot)),
	}
	a.icons = newIcons(run, a.showsIcons())
	arranged := make([]*desktop.Window, len(windows))
	for i, window := range windows {
		arranged[i] = &desktop.Window{ID: window, HasTip: func() bool { return a.panels[window].tip().exists() }, Content: func(palette theme.Palette, size image.Point, focused bool) widget.Block {
			return drawWithMargin(a.panels[window], palette, size, focused)
		}}
	}
	a.desktop = desktop.New(a.isAnimated(), arranged...)
	if options.AsksPreferences {
		a.guide = preferencesGuide
	}
	a.furnish()
	return a
}

// pendingGuide tells which questions wait for the interface to open.
type pendingGuide int

const (
	noGuide pendingGuide = iota
	preferencesGuide
	completeGuide
)

// RunGuide starts with every question of the guide.
func (a *App) RunGuide() error {
	a.guide = completeGuide
	return a.Run()
}

func (a *App) openGuide(leave tea.Cmd) {
	choices := a.run.suggest(a.preferences, a.data.status.Minecraft, a.options.SuggestedMinecraft)
	choices.onlyPreferences = a.guide == preferencesGuide && leave == nil
	a.guide = noGuide
	a.open(newGuide(a.options.Messages, a.run, choices, leave))
}

// drawWithMargin separates the content from the title bar where there is space for it.
func drawWithMargin(content panel, palette theme.Palette, size image.Point, focused bool) widget.Block {
	const enough, margin = 20, 1
	if size.Y < enough {
		return content.draw(palette, size, focused)
	}
	return widget.Stack(widget.Text(""), content.draw(palette, size.Sub(image.Pt(0, margin)), focused))
}

func (a *App) isAnimated() bool { return a.preferences.Animated && !a.options.WithoutMotion }
func (a *App) showsIcons() bool { return a.preferences.Icons && !a.options.WithoutIcons }

// furnish makes the menu and the content of the windows in the current language.
func (a *App) furnish() {
	text := a.options.Messages
	a.home = a.newHome()
	a.browser = newBrowserPanel(text, a.run, a.icons)
	a.opening = newInstancePanel(text, a.run, a.icons)
	a.settings = newSettingsPanel(text, a.run, a.options.Version, func() update.Version { return a.newer }, func() settings.Preferences { return a.preferences })
	a.panels = map[string]panel{
		instancesWindow: newInstancesPanel(text, a.run, a.icons),
		instanceWindow:  a.opening,
		browserWindow:   a.browser,
		settingsWindow:  a.settings,
	}
	for _, window := range windows {
		a.desktop.Rename(window, a.titleOf(window))
	}
}

// prefer applies choices at once and then saves them.
func (a *App) prefer(chosen settings.Preferences) tea.Cmd {
	return tea.Batch(a.run.savePreferences(chosen), a.load(), a.preview(chosen))
}

func (a *App) preview(chosen settings.Preferences) tea.Cmd {
	isTranslated := chosen.Language != a.preferences.Language
	a.preferences = chosen
	a.look.use(theme.Named(chosen.Theme))
	a.icons.isOn = a.showsIcons()
	a.desktop.Animate(a.isAnimated())
	if !isTranslated {
		return nil
	}
	return a.translate(chosen.Language)
}

// translate keeps the open windows, and searches again because the results were in the
// panel that it replaces.
func (a *App) translate(language string) tea.Cmd {
	a.options.Messages = a.options.MessagesIn(language)
	a.run.text = a.options.Messages
	target := a.browser.targetName()
	a.furnish()
	a.show(a.data)
	if open, isGuide := a.overlay.(*guide); isGuide {
		open.translate(a.options.Messages)
	}
	if !a.desktop.IsRunning(browserWindow) {
		return nil
	}
	return a.browser.open(browseRequested{target: target})
}

func (a *App) titleOf(window string) string {
	text := a.options.Messages.Interface
	return map[string]string{
		instancesWindow: text.Instances,
		instanceWindow:  string(a.opened),
		browserWindow:   text.Addons,
		settingsWindow:  text.Settings,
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
	if errors.Is(err, tea.ErrProgramPanic) {
		return errors.New(a.options.Messages.Errors.Crashed)
	}
	if errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	if err != nil || a.leave == nil {
		return err
	}
	return a.leave()
}

func (a *App) homeTitle() string {
	title := "elo " + a.options.Version
	if a.newer == "" {
		return title
	}
	return title + " " + openSymbol + " " + string(a.newer)
}

func (a *App) newHome() *home {
	const helpButton, quitButton = "help", "quit"
	text := a.options.Messages.Interface
	open := func(window string) func() response { return func() response { return a.openWindow(window) } }
	search := func() response { return response{effect: browse(browseRequested{target: a.data.status.Active})} }
	return &home{
		title:   a.homeTitle(),
		tagline: a.options.Messages.Commands.Root.Summary,
		summary: a.summary,
		card:    a.drawActive,
		hasActive: func() bool {
			_, found := a.activeInstance()
			return found
		},
		openActive: func() response { return response{effect: a.openInstance(a.data.status.Active)} },
		rows: [][]homeButton{
			{{id: instancesWindow, symbol: instancesSymbol, label: text.Instances, choose: open(instancesWindow)}},
			{{id: browserWindow, symbol: addonsSymbol, label: text.Addons, choose: search}},
			{{id: settingsWindow, symbol: settingsSymbol, label: text.Settings, choose: open(settingsWindow)}},
			{
				{id: helpButton, symbol: helpSymbol, label: text.Help, choose: a.openHelp},
				{id: quitButton, symbol: closeSymbol, label: text.Quit, choose: quit},
			},
		},
	}
}

func (a *App) activeInstance() (listedInstance, bool) {
	at := slices.IndexFunc(a.data.instances, func(listed listedInstance) bool { return listed.Active })
	if at < 0 {
		return listedInstance{}, false
	}
	return a.data.instances[at], true
}

// drawActive shows which instance the game uses, with its icon.
func (a *App) drawActive(palette theme.Palette, width int, focused bool) (widget.Block, bool) {
	active, found := a.activeInstance()
	icon, fits := a.icons.largest(image.Pt(width/3, width/3))
	if !found || !fits {
		return widget.Block{}, false
	}
	muted := lipgloss.NewStyle().Foreground(palette.Muted)
	const gap = 2
	words := lipgloss.NewStyle().Width(width - icon.X - gap)
	name := words.Bold(true).Render(string(active.Name))
	if focused {
		name = words.Bold(true).Foreground(palette.Selection).Render(focusMark + string(active.Name))
	}
	text := a.options.Messages.Interface
	card := widget.Row(gap, a.icons.draw(palette, portraitOf(active.Instance), icon), widget.Text(strings.Join([]string{
		"",
		name,
		muted.Render(targetOf(active.Instance)),
		muted.Render(fmt.Sprintf("%s: %d", text.ModsLabel, active.contents.Mods)),
		words.Render(a.summaryOf(palette, activateSymbol+" "+text.Active)),
	}, "\n")))
	card.Targets = []widget.Target{{ID: activeCard, Area: image.Rect(0, 0, width, icon.Y)}}
	return card, true
}

// openWindow makes the window grow from the button that opens it.
func (a *App) openWindow(window string) response { return a.openFrom(window, window) }

// openFrom makes the window grow from a target of the menu. Another source is a small
// area, never the whole menu, or the menu would seem to become the window.
func (a *App) openFrom(source, window string) response {
	origin := centered(a.desktopSize(), image.Pt(homeWidth, widget.Tall.Height()))
	block, area := a.drawHome()
	for _, target := range block.Targets {
		if target.ID == source {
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
	if name == a.data.status.Active {
		return a.openFrom(activeCard, instanceWindow).effect
	}
	return a.openWindow(instanceWindow).effect
}

func (a *App) openBrowser(wanted browseRequested) tea.Cmd {
	return tea.Batch(a.openWindow(browserWindow).effect, a.browser.open(wanted))
}

// summary tells what the game is using, so that it is known without opening a
// window.
func (a *App) summary(palette theme.Palette, focused bool) string {
	if !focused {
		return a.describeActive(palette)
	}
	return lipgloss.NewStyle().Foreground(palette.Selection).Render(focusMark) + a.describeActive(palette)
}

func (a *App) describeActive(palette theme.Palette) string {
	return a.summaryOf(palette, a.options.Messages.Interface.Playing(string(a.data.status.Active)))
}

// summaryOf uses the words for an active instance only when everything is right.
func (a *App) summaryOf(palette theme.Palette, playing string) string {
	text, active := a.options.Messages.Interface, string(a.data.status.Active)
	if a.data.statusProblem != nil || !a.data.status.IsConsistent() {
		return lipgloss.NewStyle().Foreground(palette.Alert).Render(text.Attention(cmp.Or(active, "elo")))
	}
	if active == "" {
		return lipgloss.NewStyle().Foreground(palette.Muted).Render(text.Idle)
	}
	return lipgloss.NewStyle().Foreground(palette.Accent).Render(playing)
}

func quit() response { return response{effect: tea.Quit} }

func (a *App) useNextTheme() response {
	chosen := a.preferences
	chosen.Theme = strings.ToLower(theme.After(chosen.Theme).Name)
	return prefer(chosen)
}

func (a *App) openHelp() response {
	text := a.options.Messages.Interface
	return response{overlay: newNotice(text.Help, text.HelpText, text.Accept)}
}

func (a *App) Init() tea.Cmd { return tea.Batch(a.load(), a.run.lookForNewer) }

func (a *App) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if moved, isMotion := message.(tea.MouseMotionMsg); isMotion && a.ignores(image.Pt(moved.X, moved.Y)) {
		return a, nil
	}
	if a.isTooSmall() && isInput(message) {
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
			if a.guide != noGuide && a.overlay == nil {
				a.openGuide(nil)
			}
			return a.icons.requestInstalled(message)
		}
	case iconArrived:
		return a.icons.receive(message)
	case portraitRead:
		a.icons.receiveChosen(message)
	case iconsSettled:
		a.icons.settle(message)
	case instanceChosen:
		return a.openInstance(message.name)
	case browseRequested:
		return a.openBrowser(message)
	case preferred:
		return a.prefer(message.chosen)
	case found:
		if problem := a.browser.receive(message); problem != "" {
			a.notify(&widget.Toast{Title: "elo", Heading: text.Problem, Message: problem})
		}
		return a.icons.requestResults(message.page.Results)
	case progressed:
		a.progress = &message
		return message.next
	case setupNeeded:
		a.openGuide(tea.Quit)
	case guideRequested:
		a.openGuide(nil)
	case previewed:
		return a.preview(message.chosen)
	case asked:
		a.stopWorking()
		a.open(newQuestion(message, text.Cancel))
		// What comes before a question may have changed something.
		return a.load()
	case newerFound:
		a.newer = message.version
		a.home.title = a.homeTitle()
		a.notify(&widget.Toast{Title: "elo", Heading: a.options.Messages.Program.Available(string(message.version)), Message: a.options.Messages.Program.WhereToUpdate})
	case updated:
		a.leave = a.options.Core.Program.Restart
		return tea.Quit
	case removed:
		a.leave = func() error {
			_, err := fmt.Println(message.farewell)
			return err
		}
		return tea.Quit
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
	// The active instance may be gone, with the focus on it.
	a.home.focus(a.home.row, a.home.column)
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
	if open, isAsking := a.overlay.(asking); isAsking {
		open.hold(explained)
		return
	}
	text := a.options.Messages.Interface
	a.open(newNotice(text.Problem, explained, text.Accept))
}

// reload shows what changed outside of this window. A form is left alone, because
// a missing setup would open it again and lose what was typed.
func (a *App) reload() tea.Cmd {
	if _, isAsking := a.overlay.(asking); isAsking || a.working {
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
