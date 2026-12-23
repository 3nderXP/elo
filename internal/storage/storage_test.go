package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.conf")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestValue(t *testing.T) {
	tests := map[string]struct {
		content string
		want    string
	}{
		"plain":                  {"KEY=value\n", "value"},
		"without final newline":  {"KEY=value", "value"},
		"quoted":                 {"KEY=\"two words\"\n", "two words"},
		"single quotation mark":  {"KEY=\"\n", "\""},
		"contains equal sign":    {"KEY=a=b\n", "a=b"},
		"first of two":           {"KEY=first\nKEY=second\n", "first"},
		"longer key is ignored":  {"KEY_LONG=other\n", ""},
		"empty file":             {"", ""},
		"is never run as a code": {"KEY=$(touch /tmp/never)\n", "$(touch /tmp/never)"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			document, err := ReadDocument(write(t, test.content))
			if err != nil {
				t.Fatal(err)
			}
			if got := document.Value("KEY"); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestSetKeepsEveryOtherLine(t *testing.T) {
	path := write(t, "# comment\nFIRST=1\nFUTURE_KEY=x\n\nLAST=3")
	document, err := ReadDocument(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(document.Set("FIRST", "one"), document.Set("NEW", "4"), document.Write(path)); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "# comment\nFIRST=one\nFUTURE_KEY=x\n\nLAST=3\nNEW=4\n"
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSetRefusesNewlines(t *testing.T) {
	var document Document
	err := document.Set("KEY", "a\nINJECTED=b")
	if _, refused := errors.AsType[NewlineInValueError](err); !refused {
		t.Errorf("got %v, want NewlineInValueError", err)
	}
}

func TestWriteLeavesNoTemporaryFile(t *testing.T) {
	path := write(t, "KEY=value\n")
	if err := (Document{}).Write(path); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("got %d files, want only the document", len(entries))
	}
}

func TestLocateHomeMakesTheChosenPathAbsolute(t *testing.T) {
	t.Chdir(t.TempDir())
	home, err := LocateHome("data")
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(string(home)) || filepath.Base(string(home)) != "data" {
		t.Errorf("got %q, want an absolute path ending in data", home)
	}
}

func TestLocateHomeDefaultsToTheUserDirectory(t *testing.T) {
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	t.Setenv("USERPROFILE", userHome)
	home, err := LocateHome("")
	if err != nil {
		t.Fatal(err)
	}
	if want := Home(filepath.Join(userHome, ".elo")); home != want {
		t.Errorf("got %q, want %q", home, want)
	}
}
