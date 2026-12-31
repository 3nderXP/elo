//go:build unix

package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/storage"
	"github.com/3nderXP/elo/internal/update"
)

const newVersionLine = "[*] Elo v2.0.0 is out. To install it, run: elo update\n"

type newestRelease struct {
	update.Releases
	version string
}

func (r newestRelease) Latest(context.Context, string) (string, error) { return r.version, nil }

// installedUser runs the commands of an installed program in a terminal.
type installedUser struct {
	program  string
	home     storage.Home
	releases update.Releases
	desktop  update.Desktop
	// answer is empty without a terminal to answer in.
	answer  string
	isPiped bool
	now     time.Time
	// left has the commands that were left running.
	left []string
	// opened has the last terminal that took the place of the program.
	opened update.Terminal
}

func newInstalledUser(t *testing.T) *installedUser {
	t.Helper()
	root := t.TempDir()
	release := filepath.Join(root, "releases", "20260101000000-1")
	program := filepath.Join(release, update.ProgramName)
	manifest := "REPOSITORY=3nderXP/elo\nBIN_DIR=" + filepath.Join(root, "bin") + "\nCURRENT_VERSION=v1.0.0\n"
	if err := errors.Join(
		os.MkdirAll(release, 0o755),
		os.WriteFile(program, nil, 0o755),
		os.Symlink(update.ProgramName, filepath.Join(release, "elo.sh")),
		os.WriteFile(filepath.Join(root, "install.conf"), []byte(manifest), 0o600),
		os.Symlink(release, filepath.Join(root, "current")),
	); err != nil {
		t.Fatal(err)
	}
	return &installedUser{program: program, now: time.Date(2026, 12, 25, 17, 22, 0, 0, time.UTC)}
}

func (u *installedUser) run(args ...string) result {
	var stdout, stderr bytes.Buffer
	code := App{
		Version:  "v1.0.0",
		Messages: i18n.MessagesIn(i18n.English),
		Home:     u.home,
		Now:      func() time.Time { return u.now },
		Console: Console{
			Input:  fakeInput{Reader: strings.NewReader(u.answer), terminal: u.answer != ""},
			Stdout: Output{Writer: &stdout, IsTerminal: !u.isPiped}, Stderr: Output{Writer: &stderr, IsTerminal: !u.isPiped},
		},
		Program: Program{
			Executable: func() (string, error) { return u.program, nil },
			Releases:   u.releases,
			Desktop:    u.desktop,
			OpenIn: func(terminal update.Terminal, _ string) error {
				u.opened = terminal
				return nil
			},
			Leave: func(_ string, arguments ...string) error {
				u.left = append(u.left, arguments...)
				return nil
			},
		},
	}.Run(args)
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

// learn makes the last answer the version, as an earlier look did.
func (u *installedUser) learn(t *testing.T, version string) {
	t.Helper()
	installed, err := update.Locate(u.program)
	if err != nil {
		t.Fatal(err)
	}
	updater := update.Updater{Installation: installed, Releases: newestRelease{version: version}}
	if err := updater.Look(t.Context(), u.now); err != nil {
		t.Fatal(err)
	}
}

func TestCommandsEndWithTheNewVersion(t *testing.T) {
	u := newInstalledUser(t)
	u.learn(t, "v2.0.0")
	if got, want := u.run("version"), (result{stdout: "Elo v1.0.0\n", stderr: newVersionLine}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	failed := u.run("version", "extra")
	if want := "[x] Unexpected argument: extra\n" + newVersionLine; failed.stderr != want || failed.code != exitFailure {
		t.Errorf("got %+v, want %q", failed, want)
	}
}

// A command asks nothing by itself, or it would wait for the network.
func TestCommandsLeaveTheSearchRunning(t *testing.T) {
	u := newInstalledUser(t)
	u.learn(t, "v1.0.0")
	u.releases = newestRelease{version: "v2.0.0"}
	u.run("version")
	if len(u.left) != 0 {
		t.Errorf("left %v right after an answer", u.left)
	}
	u.now = u.now.Add(2 * time.Hour)
	if got := u.run("version"); got.stderr != "" || !slices.Equal(u.left, []string{"look"}) {
		t.Errorf("got %+v and left %v", got, u.left)
	}
	if got := u.run(u.left...); got != (result{}) {
		t.Errorf("the search showed %+v", got)
	}
	if got := u.run("version"); got.stderr != newVersionLine || len(u.left) != 1 {
		t.Errorf("got %+v and left %v", got, u.left)
	}
}

func TestNewVersionIsNotToldTo(t *testing.T) {
	tests := map[string]struct {
		args    []string
		isPiped bool
		latest  string
	}{
		"a script":              {args: []string{"version"}, isPiped: true, latest: "v2.0.0"},
		"who has the newest":    {args: []string{"version"}, latest: "v1.0.0"},
		"who is updating":       {args: []string{"update", "--help"}, latest: "v2.0.0"},
		"who is uninstalling":   {args: []string{"uninstall", "--help"}, latest: "v2.0.0"},
		"the hidden commands":   {args: []string{"launch", "--help"}, latest: "v2.0.0"},
		"who asks for the help": {args: []string{"--help"}, latest: "v2.0.0"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			u := newInstalledUser(t)
			u.learn(t, test.latest)
			u.isPiped = test.isPiped
			u.now = u.now.Add(2 * time.Hour)
			if got := u.run(test.args...); got.code != exitOK || got.stderr != "" {
				t.Errorf("got %+v", got)
			}
			if name != "who has the newest" && len(u.left) != 0 {
				t.Errorf("left %v", u.left)
			}
		})
	}
}

// Who left the test versions keeps one that is newer than the stable one.
func TestUpdateWithoutAnythingNewerNamesTheVersionInUse(t *testing.T) {
	u := newInstalledUser(t)
	u.releases = newestRelease{version: "v0.9.0"}
	if got, want := u.run("update"), (result{stdout: "[+] Elo v1.0.0 is already the newest version.\n"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestNewVersionIsToldAfterUpdatingAddons(t *testing.T) {
	u := newInstalledUser(t)
	u.learn(t, "v2.0.0")
	if got := u.run("addons", "update", "--help"); got.stderr != newVersionLine {
		t.Errorf("got %q", got.stderr)
	}
}
