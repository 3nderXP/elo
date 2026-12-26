package update

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"strconv"
	"time"

	"golang.org/x/mod/semver"

	"github.com/3nderXP/elo/internal/storage"
)

const (
	keyLatestVersion = "LATEST_VERSION"
	keyLastCheck     = "LAST_CHECK_TIME"

	answerLasts = time.Hour
)

func (i Installation) noticeFile() string { return filepath.Join(i.root, "update_notice.conf") }

// IsNewerThan is true for every release when the other version is not one.
func (v Version) IsNewerThan(other string) bool { return semver.Compare(string(v), other) > 0 }

// Newer returns a stable version that is newer than the installed one, or nothing. It never
// uses the network, so it knows only what the last Look found.
func (u Updater) Newer() (Version, error) {
	saved, err := u.Installation.readManifest()
	if err != nil {
		return "", err
	}
	notice, err := u.readNotice()
	latest := notice.Value(keyLatestVersion)
	if err != nil || latest == "" {
		return "", err
	}
	version, err := ParseVersion(latest)
	if err != nil || !version.IsNewerThan(saved.version) {
		return "", err
	}
	return version, nil
}

// Look asks which stable version is the newest, and remembers the answer.
func (u Updater) Look(ctx context.Context, now time.Time) error {
	saved, err := u.Installation.readManifest()
	if err != nil {
		return err
	}
	latest, err := u.Releases.Latest(ctx, cmp.Or(saved.repository, DefaultRepository))
	if err != nil {
		return err
	}
	notice, err := u.readNotice()
	return errors.Join(err,
		notice.Set(keyLatestVersion, latest),
		notice.Set(keyLastCheck, strconv.FormatInt(now.Unix(), 10)),
		notice.Write(u.Installation.noticeFile()),
	)
}

// LookedRecently is for who runs many times in a row, such as the commands.
func (u Updater) LookedRecently(now time.Time) bool {
	notice, err := u.readNotice()
	if err != nil {
		return false
	}
	checked, _ := strconv.ParseInt(notice.Value(keyLastCheck), 10, 64)
	age := now.Sub(time.Unix(checked, 0))
	return age >= 0 && age < answerLasts
}

func (u Updater) readNotice() (storage.Document, error) {
	notice, err := storage.ReadDocument(u.Installation.noticeFile())
	if errors.Is(err, fs.ErrNotExist) {
		return storage.Document{}, nil
	}
	return notice, err
}
