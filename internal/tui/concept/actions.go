package concept

import (
	"image"
	"regexp"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
)

// Everything that can have the focus.
const (
	playButton     = "play"
	openButton     = "open"
	switchButton   = "switch"
	secretButton   = "secret"
	activateButton = "activate"
	moreButton     = "more"
	moreRow        = "more-row"

	createButton  = "create"
	packButton    = "pack"
	importButton  = "import"
	captureButton = "capture"
	instanceTile  = "instance"
	sortButton    = "sort"

	addButton     = "add"
	addonRow      = "addon"
	relationRow   = "relation"
	pinButton     = "pin"
	updateButton  = "update"
	restoreButton = "restore"
	adoptButton   = "adopt"
	removeButton  = "remove"

	searchField   = "search"
	targetField   = "target"
	providerField = "provider"
	kindTab       = "kind"
	resultRow     = "result"
	installButton = "install"
	addHereButton = "add-here"
	seeButton     = "see"

	groupTab        = "group"
	optionRow       = "option"
	folderButton    = "folder"
	launcherButton  = "launcher"
	giveBackButton  = "give-back"
	lookButton      = "look"
	guideButton     = "guide"
	uninstallButton = "uninstall"

	codeButton    = "code"
	problemButton = "problem"
	siteButton    = "site"
	newsButton    = "news"

	nameField    = "name"
	versionField = "version"
	loaderField  = "loader"
	gameField    = "game"
	acceptButton = "accept"
	cancelButton = "cancel"

	// Only the mouse reaches the arrows of an option.
	previousValue = "previous"
	nextValue     = "next"
)

var sampleLoaders = []string{"Fabric", "Forge", "NeoForge", "Quilt", "vanilla"}

func (c *Concept) selected() instance {
	arranged := c.instances
	return arranged[max(0, min(c.list(instanceTile).chosen(), len(arranged)-1))]
}

// playing is the instance of the first screen, or the chosen one inside of a page.
func (c *Concept) playing() instance {
	if !c.isHome() {
		return c.selected()
	}
	at := slices.IndexFunc(c.instances, func(one instance) bool { return one.name == c.active })
	return c.instances[max(0, at)]
}

// addons are the ones of the chosen instance, in the chosen order.
func (c *Concept) addons() []sampleAddon {
	return sorted(c.installed[c.selected().name], c.wayOfAddons())
}

func (c *Concept) selectedAddon() (sampleAddon, bool) {
	among := c.addons()
	if len(among) == 0 {
		return sampleAddon{}, false
	}
	return among[min(c.list(addonRow).chosen(), len(among)-1)], true
}

// change applies something to the chosen addon.
func (c *Concept) change(apply func(chosen *sampleAddon)) {
	shown, found := c.selectedAddon()
	if !found {
		return
	}
	among := c.installed[c.selected().name]
	at := slices.IndexFunc(among, func(one sampleAddon) bool { return one.name == shown.name })
	apply(&among[at])
}

func (c *Concept) chooseAddon(name string) {
	at := slices.IndexFunc(c.addons(), func(one sampleAddon) bool { return one.name == name })
	if at >= 0 {
		c.list(addonRow).choose(at)
	}
}

func (c *Concept) chooseInstance(name string) {
	at := slices.IndexFunc(c.instances, func(one instance) bool { return one.name == name })
	c.list(instanceTile).choose(max(0, at))
}

// open goes to a section. The first one is the title screen, which is behind the window.
func (c *Concept) open(section int) {
	c.overlay, c.toast = noOverlay, ""
	if section == homeSection {
		c.closePage()
		return
	}
	isBack := c.waiting.section == section
	wasHome := c.isHome()
	c.section, c.isInOne = section, isBack && c.waiting.isInOne
	c.waiting = page{}
	c.focus = map[int]spot{
		instancesSection: {instanceTile, c.list(instanceTile).chosen()}, addonsSection: {id: searchField},
		settingsSection: {groupTab, c.list(groupTab).chosen()}, helpSection: {id: guideButton},
	}[section]
	if c.isInOne {
		c.focus = spot{id: playButton}
	}
	c.rename()
	if wasHome {
		c.desktop.Open(pageWindow, c.slotArea(section))
	}
}

func (c *Concept) rename() { c.desktop.Rename(pageWindow, c.pageTitle()) }

func (c *Concept) pageTitle() string {
	title := c.slots[c.section].label
	if c.isInOne {
		title += " › " + c.selected().name
	}
	return title
}

func (c *Concept) closePage() {
	if !c.isHome() {
		c.desktop.Close()
	}
	c.settle()
}

// settle follows a window that was closed or minimized, also by its own buttons.
func (c *Concept) settle() {
	if !c.isHome() || c.section == homeSection {
		return
	}
	if c.desktop.IsRunning(pageWindow) {
		c.waiting = page{c.section, c.isInOne}
	}
	c.section, c.isInOne = homeSection, false
	c.focusHome()
}

func (c *Concept) minimize() {
	c.waiting = page{c.section, c.isInOne}
	c.desktop.Minimize()
	c.settle()
}

func (c *Concept) focusHome() {
	c.focus = spot{id: playButton}
	if c.options.IsNew {
		c.focus = spot{id: packButton}
	}
}

func (c *Concept) back() {
	switch {
	case c.overlay == orderOverlay:
		c.list(orderRow(c.sorting)).choose(c.sorted)
		c.leaveOverlay()
	case c.overlay != noOverlay:
		c.leaveOverlay()
	case c.isInOne:
		c.isInOne = false
		c.focus = spot{instanceTile, c.list(instanceTile).chosen()}
		c.rename()
	default:
		c.closePage()
	}
}

func (c *Concept) leaveOverlay() { c.overlay, c.focus = noOverlay, c.behind }

// ask shows an overlay, which grows from its middle.
func (c *Concept) ask(overlay overlay, focus spot) {
	if c.overlay == noOverlay {
		c.behind = c.focus
	}
	c.overlay, c.focus = overlay, focus
	area := c.drawOverlay().Area
	if c.values[animationSetting] != 0 {
		return
	}
	middle := (area.Min.Y + area.Max.Y) / 2
	c.reveal.JumpTo(image.Rect(area.Min.X, middle, area.Max.X, middle+1))
	c.reveal.MoveTo(area)
}

func (c *Concept) askAbout(asked question) {
	c.question = asked
	c.ask(questionOverlay, spot{id: cancelButton})
}

func (c *Concept) explain() {
	if shown := c.tip(); shown != (tip{}) {
		c.shown = shown
		c.ask(tipOverlay, spot{id: acceptButton})
	}
}

func (c *Concept) sort(order int) {
	c.sorting = order
	c.sorted = c.list(orderRow(order)).chosen()
	c.ask(orderOverlay, spot{orderRow(order), c.sorted})
}

// order starts at the top, where the user sees what comes first.
func (c *Concept) order(chosen int) {
	c.sorted = chosen
	c.list(orderRow(c.sorting)).choose(chosen)
	if c.sorting == instanceOrder {
		c.instances = sorted(c.instances, c.wayOfInstances())
	}
	id := []string{instanceTile, addonRow, resultRow}[c.sorting]
	c.list(id).choose(0)
	c.leaveOverlay()
	c.focus = spot{id: id}
}

func (c *Concept) activate(at spot) {
	c.focus = at
	if strings.HasPrefix(at.id, "order:") {
		c.order(at.index)
		return
	}
	actions := map[string]func(){
		slotTarget:     func() { c.open(at.index) },
		playButton:     c.askToPlay,
		openButton:     c.openInstance,
		instanceTile:   c.openInstance,
		switchButton:   func() { c.open(instancesSection) },
		secretButton:   c.explain,
		activateButton: c.toggleActive,
		moreButton:     func() { c.ask(moreOverlay, spot{id: moreRow}) },
		moreRow:        func() { c.chooseMore(at.index) },
		sortButton:     func() { c.sort(at.index) },

		createButton: func() {
			c.form = form{version: "1.21.1"}
			c.ask(formOverlay, spot{id: nameField})
		},
		packButton: func() { c.browse(addon.Modpack) },
		addButton:  func() { c.browse(addon.Mod) },

		addonRow:      c.goToAddon,
		relationRow:   c.followRelation,
		pinButton:     c.togglePin,
		updateButton:  c.update,
		restoreButton: func() { c.repair(addon.Managed) },
		adoptButton:   func() { c.repair(addon.Managed) },
		removeButton:  c.askToRemove,

		searchField:   func() { c.focusResults() },
		targetField:   func() { c.turn(targetField, 1) },
		providerField: func() { c.turn(providerField, 1) },
		resultRow:     c.goToResult,
		installButton: c.install,
		addHereButton: c.install,
		seeButton:     c.seeInstalled,

		librarySlot: func() { c.openLink(libraries[at.index].address) },

		optionRow:   func() { c.turn(optionRow, 1) },
		loaderField: func() { c.turn(loaderField, 1) },
		gameField:   func() { c.turn(gameField, 1) },
		nameField:   func() { c.focus = spot{id: versionField} },

		versionField: func() { c.focus = spot{id: loaderField} },
		acceptButton: c.accept,
		cancelButton: c.back,
	}
	act, found := actions[at.id]
	switch {
	case found:
		act()
	case at.id == kindTab || at.id == groupTab:
		// A tab opens as soon as it has the focus.
	case links[at.id] != "":
		c.openLink(links[at.id])
	default:
		c.toast = c.text.Concept.OnlyReal
	}
}

// askToPlay does nothing for who has no instance yet.
func (c *Concept) askToPlay() {
	if !c.isHome() || !c.options.IsNew {
		c.ask(playOverlay, spot{id: acceptButton})
	}
}

func (c *Concept) openInstance() {
	if c.isHome() {
		c.chooseInstance(c.playing().name)
		c.open(instancesSection)
	}
	c.isInOne, c.focus = true, spot{id: playButton}
	c.list(addonRow).choose(0)
	c.rename()
}

func (c *Concept) toggleActive() {
	name := c.selected().name
	if c.active == name {
		c.active, c.toast = "", c.text.Tips.Deactivate
		return
	}
	c.active, c.toast = name, c.text.Interface.Activated(name)
}

func (c *Concept) chooseMore(index int) {
	const updateAddons, removeInstance = 0, 11
	c.leaveOverlay()
	switch index {
	case updateAddons:
		c.updateAll()
	case removeInstance:
		name := c.selected().name
		c.askAbout(question{
			title: c.text.Interface.RemoveInstance, text: c.text.Interface.ConfirmRemoval(name), label: c.text.Interface.RemoveInstance,
			accept: func() { c.removeInstance(name) },
		})
	default:
		c.toast = c.text.Concept.OnlyReal
	}
}

func (c *Concept) removeInstance(name string) {
	if len(c.instances) == 1 {
		return
	}
	c.instances = slices.DeleteFunc(c.instances, func(one instance) bool { return one.name == name })
	c.list(instanceTile).choose(0)
	c.target = 0
	if c.active == name {
		c.active = ""
	}
	c.isInOne, c.focus = false, spot{id: instanceTile}
	c.toast = c.text.Concept.Removed(name)
	c.rename()
}

func (c *Concept) browse(kind addon.Type) {
	if c.isInOne {
		c.target = c.list(instanceTile).chosen()
	}
	c.query = ""
	c.list(kindTab).choose(slices.Index(kinds, kind))
	c.list(resultRow).choose(0)
	c.open(addonsSection)
}

func (c *Concept) focusResults() {
	if len(c.results()) > 0 {
		c.focus = spot{resultRow, c.list(resultRow).chosen()}
	}
}

func (c *Concept) isNarrow() bool { return c.windowArea().Dx()-4 < narrow }

// goToAddon goes on to what can be done with the addon.
func (c *Concept) goToAddon() {
	if c.isNarrow() {
		c.ask(addonOverlay, spot{id: pinButton})
	}
	c.focus = spot{id: c.firstActionOfAddon()}
}

func (c *Concept) firstActionOfAddon() string {
	shown, _ := c.selectedAddon()
	switch {
	case shown.state == addon.Missing:
		return restoreButton
	case shown.state == addon.External:
		return adoptButton
	case shown.newer != "" && !shown.isPinned:
		return updateButton
	}
	return pinButton
}

func (c *Concept) followRelation() {
	tree := c.list(relationRow).tree
	if tree == nil || c.focus.index >= len(tree.Branches) || c.section != instancesSection {
		return
	}
	name := tree.Branches[c.focus.index].Title
	if c.overlay == addonOverlay {
		c.leaveOverlay()
	}
	c.chooseAddon(name)
	c.focus = spot{addonRow, c.list(addonRow).chosen()}
}

func (c *Concept) togglePin() {
	c.change(func(chosen *sampleAddon) {
		chosen.isPinned = !chosen.isPinned
		c.toast = c.text.Concept.Unpinned(chosen.name)
		if chosen.isPinned {
			c.toast = c.text.Concept.Pinned(chosen.name)
		}
	})
	c.focus = spot{id: pinButton}
}

func (c *Concept) update() {
	c.change(func(chosen *sampleAddon) {
		chosen.version, chosen.newer = chosen.newer, ""
		c.toast = c.text.Concept.Updated(chosen.name, chosen.version)
	})
	c.focus = spot{id: pinButton}
}

func (c *Concept) updateAll() {
	among, count := c.installed[c.selected().name], 0
	for i := range among {
		if among[i].newer != "" && !among[i].isPinned {
			among[i].version, among[i].newer = among[i].newer, ""
			count++
		}
	}
	c.toast = c.text.Workshop.Updated(count)
}

func (c *Concept) repair(state addon.State) {
	c.change(func(chosen *sampleAddon) { chosen.state, chosen.origin = state, addon.Chosen })
	c.focus = spot{id: pinButton}
}

// askToRemove tells who would stop working.
func (c *Concept) askToRemove() {
	shown, found := c.selectedAddon()
	if !found {
		return
	}
	asked := question{
		title: c.text.Interface.Remove, text: c.text.Concept.ConfirmGone(shown.name), label: c.text.Interface.Remove,
		accept: func() { c.remove(shown.name) },
	}
	if users := usersOf(shown.name, c.addons()); len(users) > 0 {
		asked.detail = "▲ " + c.text.Workshop.NeededBy(strings.Join(users, ", ")) + "."
	}
	c.askAbout(asked)
}

func (c *Concept) remove(addonName string) {
	name := c.selected().name
	c.installed[name] = slices.DeleteFunc(c.installed[name], func(one sampleAddon) bool { return one.name == addonName })
	c.list(addonRow).choose(min(c.list(addonRow).chosen(), max(0, len(c.installed[name])-1)))
	c.toast = c.text.Concept.Removed(addonName)
	c.focus = spot{addonRow, c.list(addonRow).chosen()}
}

func (c *Concept) goToResult() {
	if c.isNarrow() {
		c.ask(addonOverlay, spot{id: installButton})
		return
	}
	c.focus = spot{id: installButton}
	if shown, _ := c.selectedResult(); c.has(shown) {
		c.focus = spot{id: seeButton}
	}
}

func (c *Concept) install() {
	shown, found := c.selectedResult()
	if !found || c.isFetching() {
		return
	}
	if c.overlay == addonOverlay {
		c.leaveOverlay()
	}
	c.fetching, c.download = shown, 0
	c.focusResults()
}

func (c *Concept) finishDownload() {
	arrived, name := c.fetching, c.instances[c.target].name
	c.isSteady = false
	c.celebrate()
	c.fetching, c.download = sampleAddon{}, 0
	c.toast = c.text.Browser.Installed(arrived.name, name)
	c.news = c.toast
	if arrived.kind == addon.Modpack || c.hasIn(name, arrived.name) {
		return
	}
	arrived.origin, arrived.newer, arrived.isPinned, arrived.state = addon.Chosen, "", false, addon.Managed
	c.installed[name] = append(c.installed[name], arrived)
	for _, needed := range needsOf(arrived, 0, map[string]bool{}) {
		if one := addonNamed(needed.name); !c.hasIn(name, one.name) {
			c.installed[name] = append(c.installed[name], one)
		}
	}
}

func (c *Concept) hasIn(name, addonName string) bool {
	return slices.ContainsFunc(c.installed[name], func(one sampleAddon) bool { return one.name == addonName })
}

func (c *Concept) seeInstalled() {
	shown, _ := c.selectedResult()
	name := c.instances[c.target].name
	c.open(instancesSection)
	c.chooseInstance(name)
	c.openInstance()
	c.chooseAddon(shown.name)
	c.focus = spot{addonRow, c.list(addonRow).chosen()}
}

// turn goes to another value of what has the arrows.
func (c *Concept) turn(id string, delta int) {
	next := func(value, total int) int { return ((value+delta)%total + total) % total }
	switch id {
	case targetField:
		c.target = next(c.target, len(c.instances))
	case providerField:
		c.values[id] = next(c.values[id], len(providers))
	case loaderField:
		c.values[id] = next(c.values[id], len(sampleLoaders))
	case gameField:
		c.values[id] = next(c.values[id], 2)
	case optionRow:
		c.turnOption(next)
	}
}

func (c *Concept) turnOption(next func(value, total int) int) {
	options := c.settings()
	if len(options) == 0 {
		return
	}
	option := options[min(c.list(optionRow).chosen(), len(options)-1)]
	c.values[option.id] = next(c.values[option.id], len(option.values))
	switch option.id {
	case themeSetting:
		c.drawLandscape()
	case languageSetting:
		c.speak(i18n.Languages()[c.values[languageSetting]])
	case animationSetting:
		c.desktop.Animate(c.values[animationSetting] == 0)
	}
}

func (c *Concept) accept() {
	switch c.overlay {
	case playOverlay:
		c.active = c.playing().name
		c.leaveOverlay()
		c.toast = c.text.Interface.Activated(c.active)
	case questionOverlay:
		c.leaveOverlay()
		c.question.accept()
	case formOverlay:
		c.create()
	default:
		c.back()
	}
}

var validName = regexp.MustCompile("^[A-Za-z0-9_-]+$")

func (c *Concept) create() {
	if !validName.MatchString(c.form.name) {
		c.form.problem, c.focus = c.text.Tips.Name, spot{id: nameField}
		return
	}
	loader := sampleLoaders[c.values[loaderField]%len(sampleLoaders)]
	c.instances = append(c.instances, instance{name: c.form.name, version: c.form.version, loader: loader})
	c.leaveOverlay()
	c.options.IsNew = false
	name := c.form.name
	c.open(instancesSection)
	c.chooseInstance(name)
	c.openInstance()
	c.toast = c.text.Instances.Created(name)
}

// palettes of the sketch are changed with a key, to compare them fast.
func (c *Concept) nextTheme() {
	c.values[themeSetting] = (c.theme() + 1) % len(c.themes)
	c.drawLandscape()
}
