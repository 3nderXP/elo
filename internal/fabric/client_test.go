package fabric_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/fabric"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/loader"
)

func newService(t *testing.T, answers map[string]string, missing int) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		answer, found := answers[request.URL.EscapedPath()]
		if !found {
			writer.WriteHeader(missing)
		}
		writer.Write([]byte(answer))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestReadsTheReleasesOfBothServices(t *testing.T) {
	address := newService(t, map[string]string{
		"/versions/loader/26.1.2": `[{"loader":{"version":"0.21.0","stable":false}},{"loader":{"version":"0.20.1","stable":true}}]`,
		"/versions/loader/1.21.1": `[{"loader":{"version":"0.20.0-beta.9"}},{"loader":{"version":"0.30.2"}}]`,
	}, http.StatusNotFound)
	got, err := fabric.NewClient("v1", address).Releases(t.Context(), "26.1.2")
	if want := []loader.Release{{Version: "0.21.0"}, {Version: "0.20.1", IsStable: true}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
	got, err = fabric.NewQuiltClient("v1", address).Releases(t.Context(), "1.21.1")
	if want := []loader.Release{{Version: "0.20.0-beta.9"}, {Version: "0.30.2", IsStable: true}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

func TestAnUnknownVersionOfTheGameHasNoReleases(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusNotFound} {
		client := fabric.NewClient("v1", newService(t, nil, status))
		if got, err := client.Releases(t.Context(), "9.9.9"); err != nil || len(got) > 0 {
			t.Errorf("%d: got %v, %v", status, got, err)
		}
	}
}

func TestWritesTheDescriptionAsItIs(t *testing.T) {
	const description = `{ "id":"fabric-loader-0.20.1-1.21.1",  "mainClass":"Knot" }` + "\n"
	client := fabric.NewClient("v1", newService(t, map[string]string{
		"/versions/loader/1.21%2F..%2F1/0.20.1/profile/json": description,
		"/versions/loader/1.21.1/0.1.0/profile/json":         `{"id":"../../outside","mainClass":"Knot"}`,
	}, http.StatusNotFound))
	prepare := func(game instance.MinecraftVersion, release string) (string, error) {
		folder := t.TempDir()
		wanted := loader.Wanted{Target: instance.Target{Version: game, Loader: "fabric"}, Release: release}
		return folder, client.Prepare(t.Context(), wanted, folder, func(loader.Stage) {})
	}
	folder, err := prepare("1.21/../1", "0.20.1")
	got, _ := os.ReadFile(filepath.Join(folder, "versions/fabric-loader-0.20.1-1.21.1/fabric-loader-0.20.1-1.21.1.json"))
	if err != nil || string(got) != description {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := prepare("1.21.1", "0.0.0"); !errors.As(err, new(loader.NoReleaseError)) {
		t.Errorf("got %v, want NoReleaseError", err)
	}
	if _, err := prepare("1.21.1", "0.1.0"); !errors.As(err, new(loader.InvalidDescriptionError)) {
		t.Errorf("got %v, want InvalidDescriptionError", err)
	}
}

func TestAServiceThatFailsIsNamed(t *testing.T) {
	client := fabric.NewClient("v1", newService(t, nil, http.StatusInternalServerError))
	_, err := client.Releases(t.Context(), "1.21.1")
	if failed, isExplained := errors.AsType[addon.ProviderError](err); !isExplained || failed.Provider != "Fabric" {
		t.Errorf("got %v, want a ProviderError", err)
	}
}
