package github_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/github"
)

func TestPhotoOfAnAccountIsDownloaded(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(answer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/somebody.png" {
			http.NotFound(answer, request)
			return
		}
		_, _ = answer.Write([]byte("photo"))
	}))
	defer server.Close()
	accounts := github.NewAccounts("test", server.URL)
	found, err := accounts.Projects(t.Context(), []string{"somebody", "nobody"})
	if err != nil || len(found) != 2 {
		t.Fatalf("got %+v, %v", found, err)
	}
	var photo strings.Builder
	if err := accounts.Download(t.Context(), found[0].IconAddress, &photo); err != nil || photo.String() != "photo" {
		t.Errorf("got %q, %v", photo.String(), err)
	}
	if err := accounts.Download(t.Context(), found[1].IconAddress, &photo); err == nil {
		t.Error("an account without a photo is not an error")
	}
}
