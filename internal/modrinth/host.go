package modrinth

import (
	"net/url"
	"regexp"
	"slices"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/modpack"
)

const fileHost = "cdn.modrinth.com"

// The modpack format allows only these hosts.
// https://support.modrinth.com/en/articles/8802351-modrinth-modpack-format-mrpack
var trustedHosts = []string{fileHost, "github.com", "raw.githubusercontent.com", "gitlab.com"}

var filePath = regexp.MustCompile("^/data/([A-Za-z0-9_-]+)/versions/([A-Za-z0-9_-]+)/")

// Trusts also accepts the address of the API when it is not the official one.
func (c Client) Trusts(address string) bool {
	parsed, err := url.Parse(address)
	if err != nil || parsed.User != nil {
		return false
	}
	return c.isOwn(parsed) || (parsed.Scheme == "https" && slices.Contains(trustedHosts, parsed.Host))
}

func (c Client) isOwn(address *url.URL) bool {
	own, err := url.Parse(c.address)
	return err == nil && c.address != Address && own.Scheme == address.Scheme && own.Host == address.Host
}

// Origin finds the project and the release in the address of a file.
func (c Client) Origin(address string) (modpack.Origin, bool) {
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Host != fileHost && !c.isOwn(parsed)) {
		return modpack.Origin{}, false
	}
	match := filePath.FindStringSubmatch(parsed.Path)
	if match == nil {
		return modpack.Origin{}, false
	}
	return modpack.Origin{Key: addon.NewKey(Name, match[1]), Project: match[1], Release: match[2]}, true
}
