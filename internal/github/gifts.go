package github

import (
	"context"
	"io"
	"net/http"

	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/update"
	"github.com/3nderXP/elo/internal/web"
)

const (
	// GiftsBranch has only wrapped gifts, apart from the code.
	GiftsBranch = "gifts"

	largestGift = 1 << 20
)

// Gifts implements gift.Shelf.
type Gifts struct {
	address string
	web     web.Client
}

// NewGifts uses another address in tests.
func NewGifts(version, address string) Gifts {
	return Gifts{address: address, web: web.Client{UserAgent: "elo/" + version, Patience: web.Patience}}
}

func (g Gifts) Take(ctx context.Context, name string) ([]byte, error) {
	response, err := g.web.Get(ctx, g.address+"/"+update.DefaultRepository+"/raw/"+GiftsBranch+"/"+name)
	if err != nil {
		return nil, gift.ShelfError{Cause: err}
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil, gift.UnknownCodeError{}
	}
	if response.StatusCode != http.StatusOK {
		return nil, gift.ShelfError{Cause: web.StatusError{Code: response.StatusCode}}
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, largestGift))
	if err != nil {
		return nil, gift.ShelfError{Cause: err}
	}
	return content, nil
}
