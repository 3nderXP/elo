package modpack

import (
	"context"
	"strings"
	"unicode"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
)

// Lister is a provider whose modpacks have no archive, only a list of files.
type Lister interface {
	Host
	List(ctx context.Context, release string) (Listing, error)
}

// Listing is what a provider tells about a release of a modpack.
type Listing struct {
	Target        instance.Target
	LoaderVersion string
	Files         []ListedFile
}

type ListedFile struct {
	Path   string
	SHA512 string
	Size   int64
	// Addresses may have some that the host does not trust, which are not used.
	Addresses  []string
	IsOptional bool
}

func (m Manager) fetchListing(ctx context.Context, lister Lister, found addon.Found) (Pack, error) {
	listing, err := lister.List(ctx, found.Release.ID)
	if err != nil {
		return Pack{}, err
	}
	pack, err := listing.pack(lister)
	pack.Name, pack.Version = found.Project.Name, found.Release.Number
	return pack, err
}

// pack checks everything before any of it is used. What belongs to the launcher is left
// out, because these lists come from complete folders of the game.
func (l Listing) pack(host Host) (Pack, error) {
	if !isPrintable(string(l.Target.Version)) || strings.ContainsFunc(l.LoaderVersion, unicode.IsControl) {
		return Pack{}, InvalidListingError{}
	}
	pack := Pack{Target: l.Target, LoaderVersion: l.LoaderVersion, host: host}
	hashes := map[string]string{}
	for _, listed := range l.Files {
		file, err := listed.file(host)
		if err != nil {
			return Pack{}, err
		}
		if !isManaged(file.Path) {
			pack.Ignored = appendMissing(pack.Ignored, rootOf(file.Path))
			continue
		}
		folded := strings.ToLower(file.Path)
		hash, repeats := hashes[folded]
		if repeats && hash != file.sha512 {
			return Pack{}, CollisionError{Paths: []string{file.Path}}
		}
		// Some disks cannot have two names that differ only by letter case.
		if repeats {
			continue
		}
		hashes[folded] = file.sha512
		pack.Files = append(pack.Files, file)
	}
	return pack, nil
}

func (l ListedFile) file(host Host) (File, error) {
	if !isSafe(l.Path) {
		return File{}, UnsafePathError{Path: l.Path}
	}
	if !validHash.MatchString(l.SHA512) || l.Size < 0 || len(l.Addresses) == 0 {
		return File{}, InvalidListingError{}
	}
	file := File{Path: l.Path, IsOptional: l.IsOptional, sha512: strings.ToLower(l.SHA512), size: l.Size}
	for _, address := range l.Addresses {
		if host.Trusts(address) {
			file.addresses = append(file.addresses, address)
		}
	}
	if len(file.addresses) == 0 {
		return File{}, UntrustedAddressError{Address: l.Addresses[0]}
	}
	return file, nil
}
