package tui

import (
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/widget"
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
		title:   run.text.Problems.Title(len(findings)),
		content: &problemsList{text: run.text, run: run, instance: name, findings: findings},
	}
}

func (p *problemsList) columns() []string {
	return []string{p.text.Addons.NameColumn, p.text.Workshop.ProblemColumn}
}

func (p *problemsList) rows() [][]string {
	rows := make([][]string, len(p.findings))
	for i, finding := range p.findings {
		rows[i] = []string{finding.Member.Name, explain.FindingInShort(finding, p.text)}
	}
	return rows
}

func (p *problemsList) details(position int) string {
	finding := p.findings[position]
	return strings.TrimSpace(explain.Finding(finding, p.text.Problems) + "\n" + explain.Fix(finding, p.text.Problems))
}

func (p *problemsList) buttons(position int) []widget.Button {
	finding, text := p.findings[position], p.text
	switch finding.Fix.Kind {
	case addon.FixByUpdate:
		return []widget.Button{{ID: fixButton, Symbol: repeatSymbol, Label: text.Workshop.Update}}
	case addon.FixByInstall:
		if finding.State == addon.Missing {
			return []widget.Button{{ID: fixButton, Symbol: repeatSymbol, Label: text.Workshop.DownloadAgain}}
		}
		return []widget.Button{{ID: fixButton, Symbol: fileSymbol, Label: text.Browser.Install}}
	case addon.FixByRemoval:
		return []widget.Button{{ID: fixButton, Symbol: closeSymbol, Label: text.Interface.Remove}}
	}
	return []widget.Button{{ID: cancelButton, Label: text.Interface.Accept}}
}

func (p *problemsList) choose(button string, position int, _ *listing) response {
	if button != fixButton {
		return response{}
	}
	fix := p.findings[position].Fix
	switch fix.Kind {
	case addon.FixByUpdate:
		return response{operation: p.run.updateOne(p.instance, fix.Key)}
	case addon.FixByInstall:
		order := addon.Order{Instance: p.instance, Addon: fix.Key.Project(), Provider: fix.Key.Provider()}
		return installOrAsk(p.text, p.run, order, fix.File.Type)
	case addon.FixByRemoval:
		return response{operation: p.run.removeFile(p.instance, fix.File)}
	}
	return response{}
}
