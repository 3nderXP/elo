package modrinth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
)

func TestPublishedFindsAddressesByHash(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var question hashQuestion
		if err := json.NewDecoder(request.Body).Decode(&question); err != nil || request.Method != http.MethodPost || request.URL.Path != "/version_files" {
			t.Errorf("asked %s %s, %v", request.Method, request.URL.Path, err)
		}
		if question.Algorithm != "sha512" || len(question.Hashes) != 3 {
			t.Errorf("asked %+v", question)
		}
		fmt.Fprint(writer, `{
			"aa": {"files": [
				{"url": "https://cdn.modrinth.com/other.jar", "hashes": {"sha512": "zz"}},
				{"url": "https://cdn.modrinth.com/a.jar", "hashes": {"sha512": "aa"}}]},
			"bb": {"files": [{"url": "https://example.com/b.jar", "hashes": {"sha512": "bb"}}]}}`)
	}))
	defer server.Close()
	found, err := NewClient("v1", server.URL).Published(t.Context(), []string{"aa", "bb", "cc"})
	if err != nil || len(found) != 1 || found["aa"] != "https://cdn.modrinth.com/a.jar" {
		t.Errorf("found %v, %v", found, err)
	}
}

func TestNewestAsksForEveryIncludedChannel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var question updateQuestion
		if err := json.NewDecoder(request.Body).Decode(&question); err != nil || request.URL.Path != "/version_files/update" {
			t.Errorf("asked %s, %v", request.URL.Path, err)
		}
		if !slices.Equal(question.Channels, []addon.Channel{addon.Stable, addon.Beta}) ||
			!slices.Equal(question.Loaders, []string{"fabric"}) || !slices.Equal(question.Games, []string{"1.21.1"}) {
			t.Errorf("asked %+v", question)
		}
		fmt.Fprint(writer, `{"aa": {"id": "V2", "project_id": "AAAA", "version_type": "strange"}}`)
	}))
	defer server.Close()
	needs := addon.Needs{MinecraftVersion: "1.21.1", Loader: "fabric"}
	found, err := NewClient("v1", server.URL).Newest(t.Context(), []string{"aa"}, needs, addon.Beta)
	if err != nil || found["aa"].ID != "V2" || found["aa"].Channel != addon.Alpha {
		t.Errorf("found %+v, %v", found, err)
	}
}
