// Package github reads the published versions of Elo.
package github

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/3nderXP/elo/internal/update"
	"github.com/3nderXP/elo/internal/web"
)

const (
	Address = "https://github.com"

	installScript = "install.sh"
)

var errNoRelease = errors.New("there is no published release")

// Releases implements update.Releases. It uses only public pages, because the API limits
// how many times each address may ask.
type Releases struct {
	address string
	web     web.Client
}

// NewReleases uses another address in tests.
func NewReleases(version, address string) Releases {
	return Releases{address: address, web: web.Client{UserAgent: "elo/" + version, Patience: web.Patience}}
}

// Latest follows the redirect to the page of the newest stable release.
func (r Releases) Latest(ctx context.Context, repository string) (string, error) {
	response, err := r.web.Get(ctx, r.address+"/"+repository+"/releases/latest")
	if err != nil {
		return "", update.ReleasesError{Cause: err}
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", update.ReleasesError{Cause: web.StatusError{Code: response.StatusCode}}
	}
	_, tag, isRelease := strings.Cut(response.Request.URL.Path, "/releases/tag/")
	if !isRelease {
		return "", update.ReleasesError{Cause: errNoRelease}
	}
	return tag, nil
}

func (r Releases) Download(ctx context.Context, repository string, version update.Version, file string, destination io.Writer) error {
	address := r.address + "/" + repository + "/releases/download/" + string(version) + "/" + file
	return r.fetch(ctx, address, update.FileMissingError{Version: version, File: file}, destination)
}

func (r Releases) Script(ctx context.Context, repository string, version update.Version, destination io.Writer) error {
	address := r.address + "/" + repository + "/raw/" + string(version) + "/" + installScript
	return r.fetch(ctx, address, update.FileMissingError{Version: version, File: installScript}, destination)
}

func (r Releases) fetch(ctx context.Context, address string, missing error, destination io.Writer) error {
	response, err := r.web.Get(ctx, address)
	if err != nil {
		return update.ReleasesError{Cause: err}
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return missing
	}
	if response.StatusCode != http.StatusOK {
		return update.ReleasesError{Cause: web.StatusError{Code: response.StatusCode}}
	}
	connection, output := web.Copy(destination, response.Body)
	if connection != nil {
		return update.ReleasesError{Cause: connection}
	}
	return output
}
