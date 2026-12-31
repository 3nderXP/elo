package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/i18n"
)

func inTerminal(width int, hasColor bool) (Output, *bytes.Buffer) {
	var written bytes.Buffer
	return Output{Writer: &written, IsTerminal: true, HasColor: hasColor, Width: width}, &written
}

// Scripts depend on each of these, and a change of one raises the version.
func TestProgramsReadTheSameAsAlways(t *testing.T) {
	s := newSession(t)
	s.mustRun(t, "instances", "create", "alpha", "--version", "1.21.1", "--loader", "fabric")
	for _, test := range []struct{ command, want string }{
		{"instances list", "NAME                     VERSION      LOADER       STATUS\n" +
			"alpha                    1.21.1       fabric       -\n"},
		{"addons provider list", "AVAILABLE PROVIDERS\nmodrinth\npacks (only modpacks)\n"},
		{"instances create beta", "info: Instance 'beta' created.\n"},
		{"instances reset", "info: No instance is active.\n"},
		{"addons history alpha", "info: There is nothing to undo.\n"},
		{"instances list --help", "List every instance with its version, loader, and active status.\n\n" +
			"Usage:\n  elo instances list [flags]\n\nGlobal flags:\n  -h, --help   Show help\n"},
	} {
		if got := s.run(strings.Fields(test.command)...); got.stdout != test.want {
			t.Errorf("%s got %q, want %q", test.command, got.stdout, test.want)
		}
	}
}

func TestMessagesBeginWithAMark(t *testing.T) {
	output, written := inTerminal(80, false)
	output.say(done, "info:", "Instance 'alpha' created.")
	output.say(notice, "info:", "'elo addons check alpha' explains them.")
	output.say(warning, "warning:", "Something would stop working:\n  first\n\nAnd this.")
	output.hang("Turn off mods/own.jar.")
	want := "[+] Instance [alpha] created.\n" +
		"[*] 'elo addons check alpha' explains them.\n" +
		"[!] Something would stop working:\n    └ first\n\n    And this.\n" +
		"    └ Turn off mods/own.jar.\n"
	if written.String() != want {
		t.Errorf("got %q, want %q", written, want)
	}
}

func TestOnlyNamesGoInBrackets(t *testing.T) {
	output, _ := inTerminal(80, false)
	for text, want := range map[string]string{
		"Links do not match Elo's records, and the user's files stay.": "Links do not match Elo's records, and the user's files stay.",
		"Remove 'Reese's Options' ('mod')?":                            "Remove [Reese's Options] ([mod])?",
		"'/home/o'brien/a b' is gone.":                                 "[/home/o'brien/a b] is gone.",
		"Run 'elo --help'.":                                            "Run 'elo --help'.",
	} {
		if got := output.highlight(text); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestQuestionsWaitOnTheSameLine(t *testing.T) {
	output, written := inTerminal(80, false)
	console := Console{Input: fakeInput{Reader: strings.NewReader("2\ny\n"), terminal: true}, Stderr: output}
	chosen, err := console.choose("Which one?", []string{"first", "second"}, "Number:")
	if err != nil || chosen != 1 {
		t.Errorf("chose %d, %v", chosen, err)
	}
	if accepted, err := console.ask("Remove 'alpha'?", i18n.MessagesIn(i18n.English).Confirmation); err != nil || !accepted {
		t.Errorf("accepted = %t, %v", accepted, err)
	}
	if want := "[?] Which one?\n    [1] first\n    [2] second\n[?] Number: [?] Remove [alpha]? [y/N] "; written.String() != want {
		t.Errorf("got %q, want %q", written, want)
	}
}

func TestTablesFitInTheWindow(t *testing.T) {
	shown := table{hasRule: true, columns: []column{{"NAME", 36}, {"STATE", 20}}}
	shown.add(plain("a-very-long-name-of-an-addon.jar"), tag("installed", good))
	shown.add(plain("ação"), tag(nothing, good))

	wide, written := inTerminal(200, false)
	wide.show(shown)
	want := "  NAME                              STATE\n" +
		"  ────────────────────────────────  ───────────\n" +
		"  a-very-long-name-of-an-addon.jar  [installed]\n" +
		"  ação                              -\n"
	if written.String() != want {
		t.Errorf("got\n%s\nwant\n%s", written, want)
	}

	for _, window := range []int{40, 30, 0} {
		narrow, written := inTerminal(window, true)
		narrow.show(shown)
		for line := range strings.Lines(written.String()) {
			if width := ansi.StringWidth(strings.TrimRight(line, "\n")); window > 0 && width > window {
				t.Errorf("%q has %d columns in a window of %d", line, width, window)
			}
		}
	}
}

func TestColorsAreOnlyColors(t *testing.T) {
	draw := func(hasColor bool) string {
		output, written := inTerminal(60, hasColor)
		output.say(failure, "error:", "Instance 'alpha' not found.")
		output.fact("Active instance: alpha")
		output.detail([][2]string{{"Pack", "Adventure (2.0)"}, {"Instance", "alpha"}})
		output.choice(true, "Kitty")
		output.block("What will be copied:\n  mods  4 B\nAdded: 2\nIt has your worlds.")
		output.advance(41, "Copying (41%): a-folder-with-a-name-that-does-not-fit")
		return written.String()
	}
	withColor, without := draw(true), draw(false)
	if !strings.Contains(withColor, "\x1b[31m[x]") {
		t.Errorf("got %q", withColor)
	}
	want := "[x] Instance [alpha] not found.\n─[ Active instance ]─[ alpha ]\n" +
		"  [Pack]     Adventure (2.0)\n  [Instance] alpha\n  [*] Kitty\n" +
		"─[ What will be copied ]\n  mods  4 B\n─[ Added ]─[ 2 ]\n[*] It has your worlds.\n" +
		clearLine + "[########------------] Copying (41%): a-folder-with-a-name…"
	if without != want {
		t.Errorf("got %q, want %q", without, want)
	}
	if ansi.Strip(withColor) != ansi.Strip(without) {
		t.Errorf("the colors change the text: %q", ansi.Strip(withColor))
	}
}

func TestHelpKeepsItsWordsInATerminal(t *testing.T) {
	help := func(isTerminal bool) string {
		var written bytes.Buffer
		app := App{Messages: i18n.MessagesIn(i18n.English), Console: Console{
			Input: fakeInput{}, Stdout: Output{Writer: &written, IsTerminal: isTerminal}, Stderr: Output{Writer: &written},
		}}
		if code := app.Run([]string{"instances", "create", "--help"}); code != exitOK {
			t.Fatalf("exit code = %d", code)
		}
		return written.String()
	}
	drawn := strings.NewReplacer("─[ ", "", " ]", ":").Replace(help(true))
	if usual := help(false); drawn != usual {
		t.Errorf("got\n%s\nwant\n%s", drawn, usual)
	}
	if !strings.Contains(help(true), "─[ Usage ]\n  elo instances create <name> [flags]\n") {
		t.Errorf("got\n%s", help(true))
	}
}
