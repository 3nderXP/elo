// Package fabric reads the services where Fabric and Quilt publish their loaders. Quilt came from
// Fabric, and both answer in the same way.
package fabric

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/web"
)

const (
	// Address is documented in https://github.com/FabricMC/fabric-meta
	Address = "https://meta.fabricmc.net/v2"
	// QuiltAddress is documented in https://meta.quiltmc.org
	QuiltAddress = "https://meta.quiltmc.org/v3"

	// The releases for one version of the game are described in less than 1 MB.
	largestAnswer = 16 << 20
)

// Client implements loader.Publisher.
type Client struct {
	title   string
	address string
	web     web.Client
}

// NewClient answers from another address in tests.
func NewClient(version, address string) Client {
	return Client{title: "Fabric", address: address, web: web.NewClient(version)}
}

func NewQuiltClient(version, address string) Client {
	return Client{title: "Quilt", address: address, web: web.NewClient(version)}
}

func (c Client) Releases(ctx context.Context, game instance.MinecraftVersion) ([]loader.Release, error) {
	body, err := c.web.Open(ctx, c.addressOf(string(game)))
	if isUnknownGame(err) {
		return nil, nil
	}
	if err != nil {
		return nil, c.failure(err)
	}
	var answer []struct {
		Loader struct {
			Version string `json:"version"`
			// IsStable is absent in the answers of Quilt.
			IsStable *bool `json:"stable"`
		} `json:"loader"`
	}
	if err := web.Decode(body, largestAnswer, &answer); err != nil {
		return nil, c.failure(err)
	}
	releases := make([]loader.Release, len(answer))
	for i, found := range answer {
		isStable := !strings.Contains(found.Loader.Version, "-")
		if found.Loader.IsStable != nil {
			isStable = *found.Loader.IsStable
		}
		releases[i] = loader.Release{Version: found.Loader.Version, IsStable: isStable}
	}
	return releases, nil
}

// isUnknownGame is also about a release that does not exist. It knows that Fabric answers 400, and Quilt 404.
func isUnknownGame(err error) bool {
	status, isStatus := errors.AsType[web.StatusError](err)
	return isStatus && (status.Code == http.StatusBadRequest || status.Code == http.StatusNotFound)
}

// Prepare writes only the description of the version. The launcher downloads the libraries in it.
func (c Client) Prepare(ctx context.Context, wanted loader.Wanted, folder string, _ func(loader.Stage)) error {
	body, err := c.web.Open(ctx, c.addressOf(string(wanted.Target.Version), wanted.Release, "profile", "json"))
	if isUnknownGame(err) {
		return loader.NoReleaseError{Wanted: wanted}
	}
	if err != nil {
		return c.failure(err)
	}
	defer body.Close()
	content, err := io.ReadAll(io.LimitReader(body, largestAnswer))
	if err != nil {
		return c.failure(err)
	}
	return loader.WriteVersion(folder, wanted.Target.Loader, content)
}

func (c Client) addressOf(parts ...string) string {
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return c.address + "/versions/loader/" + strings.Join(parts, "/")
}

func (c Client) failure(err error) error {
	return addon.ProviderError{Provider: c.title, Cause: err}
}
