package i18n

import "fmt"

func plural(count int, one, many string) string {
	if count == 1 {
		return one
	}
	return many
}

// sizeOf uses the units that file managers show, with one decimal place.
func sizeOf(bytes int64) string {
	const step = 1000
	if bytes < step {
		return fmt.Sprintf("%d B", bytes)
	}
	size, unit := float64(bytes)/step, 0
	units := []string{"kB", "MB", "GB", "TB"}
	for size >= step && unit < len(units)-1 {
		size, unit = size/step, unit+1
	}
	return fmt.Sprintf("%.1f %s", size, units[unit])
}
