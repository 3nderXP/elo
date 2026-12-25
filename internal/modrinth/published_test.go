package modrinth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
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
