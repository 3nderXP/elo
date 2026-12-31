package cli

import (
	"io"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/i18n"
)

func run(args ...string) result {
	return runIn(i18n.English, args...)
}

func runIn(language i18n.Language, args ...string) result {
	return session{language: language}.run(args...)
}

func TestVersionIsTheSameInEveryForm(t *testing.T) {
	for _, form := range []string{"version", "--version", "-v"} {
		t.Run(form, func(t *testing.T) {
			got := run(form)
			want := result{code: exitOK, stdout: "Elo v1.2.3\n"}
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestVersionRejectsArguments(t *testing.T) {
	got := run("version", "extra")
	if got.code != exitFailure {
		t.Errorf("exit code = %d, want %d", got.code, exitFailure)
	}
	if !strings.HasPrefix(got.stderr, "error: ") {
		t.Errorf("stderr = %q, want an error: prefix", got.stderr)
	}
}

func TestHelpGoesToStdout(t *testing.T) {
	tests := map[string]struct {
		args []string
		want string
	}{
		"help command":   {[]string{"help"}, "Minecraft instance manager"},
		"help flag":      {[]string{"--help"}, "Minecraft instance manager"},
		"short flag":     {[]string{"-h"}, "Minecraft instance manager"},
		"one command":    {[]string{"help", "version"}, "elo version"},
		"command's flag": {[]string{"version", "--help"}, "elo version"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := run(test.args...)
			if got.code != exitOK {
				t.Errorf("exit code = %d, want %d", got.code, exitOK)
			}
			if !strings.Contains(got.stdout, test.want) {
				t.Errorf("stdout = %q, want it to contain %q", got.stdout, test.want)
			}
			if got.stderr != "" {
				t.Errorf("stderr = %q, want it empty", got.stderr)
			}
		})
	}
}

func TestNoArgumentsOpenTheInterfaceOnlyInATerminal(t *testing.T) {
	for _, terminal := range []bool{true, false} {
		app := App{
			Messages: i18n.MessagesIn(i18n.English),
			Console: Console{
				Input:  fakeInput{terminal: true},
				Stdout: Output{Writer: io.Discard, IsTerminal: terminal},
				Stderr: Output{Writer: io.Discard},
			},
		}
		opened := false
		app.OpenInterface = func() error { opened = true; return nil }
		code := app.Run(nil)
		if opened != terminal || (code == exitOK) != terminal {
			t.Errorf("terminal = %v: opened = %v, exit code = %d", terminal, opened, code)
		}
	}
}

func TestInitWithoutAPathOpensTheGuide(t *testing.T) {
	opened := false
	app := App{
		Messages:  i18n.MessagesIn(i18n.English),
		Console:   Console{Input: fakeInput{terminal: true}, Stdout: Output{Writer: io.Discard, IsTerminal: true}, Stderr: Output{Writer: io.Discard}},
		OpenGuide: func() error { opened = true; return nil },
	}
	if code := app.Run([]string{"init"}); code != exitOK || !opened {
		t.Errorf("opened = %v, exit code = %d", opened, code)
	}
}

func TestUnknownCommand(t *testing.T) {
	for _, args := range [][]string{{"nope"}, {"help", "nope"}, {"help", "version", "nope"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			got := run(args...)
			if got.code != exitUnknownCommand {
				t.Errorf("exit code = %d, want %d", got.code, exitUnknownCommand)
			}
			if !strings.Contains(got.stderr, "error: Unknown command: nope") {
				t.Errorf("stderr = %q, want it to name the command", got.stderr)
			}
			if got.stdout != "" {
				t.Errorf("stdout = %q, want it empty", got.stdout)
			}
		})
	}
}

func TestInvalidInputIsExplained(t *testing.T) {
	tests := map[string]struct {
		args []string
		want string
	}{
		"argument":     {[]string{"version", "extra"}, "error: Unexpected argument: extra\n"},
		"long flag":    {[]string{"--nope"}, "error: Unknown flag: --nope\n"},
		"short flag":   {[]string{"-x"}, "error: Unknown flag: -x\n"},
		"flag syntax":  {[]string{"--=x"}, "error: Invalid flag syntax: --=x\n"},
		"flag's value": {[]string{"--help=maybe"}, "error: Invalid value for --help: maybe\n"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := run(test.args...)
			want := result{code: exitFailure, stderr: test.want}
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestLanguageChangesTheTextButNotTheExitCode(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"version", "--help"}, {"nope"}, {"version", "extra"}, {"--nope"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			english := runIn(i18n.English, args...)
			portuguese := runIn(i18n.BrazilianPortuguese, args...)
			if english.code != portuguese.code {
				t.Errorf("exit codes differ: %d and %d", english.code, portuguese.code)
			}
			if english.stdout+english.stderr == portuguese.stdout+portuguese.stderr {
				t.Error("the text is the same in both languages")
			}
		})
	}
}
