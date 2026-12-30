package update

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	// DefaultRepository has the official releases.
	DefaultRepository = "3nderXP/elo"

	checksumsFile    = "checksums.txt"
	largestChecksums = 1 << 20
	largestProgram   = 256 << 20
)

// Version is the tag of a release, such as v0.7.0.
type Version string

var versionFormat = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)

// ParseVersion accepts a version with or without the letter that starts the tags.
func ParseVersion(text string) (Version, error) {
	if !versionFormat.MatchString(text) {
		return "", InvalidVersionError{Text: text}
	}
	return Version("v" + strings.TrimPrefix(text, "v")), nil
}

// Releases is where new versions are published.
type Releases interface {
	// Latest returns the newest stable version.
	Latest(ctx context.Context, repository string) (string, error)
	// Recent returns the last tags, stable or not, in any order. One of them may not have its files yet.
	Recent(ctx context.Context, repository string) ([]string, error)
	// Download fails with FileMissingError when the release does not have the file.
	Download(ctx context.Context, repository string, version Version, file string, destination io.Writer) error
	// Script downloads the installer of a version from before the releases had programs.
	Script(ctx context.Context, repository string, version Version, destination io.Writer) error
}

// Runner runs another program until it ends.
type Runner interface {
	Run(ctx context.Context, program string, arguments ...string) error
}

// Updater replaces the program by another version.
type Updater struct {
	Installation Installation
	Releases     Releases
	Runner       Runner
	// System is the name of the archives for this computer, such as linux_amd64.
	System string
	// TakesTests also offers the versions that are still being tested.
	TakesTests bool
}

// Update is a version that waits for the confirmation of the user.
type Update struct {
	Version Version
	// IsInUse tells that nothing newer exists.
	IsInUse bool

	updater  Updater
	manifest manifest
}

// Plan chooses the newest version that the user takes when none is requested.
func (u Updater) Plan(ctx context.Context, requested string) (Update, error) {
	saved, err := u.Installation.readManifest()
	if err != nil {
		return Update{}, err
	}
	saved.repository = cmp.Or(saved.repository, DefaultRepository)
	isLatest := requested == ""
	if isLatest {
		if requested, err = u.newest(ctx, saved.repository); err != nil {
			return Update{}, err
		}
	}
	version, err := ParseVersion(requested)
	if err != nil {
		return Update{}, err
	}
	return Update{Version: version, IsInUse: isLatest && !version.IsNewerThan(saved.version), updater: u, manifest: saved}, nil
}

// Apply downloads and checks the new version, which then installs itself. Until its last
// step, the current version stays in use.
func (p Update) Apply(ctx context.Context) error {
	workplace, err := os.MkdirTemp("", "elo-update-")
	if err != nil {
		return err
	}
	// What is left of it is not a problem of the update. On Windows, an antivirus may still be reading it.
	defer os.RemoveAll(workplace)
	return p.applyIn(ctx, workplace)
}

func (p Update) applyIn(ctx context.Context, workplace string) error {
	published := publishedFor(p.updater.System)
	program := filepath.Join(workplace, published.program)
	command := []string{program, "setup"}
	err := p.downloadProgram(ctx, published, program)
	if _, isOlder := errors.AsType[FileMissingError](err); isOlder {
		if published.isForWindows {
			return ReleaseNotFoundError{Version: p.Version}
		}
		script := filepath.Join(workplace, "install.sh")
		command, err = []string{"bash", script}, p.downloadScript(ctx, script)
	}
	if err != nil {
		return err
	}
	arguments := append(command[1:],
		"--repo", p.manifest.repository,
		"--ref", string(p.Version),
		"--install-dir", p.updater.Installation.root,
		"--bin-dir", p.manifest.commandFolder,
	)
	// Stopping it halfway could leave the installation incomplete.
	if err := p.updater.Runner.Run(context.WithoutCancel(ctx), command[0], arguments...); err != nil {
		return SetupFailedError{Cause: err}
	}
	return nil
}

func (p Update) downloadScript(ctx context.Context, path string) error {
	var script bytes.Buffer
	err := p.updater.Releases.Script(ctx, p.manifest.repository, p.Version, &script)
	if _, isMissing := errors.AsType[FileMissingError](err); isMissing {
		return ReleaseNotFoundError{Version: p.Version}
	}
	if err != nil {
		return err
	}
	return os.WriteFile(path, script.Bytes(), 0o700)
}

// published is what a release has for one system.
type published struct {
	archive, program string
	isForWindows     bool
}

func publishedFor(system string) published {
	if strings.HasPrefix(system, "windows") {
		return published{archive: "elo_" + system + ".zip", program: "elo.exe", isForWindows: true}
	}
	return published{archive: "elo_" + system + ".tar.gz", program: "elo"}
}

func (p Update) downloadProgram(ctx context.Context, wanted published, path string) error {
	var checksums bytes.Buffer
	if err := p.download(ctx, checksumsFile, &checksums); err != nil {
		return err
	}
	expected, err := checksumOf(wanted.archive, io.LimitReader(&checksums, largestChecksums))
	if err != nil {
		return err
	}
	archive := filepath.Join(filepath.Dir(path), wanted.archive)
	if err := p.downloadChecked(ctx, wanted.archive, expected, archive); err != nil {
		return err
	}
	if wanted.isForWindows {
		return extractFromZip(archive, wanted.program, path)
	}
	return extractProgram(archive, wanted.program, path)
}

func (p Update) download(ctx context.Context, file string, destination io.Writer) error {
	return p.updater.Releases.Download(ctx, p.manifest.repository, p.Version, file, destination)
}

func (p Update) downloadChecked(ctx context.Context, name, expected, path string) error {
	archive, err := os.Create(path)
	if err != nil {
		return err
	}
	digest := sha256.New()
	err = p.download(ctx, name, io.MultiWriter(archive, digest))
	if err := errors.Join(err, archive.Close()); err != nil {
		return err
	}
	if hex.EncodeToString(digest.Sum(nil)) != expected {
		return CorruptDownloadError{File: name}
	}
	return nil
}

// checksumOf reads the format of sha256sum: a hash and a name on each line.
func checksumOf(name string, checksums io.Reader) (string, error) {
	lines := bufio.NewScanner(checksums)
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", errors.Join(lines.Err(), CorruptDownloadError{File: checksumsFile})
}

// extractFromZip writes only the program, whatever else the archive has.
func extractFromZip(archive, name, path string) error {
	files, err := zip.OpenReader(archive)
	if err != nil {
		return CorruptDownloadError{File: filepath.Base(archive)}
	}
	defer files.Close()
	for _, file := range files.File {
		if file.Name == name && file.Mode().IsRegular() {
			return extractFile(file, path)
		}
	}
	return CorruptDownloadError{File: filepath.Base(archive)}
}

func extractFile(file *zip.File, path string) error {
	content, err := file.Open()
	if err != nil {
		return err
	}
	defer content.Close()
	return writeProgram(path, content, int64(file.UncompressedSize64))
}

// extractProgram writes only the program, whatever else the archive has.
func extractProgram(archive, name, path string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	uncompressed, err := gzip.NewReader(file)
	if err != nil {
		return CorruptDownloadError{File: filepath.Base(archive)}
	}
	entries := tar.NewReader(uncompressed)
	for {
		entry, err := entries.Next()
		if err != nil {
			return CorruptDownloadError{File: filepath.Base(archive)}
		}
		if entry.Name == name && entry.Typeflag == tar.TypeReg {
			return writeProgram(path, entries, entry.Size)
		}
	}
}

func writeProgram(path string, content io.Reader, size int64) error {
	if size > largestProgram {
		return fmt.Errorf("the program has %d bytes", size)
	}
	program, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o700)
	if err != nil {
		return err
	}
	_, err = io.CopyN(program, content, size)
	return errors.Join(err, program.Close())
}
