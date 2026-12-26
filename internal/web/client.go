// Package web downloads from the internet in the way that every service needs.
package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	Patience      = 30 * time.Second
	mostRedirects = 10
)

type Client struct {
	// UserAgent identifies Elo, which some services require.
	UserAgent string
	// Patience is how long a server may stay silent.
	Patience time.Duration
}

// NewClient tells who asks and where the code is, which Modrinth requires and Feed The
// Beast wants.
func NewClient(version string) Client {
	return Client{UserAgent: "3nderXP/elo/" + version + " (https://github.com/3nderXP/elo)", Patience: Patience}
}

var transport = &http.Client{CheckRedirect: refuseWeakerRedirect}

type StatusError struct{ Code int }

func (e StatusError) Error() string {
	return fmt.Sprintf("HTTP %d %s", e.Code, http.StatusText(e.Code))
}

type InsecureAddressError struct{ Address string }

func (e InsecureAddressError) Error() string { return "insecure address: " + e.Address }

func refuseWeakerRedirect(request *http.Request, previous []*http.Request) error {
	if previous[0].URL.Scheme == "https" && request.URL.Scheme != "https" {
		return InsecureAddressError{Address: request.URL.String()}
	}
	if len(previous) >= mostRedirects {
		return http.ErrUseLastResponse
	}
	return nil
}

// Get returns any answer, whatever its status. The caller closes its body.
func (c Client) Get(ctx context.Context, address string) (*http.Response, error) {
	return c.send(ctx, http.MethodGet, address, nil, "")
}

// GetPart returns an answer whose body starts at the offset, also when the server ignores
// the request for a part. The body may be longer than the length.
func (c Client) GetPart(ctx context.Context, address string, offset, length int64) (*http.Response, error) {
	part := fmt.Sprintf("bytes=%d-%d", offset, offset+length-1)
	response, err := c.send(ctx, http.MethodGet, address, nil, part)
	if err != nil {
		return nil, err
	}
	switch response.StatusCode {
	case http.StatusPartialContent:
		response.StatusCode = http.StatusOK
	case http.StatusOK:
		if _, err := io.CopyN(io.Discard, response.Body, offset); err != nil {
			return nil, errors.Join(err, response.Body.Close())
		}
	}
	return response, nil
}

// PostJSON returns any answer too.
func (c Client) PostJSON(ctx context.Context, address string, content []byte) (*http.Response, error) {
	return c.send(ctx, http.MethodPost, address, content, "")
}

func (c Client) send(ctx context.Context, method, address string, content []byte, part string) (*http.Response, error) {
	watched, watch := watchSilence(ctx, c.Patience)
	request, err := http.NewRequestWithContext(watched, method, address, bytes.NewReader(content))
	if err != nil {
		watch.stop()
		return nil, err
	}
	request.Header.Set("User-Agent", c.UserAgent)
	if content != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if part != "" {
		request.Header.Set("Range", part)
	}
	response, err := transport.Do(request)
	if err != nil {
		err = watch.explain(err)
		watch.stop()
		return nil, err
	}
	watch.body, response.Body = response.Body, watch
	return response, nil
}

// Copy tells a broken connection apart from a problem at the destination, such as a full
// disk.
func Copy(destination io.Writer, body io.Reader) (connection, output error) {
	recorded := &recordingWriter{destination: destination}
	_, err := io.Copy(recorded, body)
	if recorded.err != nil {
		return nil, recorded.err
	}
	return err, nil
}

type recordingWriter struct {
	destination io.Writer
	err         error
}

func (w *recordingWriter) Write(content []byte) (int, error) {
	count, err := w.destination.Write(content)
	w.err = err
	return count, err
}
