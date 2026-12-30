package explain

import (
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/lineup"
	"github.com/3nderXP/elo/internal/manifest"
)

// Problem says who has it, and what is wrong.
func Problem(problem lineup.Problem, text i18n.ProblemMessages) string {
	name, accepts := problem.Member.Name, versions(problem.Accepts, text)
	switch problem.Kind {
	case lineup.Damaged:
		return text.Damaged(name)
	case lineup.WrongLoader:
		return text.WrongLoader(name)
	case lineup.WrongGame:
		return text.WrongGame(name, accepts)
	case lineup.Missing:
		return text.Missing(name, problem.Mod, accepts)
	case lineup.WrongVersion:
		return text.WrongVersion(name, otherName(problem), accepts, problem.Found)
	case lineup.Incompatible:
		return text.Incompatible(name, otherName(problem), problem.Found)
	case lineup.Repeated:
		return text.Repeated(name, fileOf(problem.Other), fileOf(problem.Member))
	}
	return ""
}

func Problems(problems []lineup.Problem, text i18n.ProblemMessages) []string {
	texts := make([]string, len(problems))
	for i, problem := range problems {
		texts[i] = Problem(problem, text)
	}
	return texts
}

func otherName(problem lineup.Problem) string {
	if problem.Other.Name == "" {
		return problem.Mod
	}
	return problem.Other.Name
}

// fileOf prefers the file, because repeated mods have the same name.
func fileOf(member lineup.Member) string {
	if file, err := addon.ParseFile(member.ID); err == nil {
		return file.Name
	}
	return member.Name
}

// versions uses words when there is only one range, and the notation of the mod for more.
func versions(accepts manifest.Range, text i18n.ProblemMessages) string {
	if accepts.IsAny() {
		return ""
	}
	limits, isSimple := accepts.Limits()
	if !isSimple {
		return accepts.String()
	}
	parts := make([]string, len(limits))
	for i, limit := range limits {
		parts[i] = inWords(limit, text)
	}
	return strings.Join(parts, text.And)
}

func inWords(limit manifest.Limit, text i18n.ProblemMessages) string {
	words, hasWords := map[string]func(string) string{
		">=": text.OrNewer, ">": text.NewerThan, "<=": text.OrOlder, "<": text.OlderThan,
	}[limit.Operator]
	if !hasWords {
		return limit.Version
	}
	return words(limit.Version)
}

// Finding explains a problem of an instance, whether it is of a file or between mods.
func Finding(finding addon.Finding, text i18n.ProblemMessages) string {
	switch finding.State {
	case addon.Missing:
		return text.FileMissing(finding.Member.Name)
	case addon.Modified:
		return text.FileModified(finding.Member.Name)
	}
	if finding.Fix.Kind == addon.FixByTurningOn {
		return text.IsOff(finding.Member.Name, finding.Fix.Name, versions(finding.Accepts, text))
	}
	return Problem(finding.Problem, text)
}

// FindingInShort has only a few words, for a table.
func FindingInShort(finding addon.Finding, messages i18n.Messages) string {
	if finding.State != "" {
		return AddonState(finding.State, messages.Addons)
	}
	text := messages.Problems.InShort
	return map[lineup.Kind]string{
		lineup.Damaged:      text.Damaged,
		lineup.WrongLoader:  text.WrongLoader,
		lineup.WrongGame:    text.WrongGame,
		lineup.Missing:      text.Missing,
		lineup.WrongVersion: text.WrongVersion,
		lineup.Incompatible: text.Incompatible,
		lineup.Repeated:     text.Repeated,
	}[finding.Kind]
}

// Fix is empty when there is no known way.
func Fix(finding addon.Finding, text i18n.ProblemMessages) string {
	fix := finding.Fix
	switch fix.Kind {
	case addon.FixByUpdate:
		return text.Update(fix.Name)
	case addon.FixByInstall:
		if finding.State == addon.Missing {
			return text.Restore(fix.Name)
		}
		return text.Install(fix.Name)
	case addon.FixByTurningOn:
		return text.TurnOn(fix.Name)
	case addon.AlreadyNewest:
		return text.Newest(fix.Name)
	}
	return ""
}

// WaysOut has everything that ends a problem, the best first.
func WaysOut(finding addon.Finding, text i18n.ProblemMessages) []string {
	fix, culprit := Fix(finding, text), finding.Culprit
	canBeFixed := fix != "" && finding.Fix.Kind != addon.AlreadyNewest
	switch {
	case !finding.CanTurnOff() && canBeFixed:
		return []string{fix, text.OrRemove(culprit.Name)}
	case !finding.CanTurnOff():
		return []string{text.Remove(culprit.Name)}
	case canBeFixed:
		return []string{fix, text.OrTurnOffOrRemove(culprit.File.String())}
	case fix != "":
		return []string{fix, text.TurnOffOrRemove(culprit.File.String())}
	}
	return []string{text.TurnOffOrRemove(culprit.File.String())}
}
