package github_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/github"
)

func TestGiftComesFromItsBranch(t *testing.T) {
	pages := http.NewServeMux()
	pages.HandleFunc("/3nderXP/elo/raw/gifts/abc", func(response http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(response, "wrapped")
	})
	pages.HandleFunc("/3nderXP/elo/raw/gifts/broken", func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusInternalServerError)
	})
	server := httptest.NewServer(pages)
	defer server.Close()
	gifts := github.NewGifts("test", server.URL)

	if content, err := gifts.Take(t.Context(), "abc"); err != nil || string(content) != "wrapped" {
		t.Errorf("got %q, %v", content, err)
	}
	if _, err := gifts.Take(t.Context(), "missing"); !errors.Is(err, gift.UnknownCodeError{}) {
		t.Errorf("got %v", err)
	}
	if _, err := gifts.Take(t.Context(), "broken"); !isUnreachable(err) {
		t.Errorf("got %v", err)
	}
	server.Close()
	if _, err := gifts.Take(t.Context(), "abc"); !isUnreachable(err) {
		t.Errorf("without a server: got %v", err)
	}
}

func isUnreachable(err error) bool {
	_, matches := errors.AsType[gift.ShelfError](err)
	return matches
}
