package modrinth

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/web"
)

const hashesByQuestion = 500

type hashQuestion struct {
	Hashes    []string `json:"hashes"`
	Algorithm string   `json:"algorithm"`
}

type updateQuestion struct {
	hashQuestion
	Loaders  []string        `json:"loaders,omitempty"`
	Games    []string        `json:"game_versions,omitempty"`
	Channels []addon.Channel `json:"version_types,omitempty"`
}

// Published finds the addresses of files by their SHA-512. Only the hashes are sent.
func (c Client) Published(ctx context.Context, hashes []string) (map[string]string, error) {
	addresses := map[string]string{}
	found, err := c.versionsWith(ctx, hashes)
	for hash, release := range found {
		for _, published := range release.Files {
			if published.Hashes.SHA512 == hash && c.Trusts(published.Address) {
				addresses[hash] = published.Address
			}
		}
	}
	return addresses, err
}

// Identify finds the releases of files by their SHA-512. Only the hashes are sent.
func (c Client) Identify(ctx context.Context, hashes []string) (map[string]addon.Release, error) {
	found, err := c.versionsWith(ctx, hashes)
	return releasesOf(found), err
}

// Newest finds the newest release of what each file is a version of.
func (c Client) Newest(ctx context.Context, hashes []string, needs addon.Needs, channel addon.Channel) (map[string]addon.Release, error) {
	found, err := c.askAbout(ctx, "/version_files/update", hashes, func(some hashQuestion) any {
		question := updateQuestion{hashQuestion: some, Channels: channel.Included()}
		if needs.Loader != "" {
			question.Loaders = []string{needs.Loader}
		}
		if needs.MinecraftVersion != "" {
			question.Games = []string{needs.MinecraftVersion}
		}
		return question
	})
	return releasesOf(found), err
}

func releasesOf(versions map[string]version) map[string]addon.Release {
	releases := make(map[string]addon.Release, len(versions))
	for hash, version := range versions {
		releases[hash] = version.release()
	}
	return releases
}

func (c Client) versionsWith(ctx context.Context, hashes []string) (map[string]version, error) {
	return c.askAbout(ctx, "/version_files", hashes, func(some hashQuestion) any { return some })
}

func (c Client) askAbout(ctx context.Context, endpoint string, hashes []string, question func(hashQuestion) any) (map[string]version, error) {
	all := map[string]version{}
	for some := range slices.Chunk(hashes, hashesByQuestion) {
		content, err := json.Marshal(question(hashQuestion{Hashes: some, Algorithm: "sha512"}))
		if err != nil {
			return nil, err
		}
		body, err := web.Ask(ctx, func() (*http.Response, error) { return c.web.PostJSON(ctx, c.address+endpoint, content) })
		if err != nil {
			return nil, failure(err)
		}
		if err := decode(body, &all); err != nil {
			return nil, err
		}
	}
	return all, nil
}
