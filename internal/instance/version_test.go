package instance

import (
	"slices"
	"testing"
)

func TestVersionsAreSortedByNumber(t *testing.T) {
	versions := []MinecraftVersion{"1.21.1", "26.1", "1.9", "unknown", "1.21", "1.20.6-rc1"}
	slices.SortFunc(versions, MinecraftVersion.Compare)
	if want := []MinecraftVersion{"unknown", "1.9", "1.20.6-rc1", "1.21", "1.21.1", "26.1"}; !slices.Equal(versions, want) {
		t.Errorf("got %v, want %v", versions, want)
	}
	if MinecraftVersion("1.21").Compare("1.21.0") != 0 {
		t.Error("1.21 is not 1.21.0")
	}
}
