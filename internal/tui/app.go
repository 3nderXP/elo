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
	"runtime/debug"
	"slices"
	"strings"
	"syscall"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/addon"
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
	// Themes takes the place of the ones of the program and of the user, to look at others.
	Themes theme.Catalog
}

type App struct {
	*board
	options     Options
	preferences settings.Preferences
	themes      theme.Catalog
	run         operations
	slots       []slot

	desktop *desktop.Desktop
	dock    dock
	at      place // what the window shows
	waiting place // what was minimized

	home      *titleScreen
	instances *instancesPage
	workshop  *workshopPage
	search    *searchPage
	settings  *settingsPage
	help      *helpPage

	data    loaded
	loads   int            // only the answer of the last one counts
	created instance.Name  // selected when the next answer arrives
	opened  instance.Name  // shown in the page of an instance
	newer   update.Version // waits to be installed
	// toldInterrupted avoids asking again about the same change.
	toldInterrupted bool
	// guide opens after the first answer.
	guide pendingGuide
	// leave runs after the interface closes, to start again or to say goodbye.
	leave func() error

	overlay overlay
	behind  spot // the focus from before the overlay
	reveal  motion.Area
	menu    *menu // the one that is open, over everything else
	unfold  motion.Area
	toast   *widget.Toast
	orbs    orbs

	spinner   spinner.Model
	isWorking bool
	progress  *progressed // of the operation that is running, if it tells
	isTicking bool
	isWindy   bool // the next breeze is on its way
	isAway    bool // the terminal does not have the focus
	mouse     mouse
	commands  []tea.Cmd // what the next answer to Bubble Tea has

	arrangement
	screen  widget.Screen
	bar     drawnBar
	pace    pace
	frame   tea.View
	isStale bool // the frame does not show the last change
}

// arrangement is where everything is. A key uses it to know what is on each side, and the next frame draws the
// same one, because making it takes most of the time of both.
type arrangement struct {
	layers []widget.Placed
	// belowMenu are the layers without the menu, where its field is.
	belowMenu []widget.Placed
	// dialogAtRest and menuAtRest are where their animations end.
	dialogAtRest, menuAtRest widget.Placed

	background *lipgloss.Canvas
	isArranged bool
	// drawn is the inside of the window, which stays the same while it only moves.
	drawn       widget.Block
	drawnFor    image.Point
	isPageDrawn bool
}

func New(options Options) *App {
	run := operations{core: options.Core, text: options.Messages, work: newWork(), saves: &saves{}}
	themes := options.Themes
	if themes == nil {
		themes = run.themes()
	}
	a := &App{
		options: options, preferences: options.Preferences, themes: themes, run: run,
		spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot)), isStale: true,
	}
	a.board = newBoard(options.Messages, newIcons(run, a.showsIcons()), newLook(themes.Named(options.Preferences.Theme)))
	a.albums = newAlbums(a.board, run, a.isAnimated)
	a.desktop = desktop.New(a.isAnimated(), &desktop.Window{
		ID: pageWindow, Content: a.drawPage, Header: a.drawTabs, Footer: a.drawFooter, IsTall: a.hasTallBars,
		HasTip: func() bool { return a.focusedTip().exists() },
	})
	a.desktop.Dock = func(string) image.Rectangle { return a.slotArea(a.waiting.section) }
	if options.AsksPreferences {
		a.guide = preferencesGuide
	}
	a.furnish()
	a.focus = a.home.first()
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
	a.open(newGuide(a.board, a.run, choices, leave))
}

func (a *App) isAnimated() bool { return a.preferences.Animated && !a.options.WithoutMotion }
func (a *App) showsIcons() bool { return a.preferences.Icons && !a.options.WithoutIcons }

// do keeps a command for the end of the message that is being handled.
func (a *App) do(command tea.Cmd) {
	if command != nil {
		a.commands = append(a.commands, command)
	}
}

func (a *App) takeCommands() []tea.Cmd {
	taken := a.commands
	a.commands = nil
	return taken
}

// furnish makes the hotbar and the pages in the current language.
func (a *App) furnish() {
	text := a.text
	a.slots = []slot{
		{"⌂", text.Pages.Home, house()},
		{"▦", text.Interface.Instances, iconOf(addon.Modpack)},
		{"◈", text.Interface.Addons, iconOf(addon.Mod)},
		{"⚙", text.Pages.Settings, gear()},
		{"?", text.Interface.Help, book()},
	}
	preferences := func() settings.Preferences { return a.preferences }
	a.home = newTitleScreen(a.board, a.run, a.options.Version)
	a.home.newer = a.newer
	a.instances = newInstancesPage(a.board, a.run, preferences)
	a.workshop = newWorkshopPage(a.board, a.run, preferences)
	a.search = newSearchPage(a.board, a.run, preferences)
	a.settings = newSettingsPage(a.board, a.run, a.themes, settingsSource{
		version: a.options.Version, preferences: preferences, previewed: a.previewed,
		newer: func() update.Version { return a.newer },
	})
	a.help = newHelpPage(a.board)
	a.rename()
}

func (a *App) pages() []page {
	return []page{a.home, a.instances, a.workshop, a.search, a.settings, a.help}
}

// prefer applies choices at once and then saves them.
func (a *App) prefer(chosen settings.Preferences) {
	save := a.run.savePreferences(chosen)
	// The options have what this window opened with.
	if chosen.TitleBar != a.preferences.TitleBar && chosen.TitleBar != a.options.Preferences.TitleBar {
		save = a.run.offerToOpenAgain(save, chosen)
	}
	if chosen.TestVersions != a.preferences.TestVersions {
		a.newer, a.home.newer = "", ""
		save = a.run.lookAgain(save)
	}
	a.do(save)
	a.load()
	a.preview(chosen)
}

func (a *App) preview(chosen settings.Preferences) {
	isTranslated := chosen.Language != a.preferences.Language
	a.preferences = chosen
	a.dress(a.themes.Named(chosen.Theme))
	a.icons.isOn = a.showsIcons()
	a.desktop.Animate(a.isAnimated())
	a.placeDock()
	if isTranslated {
		a.translate(chosen.Language)
	}
}

// wear uses a theme that was just unlocked.
func (a *App) wear(won theme.Theme) {
	a.themes = a.themes.With(won)
	a.notify(a.text.Gifts.Unlocked, a.text.Gifts.NewTheme(won.Name))
	chosen := a.preferences
	chosen.Theme = strings.ToLower(won.Name)
	a.prefer(chosen)
	a.refurnish()
}

func (a *App) translate(language string) {
	a.text = a.options.MessagesIn(language)
	a.run.text = a.text
	a.refurnish()
	if open, isGuide := a.overlay.(*guide); isGuide {
		open.translate(a.run)
	}
}

// refurnish makes the pages again. It searches again, because the results were in the page that it
// replaces.
func (a *App) refurnish() {
	target := a.search.targetName()
	a.furnish()
	a.show(a.data)
	if a.at.section == addonsSection {
		a.do(a.search.open(browseRequested{target: target}))
	}
}

// Run shows the interface until the user leaves, or closes the terminal.
func (a *App) Run() error {
	keyboard, err := a.options.OpenKeyboard()
	if err != nil {
		return err
	}
	// A frame is made of many small texts, and collecting them took a quarter of the processor.
	const garbage = 200
	defer debug.SetGCPercent(debug.SetGCPercent(garbage))
	a.pace.terminal = &terminal{File: os.Stdout}
	program := tea.NewProgram(a, tea.WithInput(keyboard), tea.WithOutput(a.pace.terminal))
	hungUp, stop := signal.NotifyContext(context.Background(), syscall.SIGHUP)
	defer stop()
	forget := context.AfterFunc(hungUp, program.Quit)
	defer forget()
	_, err = program.Run()
	a.run.work.end()
	if errors.Is(err, tea.ErrProgramPanic) {
		return errors.New(a.text.Errors.Crashed)
	}
	if errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	if err != nil || a.leave == nil {
		return err
	}
	return a.leave()
}

func (a *App) load() {
	a.loads++
	a.do(a.run.load(a.loads, a.opened, a.created))
}

func (a *App) useNextTheme() {
	chosen := a.preferences
	chosen.Theme = strings.ToLower(a.themes.After(chosen.Theme).Name)
	a.prefer(chosen)
}

func (a *App) Init() tea.Cmd {
	a.load()
	return tea.Batch(append(a.takeCommands(), tea.RequestImageSupport, a.run.recallNewer, a.run.lookForNewer, a.run.lookForTerminal)...)
}

func (a *App) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if moved, isMotion := message.(tea.MouseMotionMsg); isMotion && a.ignores(moved) {
		a.mouse.point = image.Pt(moved.X, moved.Y)
		return a, a.watchDock(a.mouse.point)
	}
	if a.isTooSmall() && isInput(message) {
		return a, nil
	}
	switch message := message.(type) {
	case frame:
		a.advance(message)
		return a, tea.Batch(a.animate(), a.drawLater())
	case drawNow:
		a.pace.isWaiting = false
		return a, a.drawLater()
	case breeze:
		a.feelBreeze()
		return a, tea.Batch(a.waitForBreeze(), a.drawLater())
	}
	if isInput(message) {
		a.keepArranged()
	}
	a.isStale = true
	mayLoseFocus := a.handle(message)
	a.isArranged = a.isArranged && a.keepsLayers(message)
	a.isPageDrawn = a.isPageDrawn && a.keepsPage(message)
	if mayLoseFocus {
		a.keepFocus()
	}
	a.moveDock()
	return a, tea.Batch(append(a.takeCommands(), a.animate(), a.waitForBreeze(), a.drawLater())...)
}

// drawLater is for when View is too early for another frame.
func (a *App) drawLater() tea.Cmd {
	if !a.isStale {
		return nil
	}
	return a.pace.next()
}

func (a *App) handle(message tea.Msg) (mayLoseFocus bool) {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		a.resize(image.Pt(message.Width, message.Height))
		a.arrange()
	case tea.ColorProfileMsg:
		a.adaptTo(message.Profile)
		a.icons.adaptTo(message.Profile)
		a.arrange()
	case tea.ImageSupportMsg:
		a.openGallery(message)
	case tea.BlurMsg:
		a.isAway = true
	case tea.FocusMsg:
		a.isAway = false
		a.reload()
	case tea.KeyPressMsg:
		return a.press(message)
	case tea.MouseClickMsg:
		return message.Button == tea.MouseLeft && a.click(image.Pt(message.X, message.Y))
	case tea.MouseMotionMsg:
		a.moveMouse(message)
	case tea.MouseReleaseMsg:
		a.releaseMouse()
	case tea.MouseWheelMsg:
		a.turnWheel(message)
	case dwell:
		a.endDwell(message)
	case spinner.TickMsg:
		a.spin(message)
	default:
		a.receive(message)
	}
	return false
}

// receive handles the answers of the operations.
func (a *App) receive(message tea.Msg) {
	switch message := message.(type) {
	case loaded:
		if message.request == a.loads {
			a.arrive(message)
		}
	case related:
		a.workshop.receive(message)
	case iconArrived:
		a.do(a.icons.receive(message))
	case portraitRead:
		a.icons.receiveChosen(message)
	case iconsSettled:
		a.icons.settle(message)
	case instanceChosen:
		a.openInstance(message.name, message.key)
	case browseRequested:
		a.openSection(addonsSection)
		a.do(a.search.open(message))
	case sectionChosen:
		a.openSection(message.section)
	case preferred:
		a.prefer(message.chosen)
	case found:
		if problem := a.search.receive(message); problem != "" {
			a.notify(a.text.Interface.Problem, problem)
		}
		a.do(a.icons.requestResults(message.page.Results))
		a.albums.receiveResults(message.page.Results)
		a.do(a.search.watch())
	case prospectWatched:
		a.do(a.search.foresee(message.prospect))
	case outlookArrived:
		a.do(a.icons.request(a.search.keep(message)...))
	case picturesFound:
		a.albums.receive(message)
		a.passOn(message)
	case pictureArrived:
		a.do(a.albums.keep(message))
	case progressed:
		a.progress = &message
		a.do(message.next)
	case offered:
		a.stopWorking()
		a.open(message.window)
	case told:
		a.stopWorking()
		a.open(newNotice(a.text, message.heading, message.advice))
		a.load()
	case handedOver:
		a.handOver()
	case minecraftFound:
		a.stopWorking()
		a.open(newCaptureForm(a.text, a.run, message.found))
	case ownershipChosen:
		a.load()
	case setupNeeded:
		a.openGuide(tea.Quit)
	case guideRequested:
		a.openGuide(nil)
	case previewed:
		a.preview(message.chosen)
	case asked:
		a.stopWorking()
		a.open(newQuestion(message, cmp.Or(message.decline, a.text.Interface.Cancel)))
		// What comes before a question may have changed something.
		a.load()
	case newerFound:
		a.announce(message.version)
	case terminalLost:
		words := a.text.Shortcut
		a.notify(words.Title, words.Lost(message.terminal.Name())+" "+words.WhereToChoose)
	case updated:
		a.leave = a.options.Core.Program.Restart
		a.do(tea.Quit)
	case openedAgain:
		a.do(tea.Quit)
	case removed:
		a.leave = func() error {
			_, err := fmt.Println(message.farewell)
			return err
		}
		a.do(tea.Quit)
	case finished:
		a.finish(message)
	case unlocked:
		a.stopWorking()
		a.open(nil)
		a.wear(message.theme)
	case failed:
		a.stopWorking()
		a.showProblem(message)
		a.reload()
	default:
		a.passOn(message)
	}
}

func (a *App) arrive(data loaded) {
	a.show(data)
	if a.guide != noGuide && a.overlay == nil {
		a.openGuide(nil)
	}
	a.do(a.icons.requestInstalled(data))
	a.do(a.albums.requestInstalled(data.opened.addons))
	a.do(a.workshop.relate())
	a.offerToFinish(data.interrupted)
}

func (a *App) handOver() {
	a.stopWorking()
	a.open(nil)
	if a.preferences.ClosesAfterPlay {
		a.do(tea.Quit)
		return
	}
	a.load()
}

// announce tells about a newer version. What was recalled may arrive after the answer.
func (a *App) announce(version update.Version) {
	if !version.IsNewerThan(string(a.newer)) {
		return
	}
	a.newer, a.home.newer = version, version
	if !a.isHome() {
		a.notify(a.text.Program.Available(string(version)), a.text.Program.WhereToUpdate)
	}
}

func (a *App) finish(message finished) {
	wasLong := a.progress != nil
	a.stopWorking()
	a.open(message.window)
	a.notify(cmp.Or(message.heading, a.text.Interface.Done), message.notice)
	if wasLong {
		a.celebrate()
		a.do(tea.SendNotification(tea.Notification{Title: "Elo", Body: message.notice, OnlyWhenUnfocused: true}))
	}
	a.created = message.created
	if message.created != "" && a.isHome() {
		a.openSection(instancesSection)
	}
	a.load()
	a.do(a.icons.requestKeys(message.installed))
}

func (a *App) show(data loaded) {
	a.data, a.created = data, ""
	for _, one := range a.pages() {
		one.show(data)
	}
	if a.opened != "" && data.opened.Name == "" && data.libraryProblem == nil {
		a.opened = ""
		a.forgetInstance()
	}
	a.keepFocus()
}

// offerToFinish asks once about a change that stopped in the middle. The action of the
// instance is there for later.
func (a *App) offerToFinish(interrupted instance.Name) {
	if interrupted == "" || a.toldInterrupted || a.overlay != nil || a.isWorking {
		return
	}
	a.toldInterrupted = true
	a.follow(response{operation: a.run.undo(interrupted)})
}

func (a *App) stopWorking() { a.isWorking, a.progress = false, nil }

func (a *App) showProblem(failure failed) {
	separated := explain.Separate(failure.problem)
	isMore := func(problem error) bool { return !errors.Is(problem, context.Canceled) }
	if !slices.ContainsFunc(separated, isMore) {
		a.notify(a.text.Interface.Cancelled, a.text.Errors.Interrupted)
		a.do(failure.dismiss)
		return
	}
	var problems []string
	for _, problem := range separated {
		problems = append(problems, explain.Error(problem, a.text))
	}
	if failure.advice != "" {
		problems = append(problems, failure.advice)
	}
	explained := strings.Join(problems, "\n\n")
	if open, isAsking := a.overlay.(asking); isAsking {
		open.hold(explained)
		return
	}
	notice := newNotice(a.text, a.text.Interface.Problem, explained)
	notice.dismiss = failure.dismiss
	a.open(notice)
}

// reload shows what changed outside of this window. A form is left alone, because
// a missing setup would open it again and lose what was typed.
func (a *App) reload() {
	if _, isAsking := a.overlay.(asking); !isAsking && !a.isWorking {
		a.load()
	}
}

func (a *App) spin(tick spinner.TickMsg) {
	if !a.isWorking {
		return
	}
	var next tea.Cmd
	a.spinner, next = a.spinner.Update(tick)
	a.do(next)
}

func (a *App) follow(answer response) {
	a.open(answer.overlay)
	if answer.focus != (spot{}) {
		a.focusOn(answer.focus)
	}
	a.do(answer.effect)
	if answer.operation == nil {
		return
	}
	a.isWorking = true
	a.do(a.run.work.begin(answer.operation))
	a.do(a.spinner.Tick)
}
