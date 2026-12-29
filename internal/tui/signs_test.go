package tui

import (
	"image"
	"strings"
	"testing"
)

// TestLettersOfTheLogoAreEven is about what the eye sees at once: a letter nearer to one side, or a
// corner that is rounder than the others.
func TestLettersOfTheLogoAreEven(t *testing.T) {
	art := newSign(largeLetters).art
	isEmpty := func(column int) bool {
		for row := range art.size.Y {
			if _, isDrawn := art.pixels[image.Pt(column, row)]; isDrawn {
				return false
			}
		}
		return true
	}
	var columns strings.Builder
	for column := range art.size.X {
		mark := "#"
		if isEmpty(column) {
			mark = " "
		}
		columns.WriteString(mark)
	}
	letters := strings.Split(columns.String(), " ")
	if len(letters) != 3 {
		t.Fatalf("the letters are %q, want one empty column between them", columns.String())
	}
	left := art.size.X - len(letters[2])
	top, bottom := art.size.Y-14, art.size.Y-1
	for row := range 4 {
		if above, below := indentOf(art, left, top+row), indentOf(art, left, bottom-row); above != below || above != max(0, 2-row) {
			t.Errorf("row %d of the last letter starts at %d above and at %d below", row, above, below)
		}
	}
}

func indentOf(art bitmap, left, row int) int {
	indent := 0
	for ; indent < art.size.X; indent++ {
		if _, isDrawn := art.pixels[image.Pt(left+indent, row)]; isDrawn {
			break
		}
	}
	return indent
}
