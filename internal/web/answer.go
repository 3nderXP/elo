package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
)

// Open returns the content at an address.
func (c Client) Open(ctx context.Context, address string) (io.ReadCloser, error) {
	return Ask(ctx, func() (*http.Response, error) { return c.Get(ctx, address) })
}

// Ask waits and asks again when the server wants fewer requests.
func Ask(ctx context.Context, send func() (*http.Response, error)) (io.ReadCloser, error) {
	for range mostWaits {
		body, err := answerOf(send())
		limit, limited := errors.AsType[rateLimitError](err)
		if !limited {
			return body, err
		}
		if err := wait(ctx, limit.reset); err != nil {
			return nil, err
		}
	}
	return answerOf(send())
}

func answerOf(response *http.Response, err error) (io.ReadCloser, error) {
	if err != nil {
		return nil, err
	}
	if response.StatusCode == http.StatusTooManyRequests {
		return nil, errors.Join(rateLimitError{reset: resetOf(response.Header)}, response.Body.Close())
	}
	if response.StatusCode != http.StatusOK {
		return nil, errors.Join(StatusError{Code: response.StatusCode}, response.Body.Close())
	}
	return response.Body, nil
}

// IsNotFound tells whether a server answered that it does not have something.
func IsNotFound(err error) bool {
	status, ok := errors.AsType[StatusError](err)
	return ok && status.Code == http.StatusNotFound
}

// Decode reads JSON, and closes it.
func Decode(body io.ReadCloser, largest int64, answer any) error {
	defer body.Close()
	return json.NewDecoder(io.LimitReader(body, largest)).Decode(answer)
}

// Download copies what is at an address with at least the protection of another one. It
// tells a broken connection apart from a problem at the destination, such as a full disk.
func (c Client) Download(ctx context.Context, address, trusted string, destination io.Writer) (connection, output error) {
	if !IsAsSafeAs(address, trusted) {
		return InsecureAddressError{Address: address}, nil
	}
	body, err := c.Open(ctx, address)
	if err != nil {
		return err, nil
	}
	defer body.Close()
	return Copy(destination, body)
}

// IsAsSafeAs compares how two addresses are protected on the way.
func IsAsSafeAs(address, trusted string) bool { return schemeOf(address) == schemeOf(trusted) }

func schemeOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return parsed.Scheme
}
