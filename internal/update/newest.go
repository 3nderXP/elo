package update

import (
	"context"
	"errors"
	"io"
	"slices"

	"golang.org/x/mod/semver"
)

// IsNewerThan is true for every release when the other version is not one.
func (v Version) IsNewerThan(other string) bool { return semver.Compare(string(v), other) > 0 }

func (v Version) isTest() bool { return semver.Prerelease(string(v)) != "" }

// newest returns the version to offer, which is stable unless the user also takes the ones for tests.
func (u Updater) newest(ctx context.Context, repository string) (string, error) {
	if !u.TakesTests {
		return u.Releases.Latest(ctx, repository)
	}
	recent, err := u.Releases.Recent(ctx, repository)
	if err != nil {
		return "", err
	}
	for _, version := range newestFirst(recent) {
		isReady, err := u.isReady(ctx, repository, version)
		if isReady || err != nil {
			return string(version), err
		}
	}
	return u.Releases.Latest(ctx, repository)
}

// newestFirst leaves out the tags that are not versions.
func newestFirst(tags []string) []Version {
	var versions []Version
	for _, tag := range tags {
		if version, err := ParseVersion(tag); err == nil {
			versions = append(versions, version)
		}
	}
	slices.SortFunc(versions, func(a, b Version) int { return semver.Compare(string(b), string(a)) })
	return versions
}

// isReady is false for a tag whose files are still being made.
func (u Updater) isReady(ctx context.Context, repository string, version Version) (bool, error) {
	err := u.Releases.Download(ctx, repository, version, checksumsFile, io.Discard)
	if _, isMissing := errors.AsType[FileMissingError](err); isMissing {
		return false, nil
	}
	return err == nil, err
}
