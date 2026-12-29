package github

import (
	"context"
	"errors"
	"io"
	"net/url"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/web"
)

// AccountsName is the provider in the keys of the accounts.
const AccountsName = "github"

// Accounts implements icon.Catalog with the photos that people show on their accounts.
type Accounts struct {
	address string
	web     web.Client
}

// NewAccounts uses another address in tests.
func NewAccounts(version, address string) Accounts {
	return Accounts{address: address, web: web.NewClient(version)}
}

// Projects asks nothing, because the address of a photo comes from the name.
func (a Accounts) Projects(_ context.Context, names []string) ([]addon.Project, error) {
	accounts := make([]addon.Project, len(names))
	for i, name := range names {
		accounts[i] = addon.Project{ID: name, Slug: name, Name: name, IconAddress: a.address + "/" + url.PathEscape(name) + ".png?size=128"}
	}
	return accounts, nil
}

func (a Accounts) Download(ctx context.Context, address string, destination io.Writer) error {
	connection, output := a.web.Download(ctx, address, a.address, destination)
	return errors.Join(connection, output)
}
