package github_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/github"
	"github.com/3nderXP/elo/internal/update"
)

const repository = "3nderXP/elo"

// recentReleases is what GitHub answers, without the notes.
const recentReleases = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom" xmlns:media="http://search.yahoo.com/mrss/" xml:lang="en-US">
  <link type="text/html" rel="alternate" href="https://github.com/3nderXP/elo/releases"/>
  <title>Release notes from elo</title>
  <entry>
    <id>tag:github.com,2008:Repository/1/v1.1.0-beta.1</id>
    <link rel="alternate" type="text/html" href="https://github.com/3nderXP/elo/releases/tag/v1.1.0-beta.1"/>
    <title>v1.1.0-beta.1</title>
    <content type="html">&lt;p&gt;Notes&lt;/p&gt;</content>
  </entry>
  <entry>
    <link rel="alternate" type="text/html" href="https://github.com/3nderXP/elo/releases/tag/v1.0.0%2Bbuild"/>
  </entry>
</feed>`

func newReleases(t *testing.T, newest string) github.Releases {
	t.Helper()
	pages := http.NewServeMux()
	pages.HandleFunc("/3nderXP/elo/releases/latest", func(response http.ResponseWriter, request *http.Request) {
		http.Redirect(response, request, newest, http.StatusFound)
	})
	pages.HandleFunc("/3nderXP/elo/releases/{$}", func(http.ResponseWriter, *http.Request) {})
	pages.HandleFunc("/3nderXP/elo/releases/tag/v1.0.0", func(http.ResponseWriter, *http.Request) {})
	pages.HandleFunc("/3nderXP/elo/releases/download/v1.0.0/checksums.txt", func(response http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(response, "content")
	})
	pages.HandleFunc("/3nderXP/elo/raw/v1.0.0/install.sh", func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusInternalServerError)
	})
	pages.HandleFunc("/3nderXP/elo/releases.atom", func(response http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(response, recentReleases)
	})
	pages.HandleFunc("/3nderXP/broken/releases.atom", func(response http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(response, "<html>")
	})
	server := httptest.NewServer(pages)
	t.Cleanup(server.Close)
	return github.NewReleases("test", server.URL)
}

func TestLatest(t *testing.T) {
	latest, err := newReleases(t, "/3nderXP/elo/releases/tag/v1.0.0").Latest(t.Context(), repository)
	if err != nil || latest != "v1.0.0" {
		t.Errorf("got %q, %v", latest, err)
	}
	_, err = newReleases(t, "/3nderXP/elo/releases/").Latest(t.Context(), repository)
	if _, isUnreachable := errors.AsType[update.ReleasesError](err); !isUnreachable {
		t.Errorf("got %v", err)
	}
}

func TestRecent(t *testing.T) {
	releases := newReleases(t, "/")
	recent, err := releases.Recent(t.Context(), repository)
	if want := []string{"v1.1.0-beta.1", "v1.0.0+build"}; err != nil || !slices.Equal(recent, want) {
		t.Errorf("got %q, %v, want %q", recent, err, want)
	}
	for _, other := range []string{"3nderXP/broken", "3nderXP/missing"} {
		_, err := releases.Recent(t.Context(), other)
		if _, isUnreachable := errors.AsType[update.ReleasesError](err); !isUnreachable {
			t.Errorf("%s: got %v", other, err)
		}
	}
}

func TestDownload(t *testing.T) {
	releases := newReleases(t, "/")
	var content strings.Builder
	if err := releases.Download(t.Context(), repository, "v1.0.0", "checksums.txt", &content); err != nil || content.String() != "content" {
		t.Errorf("got %q, %v", content.String(), err)
	}
	err := releases.Download(t.Context(), repository, "v2.0.0", "checksums.txt", &content)
	if _, isMissing := errors.AsType[update.FileMissingError](err); !isMissing {
		t.Errorf("got %v", err)
	}
	err = releases.Script(t.Context(), repository, "v1.0.0", &content)
	if _, isUnreachable := errors.AsType[update.ReleasesError](err); !isUnreachable {
		t.Errorf("got %v", err)
	}
}
