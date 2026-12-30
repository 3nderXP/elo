package modrinth_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/modrinth"
)

// serve answers with a body and records the last request.
func serve(t *testing.T, status int, body string) (modrinth.Client, *http.Request) {
	t.Helper()
	last := new(http.Request)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		*last = *request
		writer.WriteHeader(status)
		writer.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return modrinth.NewClient("v1.2.3", server.URL), last
}

func TestSearchFiltersByFacets(t *testing.T) {
	client, last := serve(t, http.StatusOK, `{"total_hits":7,"hits":[
		{"project_id":"AAAA","slug":"sodium","project_type":"mod","title":"Sodium\u001b[31m\nmod","downloads":42}]}`)
	page, err := client.Search(t.Context(), addon.Query{
		Text: "so dium", Type: addon.Mod, Limit: 5, Offset: 10, Order: addon.ByFollowers,
		Needs: addon.Needs{MinecraftVersion: "1.21.1", Loader: "fabric"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := addon.Page{Total: 7, Results: []addon.Result{{
		Project:   addon.Project{ID: "AAAA", Slug: "sodium", Name: "Sodium[31mmod", Type: addon.Mod},
		Downloads: 42,
	}}}
	if !reflect.DeepEqual(page, want) {
		t.Errorf("page is %+v, want %+v", page, want)
	}
	query := last.URL.Query()
	if got := query.Get("facets"); got != `[["project_type:mod"],["versions:1.21.1"],["categories:fabric"]]` {
		t.Errorf("facets are %s", got)
	}
	if got := query.Get("index"); got != "follows" {
		t.Errorf("sorted by %s", got)
	}
	if query.Get("query") != "so dium" || query.Get("limit") != "5" || query.Get("offset") != "10" {
		t.Errorf("query is %v", query)
	}
	if agent := last.Header.Get("User-Agent"); !strings.Contains(agent, "elo/v1.2.3") {
		t.Errorf("user agent is %q", agent)
	}
}

func TestSearchCanBeOnlyForSomeProjects(t *testing.T) {
	client, last := serve(t, http.StatusOK, `{"total_hits":0,"hits":[]}`)
	query := addon.Query{Type: addon.Modpack, Only: []string{"AAAA", "BBBB"}, Needs: addon.Needs{MinecraftVersion: "1.21.1"}, Limit: 5}
	if _, err := client.Search(t.Context(), query); err != nil {
		t.Fatal(err)
	}
	if got := last.URL.Query().Get("facets"); got != `[["project_id:AAAA","project_id:BBBB"],["project_type:modpack"],["versions:1.21.1"]]` {
		t.Errorf("facets are %s", got)
	}
}

// A search has only small pictures. The project has large ones, and the order that its author wants.
func TestPicturesStartWithTheOneThatTheAuthorPrefers(t *testing.T) {
	client, _ := serve(t, http.StatusOK, `{"total_hits":1,"hits":[
		{"project_id":"AAAA","featured_gallery":"https://x/best.webp","gallery":["https://x/other.webp"]},{"project_id":"BBBB"}]}`)
	page, err := client.Search(t.Context(), addon.Query{Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	want := []addon.Picture{
		{Address: "https://x/best.webp", Preview: "https://x/best.webp"}, {Address: "https://x/other.webp", Preview: "https://x/other.webp"},
	}
	if got := page.Results[0].Pictures; !slices.Equal(got, want) || page.Results[1].Pictures != nil {
		t.Errorf("found %+v and %+v, want %+v", got, page.Results[1].Pictures, want)
	}

	client, _ = serve(t, http.StatusOK, `[{"id":"AAAA","gallery":[
		{"url":"https://x/2.webp","ordering":2,"title":"Second"},{"url":"https://x/1.webp","ordering":1},
		{"url":"https://x/best.webp","raw_url":"https://x/best.png","featured":true,"ordering":9,"title":"Best\nview","description":"At night"}]}]`)
	projects, err := client.Projects(t.Context(), []string{"AAAA"})
	if err != nil {
		t.Fatal(err)
	}
	want = []addon.Picture{
		{Address: "https://x/best.png", Preview: "https://x/best.webp", Title: "Bestview", Description: "At night"},
		{Address: "https://x/1.webp", Preview: "https://x/1.webp"}, {Address: "https://x/2.webp", Preview: "https://x/2.webp", Title: "Second"},
	}
	if got := projects[0].Pictures; !slices.Equal(got, want) {
		t.Errorf("the project has %+v, want %+v", got, want)
	}
}

func TestReleaseHasThePrimaryFileAndRequiredDependencies(t *testing.T) {
	client, last := serve(t, http.StatusOK, `[{"id":"V1","project_id":"AAAA","version_number":"1.0","loaders":["fabric"],
		"version_type":"beta","date_published":"2026-01-02T03:04:05Z","game_versions":["1.21.1"],
		"changelog":"# News\u001b[31m\r\n  - faster\n",
		"files":[{"url":"https://x/sources.jar","filename":"sources.jar","primary":false,"hashes":{"sha512":"aa"}},
		         {"url":"https://x/mod.jar","filename":"mod.jar","size":7,"primary":true,"hashes":{"sha512":"bb"}}],
		"dependencies":[{"project_id":"BBBB","version_id":null,"dependency_type":"required"},
		                {"project_id":null,"version_id":"V2","dependency_type":"required"},
		                {"project_id":null,"version_id":null,"dependency_type":"required"},
		                {"project_id":"CCCC","version_id":null,"dependency_type":"optional"},
		                {"project_id":"DDDD","version_id":null,"dependency_type":"incompatible"},
		                {"project_id":"EEEE","version_id":null,"dependency_type":"embedded"}]}]`)
	releases, err := client.CompatibleReleases(t.Context(), addon.Project{ID: "AAAA"}, addon.Needs{MinecraftVersion: "1.21.1"})
	if err != nil {
		t.Fatal(err)
	}
	want := []addon.Release{{
		ID: "V1", ProjectID: "AAAA", Number: "1.0", Loaders: []string{"fabric"},
		Channel: addon.Beta, PublishedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Changelog: "# News[31m\n  - faster", MinecraftVersions: []string{"1.21.1"},
		File:         addon.RemoteFile{Name: "mod.jar", Address: "https://x/mod.jar", SHA512: "bb", Size: 7},
		Dependencies: []addon.Dependency{{ProjectID: "BBBB"}, {ReleaseID: "V2"}},
		Optional:     []addon.Dependency{{ProjectID: "CCCC"}},
		Incompatible: []addon.Dependency{{ProjectID: "DDDD"}},
		Embedded:     []addon.Dependency{{ProjectID: "EEEE"}},
	}}
	if !reflect.DeepEqual(releases, want) {
		t.Errorf("releases are %+v, want %+v", releases, want)
	}
	if last.URL.Path != "/project/AAAA/version" || last.URL.Query().Get("game_versions") != `["1.21.1"]` {
		t.Errorf("address is %s", last.URL)
	}
}

func TestMissingProject(t *testing.T) {
	client, _ := serve(t, http.StatusNotFound, "")
	_, err := client.Project(t.Context(), "nothing")
	if _, ok := errors.AsType[addon.ProjectNotFoundError](err); !ok {
		t.Errorf("error is %v", err)
	}
}

func TestFailuresTellTheProvider(t *testing.T) {
	for name, answer := range map[string]struct {
		status int
		body   string
	}{
		"error":    {http.StatusInternalServerError, ""},
		"not json": {http.StatusOK, "<html>"},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := serve(t, answer.status, answer.body)
			_, err := client.Releases(t.Context(), []string{"V1"})
			if _, ok := errors.AsType[addon.ProviderError](err); !ok {
				t.Errorf("error is %v", err)
			}
		})
	}
}

func TestPartOfAFile(t *testing.T) {
	const content = "0123456789"
	for name, answer := range map[string]http.HandlerFunc{
		"server with parts": func(writer http.ResponseWriter, request *http.Request) {
			http.ServeContent(writer, request, "mod.jar", time.Time{}, strings.NewReader(content))
		},
		"server without parts": func(writer http.ResponseWriter, _ *http.Request) { io.WriteString(writer, content) },
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(answer)
			defer server.Close()
			part, err := modrinth.NewClient("v1", server.URL).ReadPart(t.Context(), server.URL+"/mod.jar", 3, 4)
			if err != nil || string(part) != "3456" {
				t.Errorf("part is %q, %v", part, err)
			}
		})
	}
}

func TestDownloadRefusesAnInsecureAddress(t *testing.T) {
	insecure := httptest.NewServer(http.NotFoundHandler())
	defer insecure.Close()
	client := modrinth.NewClient("v1.2.3", modrinth.Address)
	var content bytes.Buffer
	if err := client.Download(t.Context(), insecure.URL+"/mod.jar", &content); err == nil || !strings.Contains(err.Error(), "insecure") {
		t.Errorf("error is %v", err)
	}
}

func TestSilentConnectionIsAbandoned(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/half.jar" {
			writer.Write([]byte("half"))
			writer.(http.Flusher).Flush()
		}
		<-request.Context().Done()
	}))
	defer server.Close()
	client := modrinth.NewClient("v1.2.3", server.URL).WithPatience(50 * time.Millisecond)
	for name, call := range map[string]func() error{
		"before the answer": func() error { _, err := client.Project(t.Context(), "sodium"); return err },
		"in the middle":     func() error { return client.Download(t.Context(), server.URL+"/half.jar", io.Discard) },
	} {
		err := call()
		if err == nil || errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "stopped sending") {
			t.Errorf("%s: error is %v", name, err)
		}
	}
}

type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errors.New("no space left on device") }

func TestFullDiskIsNotBlamedOnTheProvider(t *testing.T) {
	client, last := serve(t, http.StatusOK, "content")
	_, _ = client.Project(t.Context(), "sodium")
	err := client.Download(t.Context(), "http://"+last.Host+"/mod.jar", fullDisk{})
	if _, blamed := errors.AsType[addon.ProviderError](err); err == nil || blamed {
		t.Errorf("error is %v", err)
	}
}

func TestRequestIsRepeatedAfterTheRateLimit(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests++
		if requests == 1 {
			writer.Header().Set("X-Ratelimit-Reset", "0")
			writer.WriteHeader(http.StatusTooManyRequests)
			return
		}
		writer.Write([]byte(`{"id": "sodium01"}`))
	}))
	defer server.Close()
	project, err := modrinth.NewClient("v1.2.3", server.URL).Project(t.Context(), "sodium")
	if err != nil || project.ID != "sodium01" || requests != 2 {
		t.Errorf("project %v, %v after %d requests", project, err, requests)
	}
}

func TestRateLimitDoesNotWaitForever(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests++
		writer.Header().Set("X-Ratelimit-Reset", "0")
		writer.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	_, err := modrinth.NewClient("v1.2.3", server.URL).Project(t.Context(), "sodium")
	if _, blamed := errors.AsType[addon.ProviderError](err); !blamed || requests != 3 {
		t.Errorf("error is %v after %d requests", err, requests)
	}
}

func TestInterruptionEndsTheWait(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("X-Ratelimit-Reset", "60")
		writer.WriteHeader(http.StatusTooManyRequests)
		time.AfterFunc(20*time.Millisecond, cancel)
	}))
	defer server.Close()
	_, err := modrinth.NewClient("v1.2.3", server.URL).Project(ctx, "sodium")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error is %v", err)
	}
}
