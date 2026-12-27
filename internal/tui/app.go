// Package tui is the interactive interface: windows over a landscape that call the
// same core as the command line.
package tui

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"image"
	"os"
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
	MessagesIn  func(language string) i18n.Messages
	Core        Core
	Preferences settings.Preferences
	// WithoutMotion and WithoutIcons win over the preferences, and are not saved.
	WithoutMotion bool
	WithoutIcons  bool
	// AsksPreferences opens the guide for who never chose them.
	AsksPreferences bool
	// OpenKeyboard returns the terminal where the user types.
	OpenKeyboard func() (*os.File, error)
}

type App struct {
	options     Options
	preferences settings.Preferences
	themes      theme.Catalog
	run         operations
	look        look
	home        *home
	desktop     *desktop.Desktop
	panels      map[string]panel // by page
	trail       trail
	sidebar     sidebar
	browser     *browserPanel
	opening     *instancePanel
	settings    *settingsPanel
	data        loaded
	loads       int            // only the answer of the last one counts
	created     instance.Name  // selected when the next answer arrives
	opened      instance.Name  // shown in the page of an instance
	newer       update.Version // waits to be installed
	// toldInterrupted avoids asking again about the same change.
	toldInterrupted bool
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
	isWindy   bool // the next breeze is on its way
	isAway    bool // the terminal does not have the focus
	mouse     mouse
	// reactive has what the last frame drew that answers to the mouse.
	reactive []widget.Placed
	frame    string
	isStale  bool // the frame does not show the last change
}

func New(options Options) *App {
	run := operations{core: options.Core, text: options.Messages, work: newWork(), saves: &saves{}}
	themes := run.themes()
	a := &App{
		options: options, preferences: options.Preferences, themes: themes, run: run,
		look: newLook(themes.Named(options.Preferences.Theme)), spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot)),
	}
	a.icons = newIcons(run, a.showsIcons())
	a.desktop = desktop.New(a.isAnimated(), &desktop.Window{
		ID: programWindow, Content: a.drawWindow, HasTip: func() bool { return a.focusedTip().exists() },
	})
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
	choices := a.run.suggest(a.preferences, a.data.status.Minecraft)
	choices.onlyPreferences = a.guide == preferencesGuide && leave == nil
	a.guide = noGuide
	a.open(newGuide(a.options.Messages, a.run, choices, leave))
}

func (a *App) isAnimated() bool { return a.preferences.Animated && !a.options.WithoutMotion }
func (a *App) showsIcons() bool { return a.preferences.Icons && !a.options.WithoutIcons }

// furnish makes the menu and the pages in the current language.
func (a *App) furnish() {
	text := a.options.Messages
	preferences := func() settings.Preferences { return a.preferences }
	a.home = a.newHome()
	a.browser = newBrowserPanel(text, a.run, a.icons, preferences)
	a.opening = newInstancePanel(text, a.run, a.icons, preferences)
	a.settings = newSettingsPanel(text, a.run, a.themes, a.options.Version, func() update.Version { return a.newer }, preferences)
	a.panels = map[string]panel{
		instancesPage: newInstancesPanel(text, a.run, a.icons, preferences),
		instancePage:  a.opening,
		browserPage:   a.browser,
		settingsPage:  a.settings,
	}
	a.nameWindow()
}

// prefer applies choices at once and then saves them.
func (a *App) prefer(chosen settings.Preferences) tea.Cmd {
	save := a.run.savePreferences(chosen)
	// The options have what this window opened with.
	if chosen.TitleBar != a.preferences.TitleBar && chosen.TitleBar != a.options.Preferences.TitleBar {
		save = a.run.offerToOpenAgain(save, chosen)
	}
	return tea.Batch(save, a.load(), a.preview(chosen))
}

func (a *App) preview(chosen settings.Preferences) tea.Cmd {
	isTranslated := chosen.Language != a.preferences.Language
	a.preferences = chosen
	a.look.use(a.themes.Named(chosen.Theme))
	a.icons.isOn = a.showsIcons()
	a.desktop.Animate(a.isAnimated())
	if !isTranslated {
		return nil
	}
	return a.translate(chosen.Language)
}

// wear uses a theme that was just unlocked.
func (a *App) wear(won theme.Theme) tea.Cmd {
	a.themes = a.themes.With(won)
	text := a.options.Messages.Gifts
	a.notify(&widget.Toast{Heading: text.Unlocked, Message: text.NewTheme(won.Name)})
	chosen := a.preferences
	chosen.Theme = strings.ToLower(won.Name)
	return tea.Batch(a.prefer(chosen), a.refurnish())
}

func (a *App) translate(language string) tea.Cmd {
	a.options.Messages = a.options.MessagesIn(language)
	a.run.text = a.options.Messages
	if open, isGuide := a.overlay.(*guide); isGuide {
		open.translate(a.options.Messages)
	}
	return a.refurnish()
}

// refurnish makes the panels again and keeps the open page. It searches again, because the
// results were in the panel that it replaces.
func (a *App) refurnish() tea.Cmd {
	target := a.browser.targetName()
	a.furnish()
	a.show(a.data)
	if !slices.Contains(a.trail, browserPage) {
		return nil
	}
	return a.browser.open(browseRequested{target: target})
}

// Run shows the interface until the user leaves, or closes the terminal.
func (a *App) Run() error {
	keyboard, err := a.options.OpenKeyboard()
	if err != nil {
		return err
	}
	program := tea.NewProgram(a, tea.WithInput(keyboard))
	hungUp, stop := signal.NotifyContext(context.Background(), syscall.SIGHUP)
	defer stop()
	forget := context.AfterFunc(hungUp, program.Quit)
	defer forget()
	_, err = program.Run()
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
	const helpButton, quitButton, secretButton = "help", "quit", "secret"
	text, gifts := a.options.Messages.Interface, a.options.Messages.Gifts
	open := func(page string) func() response { return func() response { return a.openSection(page) } }
	menu := &home{
		title:   a.homeTitle(),
		tagline: a.options.Messages.Commands.Root.Summary,
		summary: a.summary,
		card:    a.drawActive,
		hasActive: func() bool {
			_, found := a.activeInstance()
			return found
		},
		openActive: func() response {
			a.trail = nil
			return response{effect: a.openInstance(a.data.status.Active)}
		},
		activePurpose: text.ActivePurpose,
		twinkles:      a.look.twinkles,
		rows: [][]homeButton{
			{{id: instancesPage, symbol: instancesSymbol, label: text.Instances, purpose: text.InstancesPurpose, choose: open(instancesPage)}},
			{{id: browserPage, symbol: addonsSymbol, label: text.Addons, purpose: text.AddonsPurpose, choose: open(browserPage)}},
			{{id: settingsPage, symbol: settingsSymbol, label: text.Settings, purpose: text.SettingsPurpose, choose: open(settingsPage)}},
			{
				{id: helpButton, symbol: helpSymbol, label: text.Help, purpose: text.HelpPurpose, choose: a.openHelp},
				{id: quitButton, symbol: closeSymbol, label: text.Quit, purpose: text.QuitPurpose, choose: quit},
				{id: secretButton, symbol: secretSymbol, purpose: gifts.Purpose, choose: func() response {
					return response{overlay: newUnlockForm(a.options.Messages, a.run)}
				}},
			},
		},
	}
	if a.newer != "" {
		menu.announce(a.homeTitle(), a.news(), a.updateButton())
	}
	return menu
}

func (a *App) news() string { return a.options.Messages.Program.Available(string(a.newer)) }

func (a *App) updateButton() homeButton {
	return homeButton{
		id:      updateButton,
		symbol:  repeatSymbol,
		label:   a.options.Messages.Program.UpdateTo(string(a.newer)),
		purpose: a.options.Messages.Interface.UpdatePurpose,
		choose:  func() response { return response{operation: a.run.updateProgram(a.options.Version)} },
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

func (a *App) load() tea.Cmd {
	a.loads++
	return a.run.load(a.loads, a.opened, a.created)
}

func (a *App) openInstance(name instance.Name) tea.Cmd {
	if name != a.opened {
		a.opening.clear()
	}
	a.opened = name
	if name == a.data.status.Active {
		return a.openFrom(activeCard, instancePage).effect
	}
	return a.openPage(instancePage).effect
}

func (a *App) openBrowser(wanted browseRequested) tea.Cmd {
	return tea.Batch(a.openPage(browserPage).effect, a.browser.open(wanted))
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
	if a.data.waitsForMinecraft {
		return lipgloss.NewStyle().Foreground(palette.Muted).Render(a.options.Messages.Folders.Waiting)
	}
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
	chosen.Theme = strings.ToLower(a.themes.After(chosen.Theme).Name)
	return prefer(chosen)
}

func (a *App) openHelp() response {
	text := a.options.Messages.Interface
	return response{overlay: newNotice(text.Help, text.HelpText, text.Accept)}
}

func (a *App) Init() tea.Cmd {
	return tea.Batch(a.load(), a.run.recallNewer, a.run.lookForNewer, a.run.lookForTerminal)
}

func (a *App) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if moved, isMotion := message.(tea.MouseMotionMsg); isMotion && a.ignores(image.Pt(moved.X, moved.Y)) {
		return a, nil
	}
	if a.isTooSmall() && isInput(message) {
		return a, nil
	}
	if _, isBreeze := message.(breeze); isBreeze {
		a.blow()
		return a, a.waitForBreeze()
	}
	a.isStale = true
	next := a.handle(message)
	return a, tea.Batch(next, a.animate(), a.waitForBreeze())
}

func (a *App) handle(message tea.Msg) tea.Cmd {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		a.resize(image.Pt(message.Width, message.Height))
	case tea.ColorProfileMsg:
		a.look.adaptTo(message.Profile)
		a.icons.adaptTo(message.Profile)
	case tea.BlurMsg:
		a.isAway = true
	case tea.FocusMsg:
		a.isAway = false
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
			return tea.Batch(a.icons.requestInstalled(message), a.relate(), a.offerToFinish(message.interrupted))
		}
	case related:
		a.opening.receive(message)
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
			a.notify(&widget.Toast{Heading: text.Problem, Message: problem})
		}
		return a.icons.requestResults(message.page.Results)
	case progressed:
		a.progress = &message
		return message.next
	case offered:
		a.stopWorking()
		a.open(message.window)
	case told:
		a.stopWorking()
		a.open(newNotice(message.heading, message.advice, text.Accept))
		return a.load()
	case handedOver:
		a.stopWorking()
		a.overlay = nil
		if a.preferences.ClosesAfterPlay {
			return tea.Quit
		}
		return a.load()
	case minecraftFound:
		a.stopWorking()
		a.open(newCaptureForm(a.options.Messages, a.run, message.found))
	case ownershipChosen:
		return a.load()
	case setupNeeded:
		a.openGuide(tea.Quit)
	case guideRequested:
		a.openGuide(nil)
	case previewed:
		return a.preview(message.chosen)
	case asked:
		a.stopWorking()
		a.open(newQuestion(message, cmp.Or(message.decline, text.Cancel)))
		// What comes before a question may have changed something.
		return a.load()
	case newerFound:
		// What was recalled may arrive after the answer.
		if !message.version.IsNewerThan(string(a.newer)) {
			return nil
		}
		a.newer = message.version
		a.home.announce(a.homeTitle(), a.news(), a.updateButton())
		if a.desktop.Focused() != "" {
			a.notify(&widget.Toast{Heading: a.news(), Message: a.options.Messages.Program.WhereToUpdate})
		}
	case terminalLost:
		words := a.options.Messages.Shortcut
		a.notify(&widget.Toast{Heading: words.Title, Message: words.Lost(message.terminal.Name()) + " " + words.WhereToChoose})
	case updated:
		a.leave = a.options.Core.Program.Restart
		return tea.Quit
	case openedAgain:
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
		a.notify(&widget.Toast{Heading: cmp.Or(message.heading, text.Done), Message: message.notice})
		a.created = message.created
		return tea.Batch(a.load(), a.icons.requestKeys(message.installed))
	case unlocked:
		a.stopWorking()
		a.overlay = nil
		return a.wear(message.theme)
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
		a.forget(instancePage)
	}
}

// relate finds what the addons of the open instance need, when something changed.
func (a *App) relate() tea.Cmd {
	opened := a.data.opened
	if opened.Name == "" || a.opening.related.isAbout(opened) {
		return nil
	}
	a.opening.related = related{instance: opened.Name, addons: opened.addons, needs: a.opening.related.needs}
	return a.run.relate(opened)
}

// offerToFinish asks once about a change that stopped in the middle. The action of the
// instance is there for later.
func (a *App) offerToFinish(interrupted instance.Name) tea.Cmd {
	if interrupted == "" || a.toldInterrupted || a.overlay != nil || a.working {
		return nil
	}
	a.toldInterrupted = true
	return a.follow(response{operation: a.run.undo(interrupted)})
}

func (a *App) stopWorking() { a.working, a.progress = false, nil }

func (a *App) showProblem(failure failed) {
	separated := explain.Separate(failure.problem)
	isMore := func(problem error) bool { return !errors.Is(problem, context.Canceled) }
	if !slices.ContainsFunc(separated, isMore) {
		text := a.options.Messages
		a.notify(&widget.Toast{Heading: text.Interface.Cancelled, Message: text.Errors.Interrupted})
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
