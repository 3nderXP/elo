// Package gift opens what only a secret code opens. A gift is data, and never runs anything.
package gift

import (
	"context"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

const (
	extension = ".toml"

	knownFormat = 1
	themeKind   = "theme"
)

// Shelf is where the wrapped gifts are. Anybody can read it.
type Shelf interface {
	// Take fails with UnknownCodeError when nothing has the name.
	Take(ctx context.Context, name string) ([]byte, error)
}

// Reader refuses a content that Elo cannot use, and returns the name that people see.
type Reader func(content []byte) (name string, err error)

// Gift is something that the user unlocked.
type Gift struct {
	Name    string
	Content []byte
}

type Manager struct {
	home  storage.Home
	shelf Shelf
	read  Reader
}

func NewManager(home storage.Home, shelf Shelf, read Reader) Manager {
	return Manager{home: home, shelf: shelf, read: read}
}

// Unlock keeps the gift on the disk, so it needs the internet only once. The same code gets
// the newest content again.
func (m Manager) Unlock(ctx context.Context, typed string) (Gift, error) {
	code, err := ParseCode(typed)
	if err != nil {
		return Gift{}, err
	}
	if _, err := settings.Load(m.home); err != nil {
		return Gift{}, err
	}
	name, content, err := Take(ctx, m.shelf, code)
	if err != nil {
		return Gift{}, err
	}
	opened, err := Open(content, m.read)
	if err != nil {
		return Gift{}, err
	}
	return opened, m.keep(name, content)
}

// Take downloads the gift of a code and unwraps it.
func Take(ctx context.Context, shelf Shelf, code Code) (name string, content []byte, err error) {
	paper, err := code.wrapping()
	if err != nil {
		return "", nil, err
	}
	wrapped, err := shelf.Take(ctx, paper.name)
	if err != nil {
		return "", nil, err
	}
	content, err = paper.open(wrapped)
	return paper.name, content, err
}

// Open checks a content that is no longer wrapped.
func Open(content []byte, read Reader) (Gift, error) {
	var header struct {
		Format int
		Kind   string
	}
	if err := toml.Unmarshal(content, &header); err != nil {
		return Gift{}, DamagedError{Cause: err}
	}
	if header.Format != knownFormat || header.Kind != themeKind {
		return Gift{}, NewerError{}
	}
	name, err := read(content)
	if err != nil {
		return Gift{}, DamagedError{Cause: err}
	}
	return Gift{Name: name, Content: content}, nil
}

func (m Manager) keep(name string, content []byte) error {
	if err := os.MkdirAll(m.home.GiftsDirectory(), 0o755); err != nil {
		return err
	}
	return storage.WriteFile(filepath.Join(m.home.GiftsDirectory(), name+extension), content)
}

// Unlocked returns the gifts that the user has. One that cannot be read is left out, because
// it is not worth stopping the program.
func (m Manager) Unlocked() []Gift {
	files, _ := filepath.Glob(filepath.Join(m.home.GiftsDirectory(), "*"+extension))
	var gifts []Gift
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		if opened, err := Open(content, m.read); err == nil {
			gifts = append(gifts, opened)
		}
	}
	return gifts
}
