package ftb

import (
	"context"
	"errors"
	"net/url"
	"path"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
)

// The files are also at CurseForge, which only gives them to who has a key.
var trustedHosts = []string{"files.feed-the-beast.com", "cdn.feed-the-beast.com"}

var loaders = map[string]instance.Loader{
	"": instance.Vanilla, "fabric": "fabric", "forge": "forge", "neoforge": "neoforge", "quilt": "quilt",
}

var errUnknownLoader = errors.New("unknown mod loader")

type contents struct {
	Targets targets `json:"targets"`
	Files   []file  `json:"files"`
}

type file struct {
	Folder  string   `json:"path"`
	Name    string   `json:"name"`
	Address string   `json:"url"`
	Mirrors []string `json:"mirrors"`
	Size    int64    `json:"size"`
	Hashes  struct {
		SHA512 string `json:"sha512"`
	} `json:"hashes"`
	IsOptional  bool `json:"optional"`
	IsForServer bool `json:"serveronly"`
}

// List returns every file that the game needs.
func (c Client) List(ctx context.Context, release string) (modpack.Listing, error) {
	var answer contents
	if err := c.read(ctx, parseRelease(release).endpoint(), &answer); err != nil {
		return modpack.Listing{}, err
	}
	loader, isKnown := loaders[answer.Targets.loader().Name]
	if !isKnown {
		return modpack.Listing{}, failure(errUnknownLoader)
	}
	listing := modpack.Listing{
		Target:        instance.Target{Version: instance.MinecraftVersion(answer.Targets.game().Version), Loader: loader},
		LoaderVersion: answer.Targets.loader().Version,
	}
	for _, listed := range answer.Files {
		if !listed.IsForServer {
			listing.Files = append(listing.Files, listed.listed())
		}
	}
	return listing, nil
}

func (f file) listed() modpack.ListedFile {
	return modpack.ListedFile{
		Path:       path.Join(f.Folder, f.Name),
		SHA512:     f.Hashes.SHA512,
		Size:       f.Size,
		Addresses:  append([]string{f.Address}, f.Mirrors...),
		IsOptional: f.IsOptional,
	}
}

// Trusts also accepts the address of the API when it is not the official one.
func (c Client) Trusts(address string) bool {
	parsed, err := url.Parse(address)
	if err != nil || parsed.User != nil {
		return false
	}
	own, err := url.Parse(c.address)
	isOwn := err == nil && c.address != Address && own.Scheme == parsed.Scheme && own.Host == parsed.Host
	return isOwn || (parsed.Scheme == "https" && slices.Contains(trustedHosts, parsed.Host))
}

// Origin finds nothing, because an address does not tell the project of a file.
func (c Client) Origin(string) (modpack.Origin, bool) { return modpack.Origin{}, false }
