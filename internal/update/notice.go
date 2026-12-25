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

	timeBetweenChecks = 24 * time.Hour
)

func (i Installation) noticeFile() string { return filepath.Join(i.root, "update_notice.conf") }

// IsNewerThan is true for every release when the other version is not one.
func (v Version) IsNewerThan(other string) bool { return semver.Compare(string(v), other) > 0 }

// Newer returns a stable version that is newer than the installed one, or nothing. It asks
// the network only once a day.
func (u Updater) Newer(ctx context.Context, now time.Time) (Version, error) {
	saved, err := u.Installation.readManifest()
	if err != nil {
		return "", err
	}
	latest, err := u.latest(ctx, cmp.Or(saved.repository, DefaultRepository), now)
	if err != nil {
		return "", err
	}
	version, err := ParseVersion(latest)
	if err != nil || !version.IsNewerThan(saved.version) {
		return "", err
	}
	return version, nil
}

func (u Updater) latest(ctx context.Context, repository string, now time.Time) (string, error) {
	notice, err := storage.ReadDocument(u.Installation.noticeFile())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	checked, _ := strconv.ParseInt(notice.Value(keyLastCheck), 10, 64)
	if age := now.Sub(time.Unix(checked, 0)); age >= 0 && age < timeBetweenChecks {
		return notice.Value(keyLatestVersion), nil
	}
	latest, err := u.Releases.Latest(ctx, repository)
	if err != nil {
		return "", err
	}
	return latest, errors.Join(
		notice.Set(keyLatestVersion, latest),
		notice.Set(keyLastCheck, strconv.FormatInt(now.Unix(), 10)),
		notice.Write(u.Installation.noticeFile()),
	)
}
