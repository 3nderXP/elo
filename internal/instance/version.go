package instance

import (
	"strconv"
	"strings"
)

// Compare orders versions by their numbers, because 1.9 is older than 1.21.
func (v MinecraftVersion) Compare(other MinecraftVersion) int {
	for i := range max(strings.Count(string(v), "."), strings.Count(string(other), ".")) + 1 {
		if difference := v.Number(i) - other.Number(i); difference != 0 {
			return difference
		}
	}
	return 0
}

// Number is 0 for what is missing, because 1.21 and 1.21.0 are the same version.
func (v MinecraftVersion) Number(position int) int {
	release, _, _ := strings.Cut(string(v), "-")
	release, _, _ = strings.Cut(release, "+")
	parts := strings.Split(release, ".")
	if position >= len(parts) {
		return 0
	}
	number, _ := strconv.Atoi(parts[position])
	return number
}
