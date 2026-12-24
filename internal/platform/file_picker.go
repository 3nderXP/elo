package platform

import (
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// FilePicker opens the file window of the system and reads paths that people type.
type FilePicker struct {
	system   string
	getenv   func(string) string
	lookPath func(string) (string, error)
}

func NewFilePicker() FilePicker {
	return FilePicker{system: runtime.GOOS, getenv: os.Getenv, lookPath: exec.LookPath}
}

func (p FilePicker) IsAvailable() bool {
	_, found := p.dialog()
	return found
}

// ChooseFile returns an empty path when the person gives up. Extensions have no dot.
func (p FilePicker) ChooseFile(ctx context.Context, title string, extensions ...string) (string, error) {
	return p.choose(ctx, fileQuestion{title: title, extensions: extensions})
}

// ChooseFolder returns an empty path when the person gives up.
func (p FilePicker) ChooseFolder(ctx context.Context, title string) (string, error) {
	return p.choose(ctx, fileQuestion{title: title, isFolder: true})
}

func (p FilePicker) choose(ctx context.Context, asked fileQuestion) (string, error) {
	dialog, found := p.dialog()
	if !found {
		return "", errors.ErrUnsupported
	}
	asked.start = p.home()
	command := exec.CommandContext(ctx, dialog.program, dialog.arguments(asked)...)
	command.Env = append(os.Environ(), asked.environment()...)
	output, err := command.Output()
	const gaveUp = 1
	if failure, exited := errors.AsType[*exec.ExitError](err); exited && failure.ExitCode() == gaveUp {
		return "", nil
	}
	return strings.TrimRight(string(output), "\r\n"), err
}

func (p FilePicker) home() string {
	if p.system == "windows" {
		return p.getenv("USERPROFILE")
	}
	return p.getenv("HOME")
}

// dialog finds the program that shows the window. There is none without a screen, such
// as in a remote session.
func (p FilePicker) dialog() (fileDialog, bool) {
	switch p.system {
	case "windows":
		return p.firstOf(powershell)
	case "darwin":
		if p.getenv("SSH_CONNECTION") != "" {
			return fileDialog{}, false
		}
		return p.firstOf(osascript)
	}
	if p.getenv("DISPLAY") == "" && p.getenv("WAYLAND_DISPLAY") == "" {
		return fileDialog{}, false
	}
	if strings.Contains(p.getenv("XDG_CURRENT_DESKTOP"), "KDE") {
		return p.firstOf(kdialog, zenity)
	}
	return p.firstOf(zenity, kdialog)
}

func (p FilePicker) firstOf(dialogs ...fileDialog) (fileDialog, bool) {
	for _, dialog := range dialogs {
		if _, err := p.lookPath(dialog.program); err == nil {
			return dialog, true
		}
	}
	return fileDialog{}, false
}

// Typed accepts what a terminal writes when a file is dropped on it: a path in quotes,
// with escaped spaces, or as an address.
func (p FilePicker) Typed(text string) string {
	text = strings.TrimSpace(text)
	if _, err := os.Lstat(text); err == nil {
		return text
	}
	if address, err := url.Parse(text); err == nil && address.Scheme == "file" {
		return address.Path
	}
	if p.system == "windows" {
		return strings.Trim(text, `"'`)
	}
	path := withoutShellQuotes(text)
	if rest, found := strings.CutPrefix(path, "~/"); found {
		return filepath.Join(p.home(), rest)
	}
	return path
}

func withoutShellQuotes(text string) string {
	var path strings.Builder
	var quote rune
	isEscaped := false
	for _, letter := range text {
		switch {
		case isEscaped:
			path.WriteRune(letter)
			isEscaped = false
		case letter == '\\' && quote != '\'':
			isEscaped = true
		case letter == quote:
			quote = 0
		case quote == 0 && (letter == '\'' || letter == '"'):
			quote = letter
		default:
			path.WriteRune(letter)
		}
	}
	return path.String()
}
