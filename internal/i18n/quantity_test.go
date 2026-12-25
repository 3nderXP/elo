package i18n

import "testing"

func TestSizeOf(t *testing.T) {
	tests := map[int64]string{0: "0 B", 999: "999 B", 1000: "1.0 kB", 18_400_000: "18.4 MB", 3_250_000_000: "3.2 GB", 5_000_000_000_000_000: "5000.0 TB"}
	for bytes, want := range tests {
		if got := sizeOf(bytes); got != want {
			t.Errorf("%d is %q, want %q", bytes, got, want)
		}
	}
}
