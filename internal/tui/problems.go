package tui

import (
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
)

const fixButton = "fix"

// problemsList has what may keep the game from opening, with a button that solves it.
type problemsList struct {
	text     i18n.Messages
	run      operations
	instance instance.Name
	findings []addon.Finding
}

func newProblemsWindow(run operations, name instance.Name, findings []addon.Finding) *listing {
	return &listing{
		heading: run.text.Problems.Title(len(findings)),
		content: &problemsList{text: run.text, run: run, instance: name, findings: findings},
	}
}

func (p *problemsList) records() []record {
	records := make([]record, len(p.findings))
	for i, finding := range p.findings {
		records[i] = record{name: finding.Member.Name, state: explain.FindingInShort(finding, p.text)}
	}
	return records
}

func (p *problemsList) details(position int) string {
	finding := p.findings[position]
	return strings.TrimSpace(explain.Finding(finding, p.text.Problems) + "\n" + explain.Fix(finding, p.text.Problems))
}

func (p *problemsList) buttons(position int) []button {
	finding, text := p.findings[position], p.text
	switch finding.Fix.Kind {
	case addon.FixByUpdate:
		return []button{{id: fixButton, symbol: repeatSymbol, label: text.Workshop.Update, weight: primary}}
	case addon.FixByInstall:
		if finding.State == addon.Missing {
			return []button{{id: fixButton, symbol: repeatSymbol, label: text.Workshop.DownloadAgain, weight: primary}}
		}
		return []button{{id: fixButton, symbol: fileSymbol, label: text.Browser.Install, weight: primary}}
	case addon.FixByTurningOn:
		return []button{{id: fixButton, symbol: activateSymbol, label: text.Switch.TurnOn, weight: primary}}
	case addon.FixByRemoval:
		return []button{{id: fixButton, symbol: closeSymbol, label: text.Interface.Remove, weight: danger}}
	}
	return []button{{id: cancelButton, label: text.Interface.Accept}}
}

func (p *problemsList) choose(chosen string, position int, _ *listing) response {
	if chosen != fixButton {
		return response{}
	}
	fix := p.findings[position].Fix
	switch fix.Kind {
	case addon.FixByUpdate:
		return response{operation: p.run.updateOne(p.instance, fix.Key)}
	case addon.FixByInstall:
		order := addon.Order{Instance: p.instance, Addon: fix.Key.Project(), Provider: fix.Key.Provider()}
		return installOrAsk(p.text, p.run, order, fix.File.Type)
	case addon.FixByTurningOn:
		return response{operation: p.run.turnOn(p.instance, fix.File)}
	case addon.FixByRemoval:
		return response{operation: p.run.removeFile(p.instance, fix.File)}
	}
	return response{}
}
