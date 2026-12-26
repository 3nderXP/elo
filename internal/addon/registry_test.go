package addon

import (
	"path/filepath"
	"testing"
)

func TestNewVersionForgetsTheRelationsOfTheOldOne(t *testing.T) {
	registered, err := readRegistry(filepath.Join(t.TempDir(), "addons.conf"))
	if err != nil {
		t.Fatal(err)
	}
	record := Record{Key: "modrinth:sodium", ReleaseID: "1", Relations: Relations{
		Dependencies: []Key{"modrinth:api"}, knowsDependencies: true, knowsAll: true,
	}}
	if err := registered.put(record); err != nil {
		t.Fatal(err)
	}
	if err := registered.put(Record{Key: "modrinth:sodium", ReleaseID: "2"}); err != nil {
		t.Fatal(err)
	}
	if read := recordFrom(registered.document.Values(), "modrinth:sodium"); read.knowsAll || read.knowsDependencies || len(read.Dependencies) > 0 {
		t.Errorf("the record still has old relations: %+v", read.Relations)
	}
}
