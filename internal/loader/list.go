package loader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/storage"
)

// listFiles are the lists of installations of the official launcher. The second one is of the
// launcher from the Microsoft Store.
var listFiles = []string{"launcher_profiles.json", "launcher_profiles_microsoft_store.json"}

// nameInList is the name that the installers of Fabric and Quilt give, so that they and Elo change
// the same installation instead of making two. The ones of Forge and NeoForge use one name for every
// version of the game, and each would take the place of the other.
func nameInList(target instance.Target) string {
	if marks[target.Loader].hasInstaller {
		return string(target.Loader) + "-" + string(target.Version)
	}
	return string(target.Loader) + "-loader-" + string(target.Version)
}

// fields keeps everything that Elo does not know as it was. The lists of old launchers also have
// accounts, so nothing of them goes to an error or to a copy.
type fields map[string]json.RawMessage

// listsWithout returns the lists that exist and have no installation that serves.
func listsWithout(minecraft string, serves func(id string) bool) []string {
	var found []string
	for _, name := range listFiles {
		path := filepath.Join(minecraft, name)
		if _, err := os.Stat(path); err == nil && !hasInstallation(path, serves) {
			found = append(found, path)
		}
	}
	return found
}

func hasInstallation(path string, serves func(id string) bool) bool {
	var list struct {
		Profiles map[string]struct {
			Version string `json:"lastVersionId"`
		} `json:"profiles"`
	}
	readJSON(path, &list)
	for _, installation := range list.Profiles {
		if serves(installation.Version) {
			return true
		}
	}
	return false
}

// addToList makes an installation, or changes the version of the one with the same name.
func addToList(path, name, version string, now time.Time) error {
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	description, err := os.Stat(path)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	changed, err := withInstallation(content, name, version, now)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return writeWithMode(path, changed, description.Mode().Perm())
}

func withInstallation(content []byte, name, version string, now time.Time) ([]byte, error) {
	list, err := fieldsOf(content)
	if err != nil {
		return nil, err
	}
	installations, err := fieldsOf(list["profiles"])
	if err != nil {
		return nil, err
	}
	installation, err := fieldsOf(installations[name])
	if err != nil {
		return nil, err
	}
	if len(installation) == 0 {
		moment := now.UTC().Format("2006-01-02T15:04:05.000Z")
		installation = fields{"name": text(name), "type": text("custom"), "created": text(moment), "lastUsed": text(moment)}
	}
	installation["lastVersionId"] = text(version)
	installations[name] = installation.join()
	list["profiles"] = installations.join()
	var indented bytes.Buffer
	err = json.Indent(&indented, list.join(), "", "  ")
	return indented.Bytes(), err
}

// fieldsOf accepts what is absent as empty.
func fieldsOf(content []byte) (fields, error) {
	found := fields{}
	if len(content) == 0 {
		return found, nil
	}
	err := json.Unmarshal(content, &found)
	if found == nil {
		found = fields{}
	}
	return found, err
}

func (f fields) join() json.RawMessage {
	var content bytes.Buffer
	encoder := json.NewEncoder(&content)
	// The names that the user gave stay as they were written.
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(f)
	return content.Bytes()
}

func text(value string) json.RawMessage {
	content, _ := json.Marshal(value)
	return content
}

// writeWithMode exists because storage makes files that only the user can read.
func writeWithMode(path string, content []byte, mode os.FileMode) error {
	if err := storage.WriteFile(path, content); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}
