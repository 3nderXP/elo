package platform

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func pickerOn(system string, variables map[string]string, programs ...string) FilePicker {
	return FilePicker{
		system: system,
		getenv: func(name string) string { return variables[name] },
		lookPath: func(program string) (string, error) {
			if slices.Contains(programs, program) {
				return program, nil
			}
			return "", errors.New("missing")
		},
	}
}

func TestTypedPathAcceptsWhatTerminalsWrite(t *testing.T) {
	linux := pickerOn("linux", map[string]string{"HOME": "/home/alex"})
	for typed, want := range map[string]string{
		`/home/alex/App\ Icons/a\(1\).png`:         "/home/alex/App Icons/a(1).png",
		`'/home/alex/App Icons/a.png' `:            "/home/alex/App Icons/a.png",
		`'/home/alex/it'\''s.png'`:                 "/home/alex/it's.png",
		`"/home/alex/App Icons/a.png"`:             "/home/alex/App Icons/a.png",
		"file:///home/alex/App%20Icons/%C3%A1.png": "/home/alex/App Icons/á.png",
		"/home/alex/App Icons/a.png":               "/home/alex/App Icons/a.png",
		"~/a.png":                                  filepath.Join("/home/alex", "a.png"),
	} {
		if got := linux.Typed(typed); got != want {
			t.Errorf("%s: got %q, want %q", typed, got, want)
		}
	}
	const onWindows = `C:\Users\Alex\App Icons\a.png`
	if got := pickerOn("windows", nil).Typed(`"` + onWindows + `"`); got != onWindows {
		t.Errorf("got %q, want %q", got, onWindows)
	}
}

func TestTypedPathPrefersAFileWithThatName(t *testing.T) {
	path := filepath.Join(t.TempDir(), "it's here")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := pickerOn("linux", nil).Typed(path); got != path {
		t.Errorf("got %q, want %q", got, path)
	}
}

func TestDialogFollowsTheDesktop(t *testing.T) {
	screen := map[string]string{"DISPLAY": ":0"}
	onKDE := map[string]string{"WAYLAND_DISPLAY": "wayland-0", "XDG_CURRENT_DESKTOP": "KDE"}
	remote := map[string]string{"SSH_CONNECTION": "10.0.0.1"}
	for name, scenario := range map[string]struct {
		picker FilePicker
		want   string
	}{
		"gnome":         {pickerOn("linux", screen, "zenity", "kdialog"), "zenity"},
		"kde":           {pickerOn("linux", onKDE, "zenity", "kdialog"), "kdialog"},
		"only one":      {pickerOn("linux", onKDE, "zenity"), "zenity"},
		"no program":    {pickerOn("linux", screen), ""},
		"no screen":     {pickerOn("linux", nil, "zenity"), ""},
		"macos":         {pickerOn("darwin", nil, "osascript"), "osascript"},
		"macos, remote": {pickerOn("darwin", remote, "osascript"), ""},
		"windows":       {pickerOn("windows", nil, "powershell"), "powershell"},
	} {
		t.Run(name, func(t *testing.T) {
			dialog, found := scenario.picker.dialog()
			if dialog.program != scenario.want || found != (scenario.want != "") {
				t.Errorf("got %q, want %q", dialog.program, scenario.want)
			}
		})
	}
}

func TestChooseReadsTheAnswerOfTheDialog(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake dialog is a shell script")
	}
	for name, scenario := range map[string]struct {
		script, want string
		fails        bool
	}{
		"chosen":  {script: "echo '/home/alex/App Icons/a.png'", want: "/home/alex/App Icons/a.png"},
		"gave up": {script: "exit 1"},
		"broken":  {script: "exit 5", fails: true},
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			if err := os.WriteFile(filepath.Join(folder, "zenity"), []byte("#!/bin/sh\n"+scenario.script+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", folder+":"+os.Getenv("PATH"))
			picker := pickerOn("linux", map[string]string{"DISPLAY": ":0"}, "zenity")
			got, err := picker.ChooseFile(context.Background(), "Icon", "png")
			if got != scenario.want || (err != nil) != scenario.fails {
				t.Errorf("got %q and %v", got, err)
			}
		})
	}
}
