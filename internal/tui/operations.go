package tui

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/album"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/parcel"
	"github.com/3nderXP/elo/internal/recommended"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// Core is what the interface uses from the rest of Elo.
type Core struct {
	Home    storage.Home
	Library instance.Library
	Links   link.Manager
	Addons  addon.Manager
	// Modpacks imports and installs modpacks.
	Modpacks  modpack.Manager
	Replicas  replica.Manager
	Parcels   parcel.Manager
	Exporter  modpack.Exporter
	Icons     icon.Cache
	Portraits icon.Portraits
	Albums    album.Reader
	Browser   Browser
	Program   Program
	Files     FilePicker
	Launchers launcher.Manager
	Loaders   loader.Manager
	Gifts     gift.Manager
	// Recommended comes first in the search.
	Recommended recommended.List
}

// operations are commands of Bubble Tea: they run outside the main loop, so the
// screen never freezes, and answer with one of the messages below.
type operations struct {
	core  Core
	text  i18n.Messages
	work  *work
	saves *saves
}

type (
	loaded struct {
		request        int
		instances      []listedInstance
		libraryProblem error
		// waitsForMinecraft is true for who uses Elo without the game.
		waitsForMinecraft bool
		status            link.Status
		statusProblem     error
		files             []link.ExtraFile
		// interrupted has a change that stopped in the middle, if there is one.
		interrupted instance.Name
		// launcher is empty while the user has to choose one.
		launcher launcher.Launcher
		shortcut shortcutInUse
		// selected is an instance that was just created.
		selected instance.Name
		// opened has the instance of the open window. Its name is empty when there is none.
		opened openedInstance
	}
	// listedInstance has what the list shows about an instance.
	listedInstance struct {
		instance.Instance
		contents instance.Contents
		addons   map[addon.Key]bool // the ones that Elo manages and are in place
		// iconChosenAt is zero without an image of the user.
		iconChosenAt time.Time
	}
	openedInstance struct {
		listedInstance
		modpack instance.Imported
		addons  []addon.Installed
		problem error
		canUndo bool
	}
	setupNeeded struct{}
	// ownershipChosen is already visible, so it says nothing.
	ownershipChosen struct{}
	// asked waits for the user to accept what was planned.
	asked struct {
		title       string
		question    string
		accept      string
		destructive bool
		apply       tea.Cmd
		dismiss     tea.Cmd // runs when the user does not accept
		decline     string  // "Cancel" when empty
		another     alternative
	}
	// alternative is another way to accept, or something to see before. It has no label when
	// there is none.
	alternative struct {
		label string
		ask   tea.Cmd
	}
	finished struct {
		heading string // "Done!" when empty
		notice  string
		created instance.Name
		// installed has the addons whose icons are worth keeping for later.
		installed []addon.Key
		// window opens after it, such as one with what is left to do.
		window overlay
	}
	// told has something to read before going on, such as what to do in another program.
	told struct{ heading, advice string }
	// handedOver says nothing, because the launcher is in front of Elo now. Elo may close after it.
	handedOver struct{}
	failed     struct {
		problem error
		advice  string
		dismiss tea.Cmd // runs after the user reads it
	}
)

// returning goes back to the window that started an operation. When the user does not accept, or it
// fails, that is the same one, and after a change it is the one that done chooses, if any.
func returning(operation, back tea.Cmd, done func(finished) finished) tea.Cmd {
	if operation == nil {
		return nil
	}
	next := func(step tea.Cmd) tea.Cmd { return returning(step, back, done) }
	return func() tea.Msg {
		switch message := operation().(type) {
		case asked:
			message.apply, message.another.ask, message.dismiss = next(message.apply), next(message.another.ask), back
			return message
		case progressed:
			message.next = next(message.next)
			return message
		case failed:
			message.dismiss = back
			return message
		case finished:
			return done(message)
		default:
			return message
		}
	}
}

// or keeps the first alternative, because a question has space for one.
func (a alternative) or(other alternative) alternative {
	if a.label == "" {
		return other
	}
	return a
}

// load reads everything that the windows show, with the addons of one instance.
func (o operations) load(request int, opened, selected instance.Name) tea.Cmd {
	return func() tea.Msg {
		instances, err := o.core.Library.List()
		if _, missing := errors.AsType[settings.NotInitializedError](err); missing {
			return setupNeeded{}
		}
		data := loaded{request: request, libraryProblem: err, selected: selected}
		for _, found := range instances {
			// The page of the instance explains a problem with its addons.
			present, _ := o.core.Addons.Present(found.Name)
			listed := listedInstance{
				Instance:     found,
				addons:       present,
				contents:     o.core.Library.Contents(found.Name),
				iconChosenAt: o.core.Portraits.ChosenAt(found.Name),
			}
			data.instances = append(data.instances, listed)
			if o.core.Addons.IsInterrupted(found.Name) {
				data.interrupted = found.Name
			}
			if found.Name == opened {
				data.opened = o.inspect(listed)
			}
		}
		data.launcher, _ = o.core.Launchers.Usual()
		data.shortcut = o.shortcutInUse()
		data.waitsForMinecraft = settings.WaitsForMinecraft(o.core.Home)
		if data.waitsForMinecraft {
			return data
		}
		data.status, data.statusProblem = o.core.Links.Status()
		// The status has the same problems, and explains them.
		data.files, _ = o.core.Links.ExtraFiles()
		return data
	}
}

func (o operations) inspect(listed listedInstance) openedInstance {
	opened := openedInstance{listedInstance: listed}
	// Without a description, the instance only looks like one without a modpack.
	opened.modpack, _ = o.core.Library.Describe(listed.Name)
	opened.addons, opened.problem = o.core.Addons.List(listed.Name)
	points, _ := o.core.Addons.History(listed.Name)
	opened.canUndo = len(points) > 0
	return opened
}

func (o operations) relate(opened openedInstance) tea.Cmd {
	return func() tea.Msg {
		// Without them, the page only has no tree.
		needs, _ := o.core.Addons.Needs(opened.Name)
		return related{instance: opened.Name, addons: opened.addons, needs: needs}
	}
}

func attempt(work func() error, notice string) tea.Cmd {
	return func() tea.Msg {
		if err := work(); err != nil {
			return failed{problem: err}
		}
		return finished{notice: notice}
	}
}

// saves keeps quick changes in order: only the last one has to reach the disk.
type saves struct {
	mutex sync.Mutex
	last  atomic.Int64
}

// savePreferences says nothing when it works, because the change is already visible.
// During the first setup there is nowhere to save them.
func (o operations) savePreferences(chosen settings.Preferences) tea.Cmd {
	number := o.saves.last.Add(1)
	return func() tea.Msg {
		o.saves.mutex.Lock()
		defer o.saves.mutex.Unlock()
		if number != o.saves.last.Load() {
			return nil
		}
		err := o.core.Links.SavePreferences(chosen)
		if _, isEarly := errors.AsType[settings.NotInitializedError](err); err == nil || isEarly {
			return nil
		}
		return failed{problem: err}
	}
}

// chooseOwnership waits for the one before it, because the user can change many quickly.
func (o operations) chooseOwnership(path link.Path, isOwn bool) tea.Cmd {
	return func() tea.Msg {
		o.saves.mutex.Lock()
		defer o.saves.mutex.Unlock()
		if err := o.core.Links.ChooseOwnership(string(path), isOwn); err != nil {
			return failed{problem: err}
		}
		return ownershipChosen{}
	}
}

func (o operations) create(nameText string, version instance.MinecraftVersion, loader instance.Loader, usesDefaults bool) tea.Cmd {
	return func() tea.Msg {
		name, err := instance.ParseName(nameText)
		if err != nil {
			return failed{problem: err}
		}
		if err := o.core.Library.Create(name, version, loader); err != nil {
			return failed{problem: err}
		}
		if usesDefaults {
			if err := o.core.Library.UseDefaultSettings(name); err != nil {
				return failed{problem: err}
			}
		}
		return finished{notice: o.text.Instances.Created(nameText), created: name}
	}
}

// activating is what an activation says, and what comes after it.
type activating struct {
	accept string
	// explanation follows the question, if there is one.
	explanation string
	// before turns the activation into one that does something else first, and that a problem in it
	// stops. It is nil when there is nothing to do.
	before func(activate tea.Cmd) tea.Cmd
	after  tea.Cmd
}

func (a activating) apply(activation link.Activation) tea.Cmd {
	activate := func() tea.Msg {
		if err := activation.Apply(); err != nil {
			return failed{problem: err}
		}
		return a.after()
	}
	if a.before == nil {
		return activate
	}
	return a.before(activate)
}

func (o operations) activate(name instance.Name) tea.Cmd {
	return o.askToActivate(name, activating{
		accept: o.text.Interface.Activate,
		after:  func() tea.Msg { return finished{notice: o.text.Interface.Activated(string(name))} },
	})
}

// askToActivate asks nothing when there is nothing to decide or to explain.
func (o operations) askToActivate(name instance.Name, wanted activating) tea.Cmd {
	return func() tea.Msg {
		activation, err := o.core.Links.PlanActivation(name, link.Backup)
		if err != nil {
			return failed{problem: err}
		}
		apply := wanted.apply(activation)
		question := explain.ActivationQuestion(activation, o.text.Instances)
		if len(activation.Ignored) > 0 {
			question += "\n\n" + o.text.Instances.IgnoredPaths(activation.Ignored)
		}
		another := o.offerReplacement(name, wanted)
		if problems := o.problemsBeforeOpening(name); problems != "" {
			question = strings.TrimSpace("▲ " + problems + "\n\n" + question)
			another = another.or(alternative{label: o.text.Workshop.SeeProblems, ask: o.check(name)})
		}
		question = strings.TrimSpace(question + "\n\n" + wanted.explanation)
		if question == "" {
			return apply()
		}
		return asked{title: string(name), question: question, accept: wanted.accept, apply: apply, another: another}
	}
}

// offerReplacement is for who does not want the files that an activation would keep.
func (o operations) offerReplacement(name instance.Name, wanted activating) alternative {
	activation, err := o.core.Links.PlanActivation(name, link.Replace)
	if err != nil || len(activation.Deletes()) == 0 {
		return alternative{}
	}
	return alternative{label: o.text.Interface.DeleteMine, ask: func() tea.Msg {
		return asked{
			title:       string(name),
			question:    o.text.Interface.ConfirmReplacement(string(name), activation.Deletes()),
			accept:      o.text.Interface.DeleteMine,
			destructive: true,
			apply:       wanted.apply(activation),
		}
	}}
}

func (o operations) deactivate() tea.Msg {
	reset, err := o.core.Links.PlanReset()
	if err != nil {
		return failed{problem: err}
	}
	if !reset.IsNeeded() {
		return finished{notice: o.text.Instances.NothingToReset}
	}
	return asked{
		title:    o.text.Interface.Deactivate,
		question: o.text.Instances.ConfirmReset,
		accept:   o.text.Interface.Deactivate,
		apply:    attempt(reset.Apply, o.text.Instances.Reset),
	}
}

func (o operations) remove(name instance.Name) tea.Cmd {
	return func() tea.Msg {
		question := asked{
			title:       string(name),
			question:    o.text.Interface.ConfirmRemoval(string(name)),
			accept:      o.text.Interface.RemoveInstance,
			destructive: true,
		}
		removal, err := o.core.Links.PlanRemoval(name)
		work := removal.Apply
		if _, inUse := errors.AsType[instance.ActiveError](err); inUse {
			question.question = o.text.Interface.ConfirmRemovalInUse(string(name))
			work, err = o.planResetAndRemoval(name)
		}
		if err != nil {
			return failed{problem: err}
		}
		question.apply = attempt(work, o.text.Instances.Removed(string(name)))
		return question
	}
}

// The reset is planned before the question, so that accepting it cannot deactivate
// an instance that became active later.
func (o operations) planResetAndRemoval(name instance.Name) (work func() error, err error) {
	reset, err := o.core.Links.PlanReset()
	return func() error {
		if err := reset.Apply(); err != nil {
			return err
		}
		removal, err := o.core.Links.PlanRemoval(name)
		if err != nil {
			return err
		}
		return removal.Apply()
	}, err
}
