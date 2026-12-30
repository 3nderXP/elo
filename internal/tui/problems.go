package tui

import (
	"cmp"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

const fixButton = "fix"

// problemsList has what may keep the game from opening, with the buttons that end each problem. The
// first row marks all of them, when there is more than one addon.
type problemsList struct {
	text     i18n.Messages
	run      operations
	instance instance.Name
	findings []addon.Finding
	marked   map[addon.File]bool
}

func newProblemsWindow(run operations, name instance.Name, findings []addon.Finding) *listing {
	content := &problemsList{text: run.text, run: run, instance: name, findings: findings, marked: map[addon.File]bool{}}
	return &listing{heading: run.text.Problems.Title(len(findings)), content: content, chosen: content.rowsBefore()}
}

// rowsBefore is where the problems start.
func (p *problemsList) rowsBefore() int {
	if len(p.culprits()) > 1 {
		return 1
	}
	return 0
}

// culprits has each addon once, because it may have several problems.
func (p *problemsList) culprits() []addon.Finding {
	var culprits []addon.Finding
	for _, finding := range p.findings {
		isThere := slices.ContainsFunc(culprits, func(other addon.Finding) bool { return other.Culprit.File == finding.Culprit.File })
		if !isThere {
			culprits = append(culprits, finding)
		}
	}
	return culprits
}

func (p *problemsList) records() []record {
	var records []record
	if p.rowsBefore() > 0 {
		records = append(records, record{name: p.text.Problems.All})
	}
	for _, finding := range p.findings {
		records = append(records, record{
			name: finding.Member.Name, state: explain.FindingInShort(finding, p.text), detail: finding.Culprit.File.String(),
		})
	}
	return records
}

// at is empty for the row of all of them.
func (p *problemsList) at(position int) (finding addon.Finding, isOne bool) {
	position -= p.rowsBefore()
	if position < 0 {
		return addon.Finding{}, false
	}
	return p.findings[position], true
}

func (p *problemsList) isMarked(position int) bool {
	if finding, isOne := p.at(position); isOne {
		return p.marked[finding.Culprit.File]
	}
	return len(p.chosen()) == len(p.culprits())
}

func (p *problemsList) mark(position int) {
	wanted := !p.isMarked(position)
	if finding, isOne := p.at(position); isOne {
		p.marked[finding.Culprit.File] = wanted
		return
	}
	for _, finding := range p.findings {
		p.marked[finding.Culprit.File] = wanted
	}
}

func (p *problemsList) chosen() []addon.Finding {
	return slices.DeleteFunc(p.culprits(), func(finding addon.Finding) bool { return !p.marked[finding.Culprit.File] })
}

func (p *problemsList) details(position int) string {
	finding, isOne := p.at(position)
	if !isOne {
		return p.text.Problems.MarkAll
	}
	return strings.TrimSpace(explain.Finding(finding, p.text.Problems) + "\n" + explain.Fix(finding, p.text.Problems))
}

// targets is what turning off and removing act on: what is marked, or the row.
func (p *problemsList) targets(position int) []addon.Finding {
	if marked := p.chosen(); len(marked) > 0 {
		return marked
	}
	if finding, isOne := p.at(position); isOne {
		return []addon.Finding{finding}
	}
	return nil
}

func canTurnOff(findings []addon.Finding) []addon.Finding {
	return slices.DeleteFunc(slices.Clone(findings), func(finding addon.Finding) bool { return !finding.CanTurnOff() })
}

func (p *problemsList) buttons(position int) []button {
	var buttons []button
	targets, text := p.targets(position), p.text.Problems
	if finding, isOne := p.at(position); isOne && len(p.chosen()) == 0 {
		buttons = p.solution(finding)
	}
	turning, longest := button{id: turnButton, symbol: deactivateSymbol}, shortestName
	if len(buttons) == 0 {
		// Turning off loses nothing, so it is the best way when there is nothing to install.
		turning.weight, longest = primary, longestName
	}
	if switchable := canTurnOff(targets); len(switchable) > 0 {
		turning.label = text.TurnOffButton(namesFor(switchable, longest))
		buttons = append(buttons, turning)
	}
	if len(targets) > 0 {
		buttons = append(buttons, button{id: removeButton, symbol: closeSymbol, label: text.RemoveButton(namesFor(targets, longest)), weight: danger})
	}
	return buttons
}

// The names of the buttons are this long at most, so that three of them, or two, are side by side in
// the smallest terminals.
const (
	shortestName = 12
	longestName  = 26
)

// namesFor prefers the file when two have the same name.
func namesFor(findings []addon.Finding, longest int) []string {
	names := make([]string, len(findings))
	for i, finding := range findings {
		name := cmp.Or(finding.Culprit.Name, finding.Member.Name)
		if finding.Kind == lineup.Repeated {
			name = finding.Culprit.File.Name
		}
		names[i] = ansi.Truncate(name, longest, "…")
	}
	return names
}

// solution keeps the addon working.
func (p *problemsList) solution(finding addon.Finding) []button {
	text, name := p.text.Problems, ansi.Truncate(finding.Fix.Name, shortestName, "…")
	switch finding.Fix.Kind {
	case addon.FixByUpdate:
		return []button{{id: fixButton, symbol: repeatSymbol, label: text.UpdateButton(name), weight: primary}}
	case addon.FixByInstall:
		if finding.State == addon.Missing {
			return []button{{id: fixButton, symbol: fileSymbol, label: text.DownloadButton(name), weight: primary}}
		}
		return []button{{id: fixButton, symbol: fileSymbol, label: text.InstallButton(name), weight: primary}}
	case addon.FixByTurningOn:
		return []button{{id: fixButton, symbol: activateSymbol, label: text.TurnOnButton(name), weight: primary}}
	}
	return nil
}

func filesIn(findings []addon.Finding) []addon.File {
	files := make([]addon.File, len(findings))
	for i, finding := range findings {
		files[i] = finding.Culprit.File
	}
	return files
}

// order is what installs what is missing.
func (p *problemsList) order(fix addon.Fix) addon.Order {
	return addon.Order{Instance: p.instance, Addon: fix.Key.Project(), Provider: fix.Key.Provider()}
}

// choose comes back to the window when the user does not accept, and checks again after a change.
func (p *problemsList) choose(chosen string, position int, open *listing) response {
	finding, _ := p.at(position)
	if fix := finding.Fix; chosen == fixButton && fix.Kind == addon.FixByInstall && fix.File.Type == addon.Shader {
		return response{overlay: newShaderForm(p.text, p.run, p.order(fix))}
	}
	operation := p.operationOf(chosen, position)
	if operation == nil {
		return response{}
	}
	return response{overlay: open, operation: returning(operation, offer(open), func(done finished) finished { return p.run.withProblemsLeft(p.instance, done) })}
}

func (p *problemsList) operationOf(chosen string, position int) tea.Cmd {
	switch chosen {
	case turnButton:
		return p.run.turnOff(p.instance, filesIn(canTurnOff(p.targets(position)))...)
	case removeButton:
		return p.run.removeFiles(p.instance, filesIn(p.targets(position))...)
	}
	finding, _ := p.at(position)
	switch fix := finding.Fix; fix.Kind {
	case addon.FixByUpdate:
		return p.run.updateOne(p.instance, fix.Key)
	case addon.FixByInstall:
		return p.run.install(p.order(fix))
	case addon.FixByTurningOn:
		return p.run.turnOn(p.instance, fix.File)
	}
	return nil
}
