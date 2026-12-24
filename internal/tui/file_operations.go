package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const browseButton = "browse"

// FilePicker opens the file window of the system and reads paths that people type.
type FilePicker interface {
	IsAvailable() bool
	// The path is empty when the person gives up.
	ChooseFile(ctx context.Context, title string, extensions ...string) (path string, err error)
	ChooseFolder(ctx context.Context, title string) (path string, err error)
	Typed(text string) (path string)
}

func (o operations) typedPath(text string) string { return o.core.Files.Typed(text) }

// fileSearch fills a field with the answer of the file window of the system.
type fileSearch struct {
	field  *textField
	button widget.Button
	choose func(context.Context) (string, error)
	run    operations
	isOpen bool
}

type fileChosen struct {
	search  *fileSearch
	path    string
	problem string
}

func (o operations) searchFile(field *textField, title string, extensions ...string) *fileSearch {
	return o.searchPath(field, func(ctx context.Context) (string, error) {
		return o.core.Files.ChooseFile(ctx, title, extensions...)
	})
}

func (o operations) searchFolder(field *textField, title string) *fileSearch {
	return o.searchPath(field, func(ctx context.Context) (string, error) { return o.core.Files.ChooseFolder(ctx, title) })
}

// searchPath returns nil where the system has no file window.
func (o operations) searchPath(field *textField, choose func(context.Context) (string, error)) *fileSearch {
	if !o.core.Files.IsAvailable() {
		return nil
	}
	button := widget.Button{ID: browseButton, Symbol: folderSymbol, Label: o.text.Interface.Browse}
	return &fileSearch{field: field, button: button, choose: choose, run: o}
}

// start does nothing while the window of the last time is still open.
func (s *fileSearch) start() tea.Cmd {
	if s.isOpen {
		return nil
	}
	s.isOpen = true
	return func() tea.Msg {
		path, err := s.choose(context.Background())
		if err != nil {
			return fileChosen{search: s, problem: explain.Error(err, s.run.text)}
		}
		return fileChosen{search: s, path: path}
	}
}

// receive tells whether there is a new path in the field.
func (s *fileSearch) receive(answer fileChosen) bool {
	s.isOpen = false
	if answer.path == "" {
		return false
	}
	s.field.fill(answer.path)
	return true
}
