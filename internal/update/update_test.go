package update_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/update"
)

const (
	system  = "linux_amd64"
	archive = "elo_linux_amd64.tar.gz"
)

// published has the files of the newest version. A version without files is older than
// the archives.
type published struct {
	files  map[string][]byte
	script string
}

func (p published) Latest(context.Context, string) (string, error) { return "v2.0.0", nil }

func (p published) Download(_ context.Context, _ string, version update.Version, file string, destination io.Writer) error {
	content, exists := p.files[file]
	if !exists {
		return update.FileMissingError{Version: version, File: file}
	}
	_, err := destination.Write(content)
	return err
}

func (p published) Script(_ context.Context, _ string, version update.Version, destination io.Writer) error {
	if p.script == "" {
		return update.FileMissingError{Version: version, File: "install.sh"}
	}
	_, err := io.WriteString(destination, p.script)
	return err
}

type recordingRunner struct {
	program   string
	content   string
	arguments []string
	failure   error
}

func (r *recordingRunner) Run(_ context.Context, program string, arguments ...string) error {
	if len(arguments) > 0 && filepath.Base(arguments[0]) == "install.sh" {
		program = arguments[0]
	}
	content, err := os.ReadFile(program)
	r.program, r.content, r.arguments = filepath.Base(program), string(content), arguments
	return errors.Join(err, r.failure)
}

func packed(t *testing.T, name, content string) []byte {
	t.Helper()
	var packed bytes.Buffer
	compressed := gzip.NewWriter(&packed)
	files := tar.NewWriter(compressed)
	header := &tar.Header{Name: name, Mode: 0o755, Size: int64(len(content)), Typeflag: tar.TypeReg}
	if err := files.WriteHeader(header); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(files, content); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(files.Close(), compressed.Close()); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}

func publish(t *testing.T, name, content string) published {
	t.Helper()
	file := packed(t, name, content)
	return published{files: map[string][]byte{
		archive:         file,
		"checksums.txt": fmt.Appendf(nil, "%x  other.zip\n%x  %s\n", sha256.Sum256(nil), sha256.Sum256(file), archive),
	}}
}

// installed returns an installation whose version in use is v1.0.0.
func installed(t *testing.T) update.Installation {
	t.Helper()
	root := t.TempDir()
	release := filepath.Join(root, "releases", "20260101000000-1")
	manifest := "REPOSITORY=3nderXP/elo\nBIN_DIR=/bin/dir\nCURRENT_VERSION=v1.0.0\n"
	program := filepath.Join(release, update.ProgramName)
	if err := errors.Join(
		os.MkdirAll(release, 0o755),
		os.WriteFile(program, []byte("old"), 0o755),
		os.WriteFile(filepath.Join(root, "install.conf"), []byte(manifest), 0o600),
		os.Symlink(release, filepath.Join(root, "current")),
	); err != nil {
		t.Fatal(err)
	}
	found, err := update.Locate(program)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func apply(t *testing.T, releases update.Releases, runner update.Runner, version string) error {
	t.Helper()
	updater := update.Updater{Installation: installed(t), Releases: releases, Runner: runner, System: system}
	planned, err := updater.Plan(t.Context(), version)
	if err != nil {
		t.Fatal(err)
	}
	return planned.Apply(t.Context())
}

func TestUpdateRunsTheSetupOfTheNewVersion(t *testing.T) {
	runner := &recordingRunner{}
	if err := apply(t, publish(t, "elo", "new program"), runner, ""); err != nil {
		t.Fatal(err)
	}
	if runner.content != "new program" || runner.arguments[0] != "setup" {
		t.Errorf("ran %q with %v", runner.content, runner.arguments)
	}
	for _, expected := range []string{"3nderXP/elo", "v2.0.0", "/bin/dir"} {
		if !slices.Contains(runner.arguments, expected) {
			t.Errorf("%v does not have %s", runner.arguments, expected)
		}
	}
}

func TestUpdateRefusesWhatWasNotPublished(t *testing.T) {
	changed := publish(t, "elo", "new program")
	changed.files[archive] = packed(t, "elo", "another program")
	unlisted := publish(t, "elo", "new program")
	unlisted.files["checksums.txt"] = nil
	for name, releases := range map[string]published{
		"changed archive":  changed,
		"no checksum":      unlisted,
		"no program in it": publish(t, "../elo", "new program"),
	} {
		t.Run(name, func(t *testing.T) {
			runner := &recordingRunner{}
			err := apply(t, releases, runner, "")
			if _, isCorrupt := errors.AsType[update.CorruptDownloadError](err); !isCorrupt {
				t.Errorf("got %v", err)
			}
			if runner.program != "" {
				t.Errorf("ran %s", runner.program)
			}
		})
	}
}

func TestVersionWithoutArchivesUsesItsScript(t *testing.T) {
	runner := &recordingRunner{}
	if err := apply(t, published{script: "old script"}, runner, "0.6.3"); err != nil {
		t.Fatal(err)
	}
	if runner.content != "old script" || !slices.Contains(runner.arguments, "v0.6.3") {
		t.Errorf("ran %q with %v", runner.content, runner.arguments)
	}
}

func TestMissingVersion(t *testing.T) {
	err := apply(t, published{}, &recordingRunner{}, "v9.9.9")
	if missing, ok := errors.AsType[update.ReleaseNotFoundError](err); !ok || missing.Version != "v9.9.9" {
		t.Errorf("got %v", err)
	}
}

func TestFailedSetupIsReported(t *testing.T) {
	err := apply(t, publish(t, "elo", "new program"), &recordingRunner{failure: errors.New("no space")}, "")
	if _, isSetup := errors.AsType[update.SetupFailedError](err); !isSetup {
		t.Errorf("got %v", err)
	}
}

func TestParseVersion(t *testing.T) {
	for text, expected := range map[string]update.Version{
		"0.7.0": "v0.7.0", "v0.7.0": "v0.7.0", "2.0.0-rc.1": "v2.0.0-rc.1",
		"": "", "latest": "", "v1": "", "v1.0.0/../x": "",
	} {
		if found, err := update.ParseVersion(text); found != expected || (err == nil) == (expected == "") {
			t.Errorf("%q gave %q, %v", text, found, err)
		}
	}
}

func TestLocateRefusesOtherPrograms(t *testing.T) {
	program := filepath.Join(t.TempDir(), "elo")
	if err := os.WriteFile(program, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := update.Locate(program)
	if _, isOther := errors.AsType[update.NotInstalledError](err); !isOther {
		t.Errorf("got %v", err)
	}
}

// changingReleases publishes a version, or none while it has no internet.
type changingReleases struct {
	published
	latest string
}

func (r *changingReleases) Latest(context.Context, string) (string, error) {
	if r.latest == "" {
		return "", update.ReleasesError{Cause: errors.New("offline")}
	}
	return r.latest, nil
}

func TestLookFindsAVersionRightAfterTheLastAnswer(t *testing.T) {
	releases := &changingReleases{latest: "v1.0.0"}
	updater := update.Updater{Installation: installed(t), Releases: releases}
	now := time.Date(2026, 12, 25, 17, 22, 0, 0, time.UTC)
	for _, step := range []struct {
		latest   string
		expected update.Version
	}{{"v1.0.0", ""}, {"v2.0.0", "v2.0.0"}, {"", "v2.0.0"}, {"v2.1.0", "v2.1.0"}} {
		releases.latest = step.latest
		if err := updater.Look(t.Context(), now); (err != nil) != (step.latest == "") {
			t.Errorf("looking for %q gave %v", step.latest, err)
		}
		if newer, err := updater.Newer(); err != nil || newer != step.expected {
			t.Errorf("after %q it knows %q, %v, want %q", step.latest, newer, err, step.expected)
		}
		now = now.Add(time.Minute)
	}
}

func TestNewerKnowsNothingBeforeTheFirstLook(t *testing.T) {
	updater := update.Updater{Installation: installed(t), Releases: &changingReleases{}}
	if newer, err := updater.Newer(); err != nil || newer != "" {
		t.Errorf("got %q, %v", newer, err)
	}
}

func TestLookedRecently(t *testing.T) {
	updater := update.Updater{Installation: installed(t), Releases: &changingReleases{latest: "v2.0.0"}}
	now := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	if updater.LookedRecently(now) {
		t.Error("it never looked")
	}
	if err := updater.Look(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	for after, expected := range map[time.Duration]bool{0: true, 59 * time.Minute: true, time.Hour: false, -time.Minute: false} {
		if updater.LookedRecently(now.Add(after)) != expected {
			t.Errorf("%s later: %t", after, !expected)
		}
	}
}

func TestIsNewerThan(t *testing.T) {
	for current, expected := range map[string]bool{
		"v0.6.3": true, "v0.7.0-rc.1": true, "development": true, "v0.7.0": false, "v0.8.0-rc.1": false,
	} {
		if update.Version("v0.7.0").IsNewerThan(current) != expected {
			t.Errorf("v0.7.0 newer than %s: %t", current, !expected)
		}
	}
}
