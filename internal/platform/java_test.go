//go:build unix

package platform

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/loader"
)

func newTestJava(t *testing.T, programs map[string]string) (java Java, home string) {
	t.Helper()
	home = t.TempDir()
	for path, script := range programs {
		path = filepath.Join(home, path)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o755)); err != nil {
			t.Fatal(err)
		}
	}
	desktop := Desktop{system: "linux", getenv: func(name string) string {
		return map[string]string{"HOME": home, "PATH": filepath.Join(home, "bin")}[name]
	}}
	desktop.lookPath = func(name string) (string, error) {
		path := filepath.Join(home, "bin", name)
		_, err := os.Stat(path)
		return path, err
	}
	return Java{launchers: Launchers{desktop: desktop}}, home
}

func javaOf(version, script string) string {
	return "if [ \"$1\" = -version ]; then echo 'openjdk version \"" + version + "\"' >&2; exit 0; fi\n" + script
}

func TestRunsTheNewestJavaOfTheComputer(t *testing.T) {
	java, home := newTestJava(t, map[string]string{
		"bin/java": javaOf("1.8.0_392", "echo old >chosen"),
		".minecraft/runtime/java-runtime-delta/linux/java-runtime-delta/bin/java":  javaOf("21.0.7", "echo $1 >chosen"),
		".tlauncher/mojang_jre/java-runtime-beta/linux/java-runtime-beta/bin/java": javaOf("17.0.15", "echo old >chosen"),
		".minecraft/runtime/broken/linux/broken/bin/java":                          "exit 1",
	})
	folder := t.TempDir()
	if err := java.Run(t.Context(), folder, "-jar"); err != nil {
		t.Fatal(err, home)
	}
	if got, _ := os.ReadFile(filepath.Join(folder, "chosen")); string(got) != "-jar\n" {
		t.Errorf("another Java ran: %q", got)
	}
}

func TestSaysThatThereIsNoJava(t *testing.T) {
	java, _ := newTestJava(t, map[string]string{"bin/java": "echo 'No Java runtime present' >&2; exit 1"})
	if err := java.Run(t.Context(), t.TempDir()); !errors.Is(err, loader.ErrNoJava) {
		t.Errorf("got %v", err)
	}
}

func TestAFailureOfJavaHasNoTrace(t *testing.T) {
	java, _ := newTestJava(t, map[string]string{"bin/java": javaOf("21", "printf 'start\\nNo connection.\\n\\tat Main.java\\nIt failed\\n\\n'; exit 1")})
	if err := java.Run(t.Context(), t.TempDir()); err == nil || err.Error() != "No connection. It failed" {
		t.Errorf("got %v", err)
	}
}

func TestACancellationStopsJava(t *testing.T) {
	java, _ := newTestJava(t, map[string]string{"bin/java": javaOf("21", "exec sleep 60")})
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := java.Run(ctx, t.TempDir()); !errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "java") {
		t.Errorf("got %v", err)
	}
}
