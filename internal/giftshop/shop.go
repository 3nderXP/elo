// Package giftshop draws the codes of the gifts, remembers who has each one, and publishes them.
// It is for the author of Elo, and is not part of the installed program.
package giftshop

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/storage"
	"github.com/3nderXP/elo/internal/tui/theme"
)

const (
	listFile     = "gifts.toml"
	themesFolder = "themes"
	extension    = ".toml"

	explanation = "Gifts of Elo. Only a secret code opens each one.\n"
)

// Given is a code that somebody has.
type Given struct {
	Theme string    `toml:"theme"`
	Owner string    `toml:"owner"`
	Code  gift.Code `toml:"code"`
	Day   string    `toml:"day"`
}

type list struct {
	Gifts []Given `toml:"gift"`
}

// Shop works on a private repository, which has the themes and the list of codes.
type Shop struct {
	folder string
	public Branch
	now    func() time.Time
}

// Branch is where anybody can download the wrapped gifts.
type Branch struct{ Repository, Name string }

func New(folder string, public Branch, now func() time.Time) Shop {
	return Shop{folder: folder, public: public, now: now}
}

// NotGivenError means that nobody has a code.
type NotGivenError struct{ Code gift.Code }

func (e NotGivenError) Error() string { return "nobody has the code " + e.Code.String() }

// Theme refuses one that Elo would not draw well, before anybody gets it.
func (s Shop) Theme(name string) (theme.Theme, error) {
	content, err := s.contentOf(name)
	if err != nil {
		return theme.Theme{}, err
	}
	read, err := theme.Read(content)
	if err != nil {
		return theme.Theme{}, fmt.Errorf("the theme %s:\n%w", name, err)
	}
	if problems := read.Palette.Unreadable(); len(problems) > 0 {
		return theme.Theme{}, fmt.Errorf("the theme %s is hard to read:\n%s", name, strings.Join(problems, "\n"))
	}
	_, err = gift.Open(content, func([]byte) (string, error) { return read.Name, nil })
	return read, err
}

func (s Shop) contentOf(name string) ([]byte, error) {
	if name != filepath.Base(name) {
		return nil, fmt.Errorf("%q is not the name of a theme", name)
	}
	return os.ReadFile(filepath.Join(s.folder, themesFolder, name+extension))
}

// List has the oldest first.
func (s Shop) List() ([]Given, error) {
	var saved list
	_, err := toml.DecodeFile(filepath.Join(s.folder, listFile), &saved)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return saved.Gifts, err
}

// Give returns the code of a person for a theme. Who already has one keeps it.
func (s Shop) Give(ctx context.Context, name, owner string) (gift.Code, error) {
	if _, err := s.Theme(name); err != nil {
		return "", err
	}
	given, err := s.List()
	if err != nil {
		return "", err
	}
	isSame := func(other Given) bool { return other.Theme == name && strings.EqualFold(other.Owner, owner) }
	if at := slices.IndexFunc(given, isSame); at >= 0 {
		return given[at].Code, s.publish(ctx, given)
	}
	created := Given{Theme: name, Owner: owner, Code: gift.DrawCode(), Day: s.now().Format(time.DateOnly)}
	return created.Code, s.save(ctx, append(given, created))
}

// Cancel takes the gift of a code away from the internet. Who already opened it keeps it.
func (s Shop) Cancel(ctx context.Context, typed string) (Given, error) {
	code, err := gift.ParseCode(typed)
	if err != nil {
		return Given{}, err
	}
	given, err := s.List()
	if err != nil {
		return Given{}, err
	}
	at := slices.IndexFunc(given, func(other Given) bool { return other.Code == code })
	if at < 0 {
		return Given{}, NotGivenError{Code: code}
	}
	cancelled := given[at]
	return cancelled, s.save(ctx, slices.Delete(given, at, at+1))
}

// Publish sends every gift again, for when a theme changed.
func (s Shop) Publish(ctx context.Context) error {
	given, err := s.List()
	if err != nil {
		return err
	}
	return s.publish(ctx, given)
}

func (s Shop) save(ctx context.Context, given []Given) error {
	var content bytes.Buffer
	if err := toml.NewEncoder(&content).Encode(list{Gifts: given}); err != nil {
		return err
	}
	if err := storage.WriteFile(filepath.Join(s.folder, listFile), content.Bytes()); err != nil {
		return err
	}
	return s.publish(ctx, given)
}

// publish keeps the private repository first, because a code that is not written down is lost.
func (s Shop) publish(ctx context.Context, given []Given) error {
	if err := s.keep(ctx); err != nil {
		return err
	}
	wrapped, err := os.MkdirTemp("", "elo-gifts-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(wrapped)
	if err := s.wrap(wrapped, given); err != nil {
		return err
	}
	return s.send(ctx, wrapped)
}

func (s Shop) keep(ctx context.Context) error {
	changes, err := git(ctx, s.folder, "status", "--porcelain")
	if err != nil {
		return err
	}
	if changes == "" {
		return nil
	}
	return steps(ctx, s.folder, []string{"add", "--all"}, []string{"commit", "--quiet", "--message", "Update the gifts"}, []string{"push", "--quiet"})
}

func (s Shop) wrap(folder string, given []Given) error {
	if err := os.WriteFile(filepath.Join(folder, "README.md"), []byte(explanation), 0o644); err != nil {
		return err
	}
	for _, one := range given {
		if _, err := s.Theme(one.Theme); err != nil {
			return err
		}
		content, err := s.contentOf(one.Theme)
		if err != nil {
			return err
		}
		name, wrapped, err := gift.Wrap(one.Code, content)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(folder, name), wrapped, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// send replaces the whole branch with a single commit, so a cancelled gift does not stay in its
// history. The commit has no personal name or email, because the branch is public.
func (s Shop) send(ctx context.Context, folder string) error {
	return steps(ctx, folder,
		[]string{"init", "--quiet", "--initial-branch", s.public.Name},
		[]string{"-c", "core.autocrlf=false", "add", "--all"},
		[]string{
			"-c", "user.name=Elo", "-c", "user.email=gifts@elo.invalid", "-c", "commit.gpgSign=false",
			"commit", "--quiet", "--message", "Publish the gifts",
		},
		[]string{"push", "--quiet", "--force", s.public.Repository, s.public.Name},
	)
}
