package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/i18n"
)

type result struct {
	code   int
	stdout string
	stderr string
}

func run(args ...string) result {
	return runIn(i18n.English, args...)
}

func runIn(language i18n.Language, args ...string) result {
	var stdout, stderr bytes.Buffer
	app := App{
		Version:  "v1.2.3",
		Messages: i18n.MessagesIn(language),
		Stdout:   &stdout,
		Stderr:   &stderr,
	}
	code := app.Run(args)
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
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
		"no arguments":   {nil, "Minecraft instance manager"},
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
