package ftb_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/ftb"
	"github.com/3nderXP/elo/internal/modpack"
)

// site has an answer for each endpoint, and counts the questions about it.
type site struct {
	answers map[string]string
	mutex   sync.Mutex
	asked   map[string]int
	now     time.Time
}

func (s *site) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	endpoint := strings.TrimPrefix(request.URL.RequestURI(), "/public/modpack/")
	s.asked[endpoint]++
	answer, found := s.answers[endpoint]
	if !found {
		writer.WriteHeader(http.StatusNotFound)
	}
	writer.Write([]byte(answer))
}

func newSite(t *testing.T, answers map[string]string) (*site, ftb.Client) {
	t.Helper()
	created := &site{answers: answers, asked: map[string]int{}}
	server := httptest.NewServer(created)
	t.Cleanup(server.Close)
	return created, ftb.NewClient("v1.2.3", server.URL, func() time.Time { return created.now })
}

const (
	stone = `{"id":100,"name":"Stone\u001b[31m Block","slug":"stone-block","synopsis":"Under the ground.","installs":7,
		"art":[{"type":"splash","url":"https://x/wide.png"},{"type":"square","url":"https://x/icon.png"}],
		"versions":[
			{"id":9,"name":"1.0","type":"release","released":100,"targets":[
				{"type":"game","name":"minecraft","version":"1.18.2"},{"type":"modloader","name":"forge","version":"40.1"}]},
			{"id":12,"name":"2.0","type":"beta","released":300,"targets":[
				{"type":"game","name":"minecraft","version":"1.21.1"},{"type":"modloader","name":"neoforge","version":"21.1"}]},
			{"id":11,"name":"1.1","type":"archived","released":200,"targets":[
				{"type":"game","name":"minecraft","version":"1.18.2"},{"type":"modloader","name":"forge","version":"40.2"}]},
			{"id":13,"name":"3.0","type":"release","released":400,"private":true,"targets":[
				{"type":"game","name":"minecraft","version":"1.21.1"}]}]}`
	sky = `{"id":35,"name":"Sky","slug":"sky","description":"In the air.","installs":3,"versions":[
		{"id":1,"name":"1.0","type":"release","released":1,"targets":[{"type":"game","name":"minecraft","version":"1.12.2"}]}]}`
	secret = `{"id":8,"name":"Secret","slug":"secret","private":true,"versions":[]}`
)

func catalog() map[string]string {
	return map[string]string{
		"popular/installs/500": `{"packs":[100,35,8]}`,
		"updated/500":          `{"packs":[35,100,8]}`,
		"all":                  `{"packs":[8,35,100]}`,
		"search/500?term=s+k":  `{"packs":[35,900]}`,
		"100":                  stone, "stone-block": stone, "35": sky, "8": secret,
	}
}

func TestPicturesAreOnlyTheScreenshots(t *testing.T) {
	_, client := newSite(t, map[string]string{"7": `{"id":7,"name":"Isles","slug":"isles","art":[
		{"type":"logo","url":"https://x/logo.png"},{"type":"screenshot","url":"https://x/1.png"},{"type":"screenshot","url":"https://x/2.png"}],"versions":[]}`})
	found, err := client.Project(t.Context(), "7")
	if err != nil {
		t.Fatal(err)
	}
	want := []addon.Picture{{Address: "https://x/1.png", Preview: "https://x/1.png"}, {Address: "https://x/2.png", Preview: "https://x/2.png"}}
	if !reflect.DeepEqual(found.Pictures, want) {
		t.Errorf("found %+v, want %+v", found.Pictures, want)
	}
}

func TestSearch(t *testing.T) {
	for name, test := range map[string]struct {
		query addon.Query
		want  []string
		total int
	}{
		"most popular first":  {addon.Query{Type: addon.Modpack, Limit: 2}, []string{"100", "35"}, 3},
		"any type":            {addon.Query{Limit: 1}, []string{"100"}, 3},
		"next page":           {addon.Query{Limit: 1, Offset: 1}, []string{"35"}, 3},
		"after the last page": {addon.Query{Limit: 1, Offset: 9}, nil, 3},
		"updated":             {addon.Query{Limit: 1, Order: addon.ByUpdate}, []string{"35"}, 3},
		"newest":              {addon.Query{Limit: 2, Order: addon.ByCreation}, []string{"100", "35"}, 3},
		"by name":             {addon.Query{Limit: 5, Text: " s k "}, []string{"35"}, 1},
		"only one of them":    {addon.Query{Limit: 5, Only: []string{"35", "7"}}, []string{"35"}, 1},
		"for a version":       {addon.Query{Limit: 5, Needs: addon.Needs{MinecraftVersion: "1.18.2"}}, []string{"100"}, 1},
		"for a loader":        {addon.Query{Limit: 5, Needs: addon.Needs{Loader: "fabric"}}, nil, 0},
	} {
		t.Run(name, func(t *testing.T) {
			_, client := newSite(t, catalog())
			page, err := client.Search(t.Context(), test.query)
			var ids []string
			for _, result := range page.Results {
				ids = append(ids, result.ID)
			}
			if err != nil || !reflect.DeepEqual(ids, test.want) || page.Total != test.total {
				t.Errorf("found %v of %d, %v; want %v of %d", ids, page.Total, err, test.want, test.total)
			}
		})
	}
}

func TestResultIsSafeToShow(t *testing.T) {
	_, client := newSite(t, catalog())
	page, err := client.Search(t.Context(), addon.Query{Limit: 1})
	want := []addon.Result{{
		Project:     addon.Project{ID: "100", Slug: "stone-block", Name: "Stone[31m Block", Type: addon.Modpack, IconAddress: "https://x/icon.png"},
		Description: "Under the ground.", Downloads: 7,
	}}
	if err != nil || !reflect.DeepEqual(page.Results, want) {
		t.Errorf("found %+v, %v", page.Results, err)
	}
}

func TestOnlyModpacksAreHere(t *testing.T) {
	site, client := newSite(t, catalog())
	page, err := client.Search(t.Context(), addon.Query{Type: addon.Mod, Limit: 5})
	if err != nil || page.Total != 0 || len(site.asked) != 0 {
		t.Errorf("found %+v, %v, after asking %v", page, err, site.asked)
	}
}

func TestProjectByIDOrSlug(t *testing.T) {
	_, client := newSite(t, catalog())
	for _, text := range []string{"100", "stone-block"} {
		if found, err := client.Project(t.Context(), text); err != nil || found.ID != "100" {
			t.Errorf("%s is %+v, %v", text, found, err)
		}
	}
	// "all" is an endpoint, and not a modpack.
	for _, text := range []string{"nothing", "secret", "8", "all"} {
		_, err := client.Project(t.Context(), text)
		if _, ok := errors.AsType[addon.ProjectNotFoundError](err); !ok {
			t.Errorf("%s: error is %v", text, err)
		}
	}
	projects, err := client.Projects(t.Context(), []string{"35", "nothing", "8", "100"})
	if err != nil || len(projects) != 2 {
		t.Errorf("found %+v, %v", projects, err)
	}
}

func TestReleasesHaveTheNewestFirst(t *testing.T) {
	_, client := newSite(t, catalog())
	releases, err := client.CompatibleReleases(t.Context(), addon.Project{ID: "100"}, addon.Needs{})
	want := []addon.Release{
		{ID: "100-12", ProjectID: "100", Number: "2.0", Channel: addon.Beta, PublishedAt: time.Unix(300, 0).UTC(), Loaders: []string{"neoforge"}, MinecraftVersions: []string{"1.21.1"}},
		{ID: "100-11", ProjectID: "100", Number: "1.1", Channel: addon.Alpha, PublishedAt: time.Unix(200, 0).UTC(), Loaders: []string{"forge"}, MinecraftVersions: []string{"1.18.2"}},
		{ID: "100-9", ProjectID: "100", Number: "1.0", Channel: addon.Stable, PublishedAt: time.Unix(100, 0).UTC(), Loaders: []string{"forge"}, MinecraftVersions: []string{"1.18.2"}},
	}
	if err != nil || !reflect.DeepEqual(releases, want) {
		t.Errorf("releases are %+v, %v", releases, err)
	}
	compatible, err := client.CompatibleReleases(t.Context(), addon.Project{ID: "100"}, addon.Needs{MinecraftVersion: "1.18.2", Loader: "forge"})
	if err != nil || !reflect.DeepEqual(compatible, want[1:]) {
		t.Errorf("compatible releases are %+v, %v", compatible, err)
	}
}

func TestReleaseTellsWhatChanged(t *testing.T) {
	answers := catalog()
	answers["100/12/changelog"] = `{"content":"# News\u001b[31m\n  - faster\n"}`
	_, client := newSite(t, answers)
	releases, err := client.Releases(t.Context(), []string{"100-12", "100-9", "100-13", "100-77", "5-1", "nonsense"})
	if err != nil || len(releases) != 2 || releases[0].Changelog != "# News[31m\n  - faster" || releases[1].ID != "100-9" {
		t.Errorf("releases are %+v, %v", releases, err)
	}
}

func TestModpacksAreRememberedForAWhile(t *testing.T) {
	site, client := newSite(t, catalog())
	ask := func(wanted int) {
		t.Helper()
		if _, err := client.Project(t.Context(), "stone-block"); err != nil {
			t.Fatal(err)
		}
		if _, err := client.CompatibleReleases(t.Context(), addon.Project{ID: "100"}, addon.Needs{}); err != nil {
			t.Fatal(err)
		}
		if got := site.asked["stone-block"] + site.asked["100"]; got != wanted {
			t.Errorf("asked %d times, want %d", got, wanted)
		}
	}
	ask(1)
	site.now = site.now.Add(4 * time.Minute)
	ask(1)
	site.now = site.now.Add(2 * time.Minute)
	ask(2)
}

func TestListHasWhatTheGameNeeds(t *testing.T) {
	_, client := newSite(t, map[string]string{"100/12": `{
		"targets":[{"type":"runtime","name":"java","version":"21"},{"type":"game","name":"minecraft","version":"1.21.1"},
			{"type":"modloader","name":"neoforge","version":"21.1.2"}],
		"files":[
			{"path":"./mods/","name":"a.jar","url":"https://edge.forgecdn.net/a","mirrors":["https://files.feed-the-beast.com/a"],"size":3,"hashes":{"sha512":"aa"}},
			{"path":"./mods","name":"server.jar","url":"https://files.feed-the-beast.com/s","serveronly":true,"hashes":{"sha512":"bb"}},
			{"path":"./","name":"options.txt","url":"https://files.feed-the-beast.com/o","optional":true,"hashes":{"sha512":"cc"}}]}`})
	listing, err := client.List(t.Context(), "100-12")
	want := modpack.Listing{LoaderVersion: "21.1.2", Files: []modpack.ListedFile{
		{Path: "mods/a.jar", SHA512: "aa", Size: 3, Addresses: []string{"https://edge.forgecdn.net/a", "https://files.feed-the-beast.com/a"}},
		{Path: "options.txt", SHA512: "cc", Addresses: []string{"https://files.feed-the-beast.com/o"}, IsOptional: true},
	}}
	want.Target.Version, want.Target.Loader = "1.21.1", "neoforge"
	if err != nil || !reflect.DeepEqual(listing, want) {
		t.Errorf("listing is %+v, %v", listing, err)
	}
}

func TestFailuresTellTheProvider(t *testing.T) {
	_, client := newSite(t, map[string]string{
		"1/1": "<html>", "1/2": `{"targets":[{"type":"modloader","name":"other"}]}`, "popular/installs/500": "[]",
	})
	_, search := client.Search(t.Context(), addon.Query{Limit: 1})
	_, notJSON := client.List(t.Context(), "1-1")
	_, unknownLoader := client.List(t.Context(), "1-2")
	_, missing := client.List(t.Context(), "1-3")
	for name, err := range map[string]error{"search": search, "not json": notJSON, "loader": unknownLoader, "missing": missing} {
		if _, ok := errors.AsType[addon.ProviderError](err); !ok {
			t.Errorf("%s: error is %v", name, err)
		}
	}
}

func TestTrustsOnlyItsOwnFiles(t *testing.T) {
	client := ftb.NewClient("v1", ftb.Address, time.Now)
	for address, want := range map[string]bool{
		"https://files.feed-the-beast.com/blob/a.jar":      true,
		"https://cdn.feed-the-beast.com/a.png":             true,
		"http://files.feed-the-beast.com/blob/a.jar":       false,
		"https://user@files.feed-the-beast.com/blob/a.jar": false,
		"https://edge.forgecdn.net/files/1/2/a.jar":        false,
		"https://files.feed-the-beast.com.evil.test/a.jar": false,
		"https://api.feed-the-beast.com/v1/modpacks":       false,
		"::": false,
	} {
		if got := client.Trusts(address); got != want {
			t.Errorf("trusts %s: %v", address, got)
		}
	}
}
