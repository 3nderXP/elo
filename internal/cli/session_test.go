package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/storage"
)

type result struct {
	code   int
	stdout string
	stderr string
}

type fakeInput struct {
	*strings.Reader
	terminal bool
}

func (f fakeInput) IsTerminal() bool { return f.terminal }

// session is a user running commands. An empty answer means there is no terminal.
type session struct {
	language i18n.Language
	home     storage.Home
	answer   string
	provider fakeProvider
	gifts    gift.Shelf
	computer computer
	loaders  loader.Publisher
}

func newSession(t *testing.T) session {
	t.Helper()
	s := session{language: i18n.English, home: storage.Home(filepath.Join(t.TempDir(), "elo"))}
	s.mustRun(t, "init", "--minecraft-path", t.TempDir())
	return s
}

func (s session) run(args ...string) result {
	var stdout, stderr bytes.Buffer
	app := App{
		Version:   "v1.2.3",
		Messages:  i18n.MessagesIn(s.language),
		Home:      s.home,
		Now:       time.Now,
		Files:     platform.Files{},
		Providers: addon.Providers{"modrinth": s.provider, "packs": packProvider{}},
		Publisher: fakePublisher{},
		Launchers: s.launchers(),
		Loaders:   loader.NewManager(s.home, s.publishers(), platform.Files{}, time.Now),
		Gifts:     gift.NewManager(s.home, s.gifts, func([]byte) (string, error) { return "Desert", nil }),
		Console: Console{
			Input:  fakeInput{Reader: strings.NewReader(s.answer), terminal: s.answer != ""},
			Stdout: Output{Writer: &stdout},
			Stderr: Output{Writer: &stderr},
		},
	}
	code := app.Run(args)
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func (s session) mustRun(t *testing.T, args ...string) string {
	t.Helper()
	got := s.run(args...)
	if got.code != exitOK {
		t.Fatalf("%v failed: %+v", args, got)
	}
	return got.stdout
}
