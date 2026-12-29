package tui

import (
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
)

// prospect is a result of the search, for the instance that would receive it as it is now.
type prospect struct {
	key    addon.Key
	target instance.Name
	game   instance.Target
}

// prospects know what comes with each result that somebody looked at.
type prospects struct {
	arrived map[prospect]outlookArrived
	asked   map[prospect]bool
	// rooted is the one whose tree has the cursor.
	rooted prospect
}

func newProspects() prospects {
	return prospects{arrived: map[prospect]outlookArrived{}, asked: map[prospect]bool{}}
}

func (p *searchPage) prospect() (prospect, bool) {
	selected, found := p.selected()
	target, _ := p.chosenTarget()
	return prospect{key: selected.Key, target: p.target, game: target.Target()}, found
}

// watch waits until the user stays at a result, because each one costs some requests.
func (p *searchPage) watch() tea.Cmd {
	const glance = 250 * time.Millisecond
	chosen, found := p.prospect()
	if !found || p.prospects.asked[chosen] {
		return nil
	}
	return tea.Tick(glance, func(time.Time) tea.Msg { return prospectWatched{chosen} })
}

func (p *searchPage) foresee(watched prospect) tea.Cmd {
	selected, _ := p.selected()
	if chosen, found := p.prospect(); !found || chosen != watched || p.prospects.asked[chosen] {
		return nil
	}
	p.prospects.asked[watched] = true
	return p.run.foresee(watched, selected)
}

// keep returns the icons that the tree shows. A long tree has only names.
func (p *searchPage) keep(arrived outlookArrived) []icon.Wanted {
	const mostIcons = 16
	p.prospects.arrived[arrived.prospect] = arrived
	// Who comes back later may have internet again.
	p.prospects.asked[arrived.prospect] = arrived.problem == nil
	companions := p.companions(arrived.prospect)
	if len(companions) > mostIcons {
		return nil
	}
	var wanted []icon.Wanted
	for _, one := range companions {
		if one.heading == "" {
			wanted = append(wanted, icon.Wanted{Key: one.Key, Address: one.Project.IconAddress})
		}
	}
	return wanted
}

// companion is a branch of the tree of a result. A heading has no addon.
type companion struct {
	addon.Companion
	depth   int
	heading string
}

func (p *searchPage) companions(of prospect) []companion {
	outlook := p.prospects.arrived[of].outlook
	if len(outlook.Includes) > 0 {
		return append([]companion{{heading: p.text.Browser.Includes(len(outlook.Includes))}}, below(outlook.Includes, 1)...)
	}
	if len(outlook.Needs) > 0 {
		return append([]companion{{heading: p.text.Workshop.Needs}}, below(outlook.Needs, 1)...)
	}
	return nil
}

func below(needs []addon.Companion, depth int) []companion {
	var found []companion
	for _, one := range needs {
		found = append(found, companion{Companion: one, depth: depth})
		found = append(found, below(one.Needs, depth+1)...)
	}
	return found
}

// relate adds the tree to what is shown about a result, or says why there is none.
func (p *searchPage) relate(shown subject) subject {
	of, _ := p.prospect()
	arrived, isKnown := p.prospects.arrived[of]
	target, _ := p.chosenTarget()
	for _, one := range p.companions(of) {
		drawn := branch{depth: one.depth, heading: one.heading, name: one.Project.Name, portrait: portrait{key: one.Key, kind: one.Project.Type}}
		if target.addons[one.Key] {
			drawn.name, drawn.detail = acceptSymbol+" "+drawn.name, p.text.Browser.AlreadyInstalled
		}
		shown.branches = append(shown.branches, drawn)
	}
	shown.relations, shown.alone = p.text.Workshop.Relations, p.text.Pages.NeedsNothing
	switch {
	case !isKnown:
		shown.alone = p.text.Browser.Foreseeing
	case arrived.problem != nil:
		shown.alone = explain.Error(arrived.problem, p.text)
	case shown.portrait.kind == addon.Modpack && len(shown.branches) == 0:
		shown.alone = p.text.Browser.IncludesUnknown
	}
	shown.chooseBranch = func(l *list) {
		l.rootAt(shown.branches, p.prospects.rooted == of)
		p.prospects.rooted = of
	}
	return shown
}

// lookFor searches the addon of a branch, where it can be read about and installed.
func (p *searchPage) lookFor(position int) response {
	of, _ := p.prospect()
	companions := p.companions(of)
	if position >= len(companions) || companions[position].heading != "" {
		return response{}
	}
	wanted := companions[position].Project
	if at := slices.Index(kinds, wanted.Type); at >= 0 {
		p.kind = wanted.Type
		p.list(kindTab).choose(at)
	}
	p.query.fill(wanted.Name)
	return response{focus: spot{id: searchField}, effect: p.search()}
}
