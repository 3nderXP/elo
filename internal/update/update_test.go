package update_test

import (
	"archive/tar"
	"archive/zip"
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

func (p published) Recent(context.Context, string) ([]string, error) { return []string{"v2.0.0"}, nil }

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

func TestUpdateOnWindowsReadsTheZip(t *testing.T) {
	var file bytes.Buffer
	files := zip.NewWriter(&file)
	for name, content := range map[string]string{"README.md": "text", "elo.exe": "new program"} {
		entry, err := files.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(entry, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := files.Close(); err != nil {
		t.Fatal(err)
	}
	runner := &recordingRunner{}
	updater := update.Updater{Installation: installed(t), Runner: runner, System: "windows_amd64", Releases: published{files: map[string][]byte{
		"elo_windows_amd64.zip": file.Bytes(),
		"checksums.txt":         fmt.Appendf(nil, "%x  elo_windows_amd64.zip\n", sha256.Sum256(file.Bytes())),
	}}}
	planned, err := updater.Plan(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := planned.Apply(t.Context()); err != nil {
		t.Fatal(err)
	}
	if runner.program != "elo.exe" || runner.content != "new program" || runner.arguments[0] != "setup" {
		t.Errorf("ran %s, which is %q, with %v", runner.program, runner.content, runner.arguments)
	}

	// The script of the first versions is only for the other systems.
	updater.Releases = published{script: "old script"}
	planned, err = updater.Plan(t.Context(), "v0.6.3")
	if err != nil {
		t.Fatal(err)
	}
	if err := planned.Apply(t.Context()); !errors.As(err, new(update.ReleaseNotFoundError)) {
		t.Errorf("got %v", err)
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

// testedReleases has versions for tests. The ones that are not ready have a tag, and no files yet.
type testedReleases struct {
	published
	recent, ready []string
	problem       error
}

func (r testedReleases) Recent(context.Context, string) ([]string, error) { return r.recent, r.problem }

func (r testedReleases) Download(_ context.Context, _ string, version update.Version, file string, _ io.Writer) error {
	if slices.Contains(r.ready, string(version)) {
		return nil
	}
	return update.FileMissingError{Version: version, File: file}
}

func TestVersionsForTestsAreOnlyForWhoTakesThem(t *testing.T) {
	const test, ready = "v2.1.0-beta.10", "v2.1.0-beta.9"
	tests := map[string]struct {
		releases   testedReleases
		takesTests bool
		expected   update.Version
	}{
		"who does not take them":     {releases: testedReleases{recent: []string{test}, ready: []string{test}}, expected: "v2.0.0"},
		"the newest one":             {releases: testedReleases{recent: []string{"v2.0.0", ready, "nightly", test}, ready: []string{"v2.0.0", ready, test}}, takesTests: true, expected: test},
		"files still being made":     {releases: testedReleases{recent: []string{test, ready}, ready: []string{ready}}, takesTests: true, expected: ready},
		"a stable one that is newer": {releases: testedReleases{recent: []string{test, "v2.1.0"}, ready: []string{test, "v2.1.0"}}, takesTests: true, expected: "v2.1.0"},
		"nothing recent":             {takesTests: true, expected: "v2.0.0"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			updater := update.Updater{Installation: installed(t), Releases: test.releases, TakesTests: test.takesTests}
			if planned, err := updater.Plan(t.Context(), ""); err != nil || planned.Version != test.expected {
				t.Errorf("planned %q, %v, want %q", planned.Version, err, test.expected)
			}
			if err := updater.Look(t.Context(), time.Now()); err != nil {
				t.Fatal(err)
			}
			if newer, err := updater.Newer(); err != nil || newer != test.expected {
				t.Errorf("knows %q, %v, want %q", newer, err, test.expected)
			}
		})
	}
}

func TestVersionsForTestsWithoutInternet(t *testing.T) {
	updater := update.Updater{Installation: installed(t), TakesTests: true, Releases: testedReleases{problem: update.ReleasesError{Cause: errors.New("offline")}}}
	if _, err := updater.Plan(t.Context(), ""); err == nil {
		t.Error("nothing says that there is no internet")
	}
}

func TestVersionForTestsIsForgottenByWhoStopsTakingThem(t *testing.T) {
	releases := testedReleases{recent: []string{"v2.1.0-beta.1"}, ready: []string{"v2.1.0-beta.1"}}
	updater := update.Updater{Installation: installed(t), Releases: releases, TakesTests: true}
	if err := updater.Look(t.Context(), time.Now()); err != nil {
		t.Fatal(err)
	}
	updater.TakesTests = false
	if newer, err := updater.Newer(); err != nil || newer != "" {
		t.Errorf("still offers %q, %v", newer, err)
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
