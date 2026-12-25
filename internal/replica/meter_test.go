package replica

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
)

func TestMeterCountsTheSizeAndNotTheFiles(t *testing.T) {
	var shown []int
	meter := NewMeter(t.Context(), 4*betweenReports, func(reached addon.Progress) { shown = append(shown, reached.Done) })
	for _, size := range []int{3 * betweenReports, betweenReports} {
		copied, err := meter.Copy("saves", io.Discard, strings.NewReader(strings.Repeat("x", size)))
		if err != nil || copied != int64(size) {
			t.Fatalf("copied %d, %v", copied, err)
		}
	}
	if want := []int{0, 25, 50, 75, 100}; !slices.Equal(shown, want) {
		t.Errorf("showed %v, want %v", shown, want)
	}
}

func TestBigFileIsCancelledInTheMiddle(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	meter := NewMeter(ctx, 4*betweenReports, func(addon.Progress) { cancel() })
	copied, err := meter.Copy("saves", io.Discard, strings.NewReader(strings.Repeat("x", 4*betweenReports)))
	if !errors.Is(err, context.Canceled) || copied != betweenReports {
		t.Errorf("copied %d, %v", copied, err)
	}
}
