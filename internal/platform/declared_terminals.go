package platform

import (
	"bufio"
	"bytes"
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/update"
)

// withoutPrograms are terminals that slide from the edge of the screen, and are not made
// to open a program.
var withoutPrograms = []string{"guake", "tilda", "yakuake"}

// flatpakTerminals are known terminals whose command there is the name of the application.
var flatpakTerminals = map[string]string{"org.wezfurlong.wezterm": "wezterm"}

// modesByArgument has what a terminal can declare that goes before a program. Without the
// declaration, the custom is -e.
var modesByArgument = map[string]update.LaunchMode{
	"":   update.AfterE,
	"-e": update.AfterE,
	"-x": update.AfterX,
	"--": update.AfterDashes,
}

// declaredTerminals are the applications of the menu that say they are terminals, without
// the ones that Elo knows. The argument before a program follows
// https://github.com/Vladimir-csp/xdg-terminal-exec
func (d Desktop) declaredTerminals() []update.Terminal {
	if d.system != "linux" {
		return nil
	}
	var declared []update.Terminal
	for _, folder := range d.dataFolders() {
		entries, _ := filepath.Glob(filepath.Join(folder, "applications", "*.desktop"))
		for _, entry := range entries {
			terminal, isTerminal := d.readTerminal(entry)
			isRepeated := slices.ContainsFunc(declared, func(other update.Terminal) bool { return other.Command == terminal.Command })
			if isTerminal && !isRepeated {
				declared = append(declared, terminal)
			}
		}
	}
	return declared
}

func (d Desktop) dataFolders() []string {
	shared := cmp.Or(d.getenv("XDG_DATA_DIRS"), "/usr/local/share:/usr/share")
	return append([]string{d.data()}, filepath.SplitList(shared)...)
}

func (d Desktop) readTerminal(path string) (terminal update.Terminal, isTerminal bool) {
	content, err := os.ReadFile(path)
	if err != nil {
		return update.Terminal{}, false
	}
	entry := parseEntry(content)
	isListed := entry["NoDisplay"] != "true" && entry["Hidden"] != "true"
	if !isListed || !slices.Contains(strings.Split(entry["Categories"], ";"), "TerminalEmulator") {
		return update.Terminal{}, false
	}
	argument := cmp.Or(entry["X-TerminalArgExec"], entry["X-ExecArg"])
	mode, isUnderstood := modesByArgument[argument]
	command, exists := d.commandOf(path, entry["Exec"])
	if known, isKnown := d.knownAs(flatpakTerminals[filepath.Base(command)]); exists && isKnown {
		known.Command = command
		return known, true
	}
	if !isUnderstood || !exists || d.isLeftOut(filepath.Base(command)) {
		return update.Terminal{}, false
	}
	return update.Terminal{
		ID: update.CustomTerminal, Label: cmp.Or(entry["Name"], filepath.Base(command)),
		Command: command, Mode: mode, IsGuess: argument == "",
	}, true
}

func (d Desktop) isLeftOut(name string) bool {
	_, isKnown := d.knownAs(name)
	return isKnown || slices.Contains(withoutPrograms, name)
}

// commandOf finds the program of an entry. Flatpak has one for each application, beside the
// entries that it shares. Older versions of Snap put env and variables before the program.
func (d Desktop) commandOf(entry, line string) (command string, exists bool) {
	fields := strings.Fields(line)
	if len(fields) > 0 && filepath.Base(fields[0]) == "env" {
		isVariable := func(field string) bool { return strings.Contains(field, "=") }
		fields = slices.DeleteFunc(fields[1:], isVariable)
	}
	if len(fields) == 0 {
		return "", false
	}
	program := strings.Trim(fields[0], `"`)
	if filepath.Base(program) != "flatpak" {
		return d.locate(program)
	}
	application := strings.TrimSuffix(filepath.Base(entry), ".desktop")
	return d.locate(filepath.Join(filepath.Dir(entry), "..", "..", "bin", application))
}

// parseEntry reads the main section, because the others are actions of the same application.
func parseEntry(content []byte) map[string]string {
	entry := map[string]string{}
	isMain := false
	lines := bufio.NewScanner(bytes.NewReader(content))
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if strings.HasPrefix(line, "[") {
			isMain = line == "[Desktop Entry]"
			continue
		}
		if key, value, found := strings.Cut(line, "="); isMain && found {
			entry[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return entry
}
