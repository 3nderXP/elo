package modrinth

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
)

const hashesByQuestion = 500

type hashQuestion struct {
	Hashes    []string `json:"hashes"`
	Algorithm string   `json:"algorithm"`
}

// Published finds the addresses of files by their SHA-512. Only the hashes are sent.
func (c Client) Published(ctx context.Context, hashes []string) (map[string]string, error) {
	addresses := map[string]string{}
	for some := range slices.Chunk(hashes, hashesByQuestion) {
		found, err := c.versionsWith(ctx, some)
		if err != nil {
			return nil, err
		}
		for hash, release := range found {
			for _, published := range release.Files {
				if published.Hashes.SHA512 == hash && c.Trusts(published.Address) {
					addresses[hash] = published.Address
				}
			}
		}
	}
	return addresses, nil
}

func (c Client) versionsWith(ctx context.Context, hashes []string) (map[string]version, error) {
	question, err := json.Marshal(hashQuestion{Hashes: hashes, Algorithm: "sha512"})
	if err != nil {
		return nil, err
	}
	body, err := ask(ctx, func() (*http.Response, error) {
		return c.web.PostJSON(ctx, c.address+"/version_files", question)
	})
	if err != nil {
		return nil, failure(err)
	}
	var found map[string]version
	return found, decode(body, &found)
}
