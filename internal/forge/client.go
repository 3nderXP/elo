// Package forge installs Forge and NeoForge with the installers that they publish. NeoForge came from
// Forge, and both publish in the same way.
package forge

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/web"
)

const (
	// Address and NeoForgeAddress are repositories of Maven.
	Address         = "https://maven.minecraftforge.net"
	NeoForgeAddress = "https://maven.neoforged.net/releases"
	// RecommendationsAddress tells which releases of Forge are the recommended ones.
	RecommendationsAddress = "https://files.minecraftforge.net"

	// The list of every version of Forge has less than 1 MB.
	largestAnswer = 16 << 20
)

// Java runs a program that came as a .jar. It fails with loader.ErrNoJava when there is no Java.
type Java interface {
	Run(ctx context.Context, folder string, arguments ...string) error
}

// Client implements loader.Publisher.
type Client struct {
	title      string
	address    string
	projectFor func(instance.MinecraftVersion) project
	// recommendations is empty when the version already tells which releases are stable.
	recommendations string
	web             web.Client
	java            Java
}

// NewClient answers from other addresses in tests.
func NewClient(version, address, recommendations string, java Java) Client {
	return Client{title: "Forge", address: address, projectFor: forgeFor, recommendations: recommendations, web: web.NewClient(version), java: java}
}

func NewNeoForgeClient(version, address string, java Java) Client {
	return Client{title: "NeoForge", address: address, projectFor: neoForgeFor, web: web.NewClient(version), java: java}
}

func (c Client) Prepare(ctx context.Context, wanted loader.Wanted, folder string, report func(loader.Stage)) error {
	found, err := c.published(ctx, wanted.Target.Version)
	if err != nil {
		return err
	}
	position := slices.IndexFunc(found, func(one published) bool { return one.Version == wanted.Release })
	if position < 0 {
		return loader.NoReleaseError{Wanted: wanted}
	}
	// The installer writes a log beside it.
	temporary, err := os.MkdirTemp("", "elo-forge-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temporary)
	path := filepath.Join(temporary, "installer.jar")
	if err := c.download(ctx, found[position].installer(), path); err != nil {
		if web.IsNotFound(err) {
			return loader.TooOldError{Wanted: wanted}
		}
		return err
	}
	return installer{path: path, wanted: wanted, java: c.java}.installIn(ctx, folder, report)
}

func (c Client) download(ctx context.Context, name, path string) error {
	address := c.address + "/" + name
	expected, err := c.checksum(ctx, address+".sha512")
	if err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	hash := sha512.New()
	connection, output := c.web.Download(ctx, address, c.address, io.MultiWriter(file, hash))
	if err := errors.Join(output, file.Close()); err != nil {
		return err
	}
	if connection != nil {
		return c.failure(connection)
	}
	if !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), expected) {
		return addon.CorruptDownloadError{Name: filepath.Base(name)}
	}
	return nil
}

func (c Client) checksum(ctx context.Context, address string) (string, error) {
	body, err := c.web.Open(ctx, address)
	if err != nil {
		return "", c.failure(err)
	}
	defer body.Close()
	content, err := io.ReadAll(io.LimitReader(body, 4*sha512.Size))
	if err != nil {
		return "", c.failure(err)
	}
	return strings.TrimSpace(string(content)), nil
}

func (c Client) failure(err error) error {
	return addon.ProviderError{Provider: c.title, Cause: err}
}
