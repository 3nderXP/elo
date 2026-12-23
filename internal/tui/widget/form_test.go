package widget

import (
	"image"
	"strings"
	"testing"
)

func fixed(text string) func(int) string { return func(int) string { return text } }

func sampleForm(focused int) Form {
	return Form{
		Title:   "new",
		Fields:  []Field{{Label: "Name", Value: fixed("first")}, {Label: "Version", Value: fixed(strings.Repeat("long ", 20))}},
		Problem: "A problem that needs more than one line to be explained to the user",
		Buttons: []Button{{ID: "save", Label: "Save"}, {ID: "cancel", Label: "Cancel"}},
		Focused: focused,
	}
}

func TestFormFocusIsMarkedOnce(t *testing.T) {
	marks := []string{"▸ Name", "▸ Version", "▸ Save ◂", "▸ Cancel ◂"}
	for focused, want := range marks {
		text := plain(sampleForm(focused).Draw(palette, image.Pt(40, 30)))
		if !strings.Contains(text, want) || strings.Count(text, "▸") != 1 {
			t.Errorf("focus %d is not marked only by %q:\n%s", focused, want, text)
		}
	}
}

func TestFormTargetsMatchWhatIsDrawn(t *testing.T) {
	form := sampleForm(0).Draw(palette, image.Pt(40, 30))
	lines := strings.Split(plain(form), "\n")
	requireSize(t, form, image.Pt(40, len(lines)))
	for text, want := range map[string]Target{"Name": {ID: FormField}, "Version": {ID: FormField, Index: 1}, "Cancel": {ID: "cancel"}} {
		y := 0
		for !strings.Contains(lines[y], text) {
			y++
		}
		x := len([]rune(lines[y][:strings.Index(lines[y], text)]))
		if got, _ := form.TargetAt(image.Pt(x, y)); got.ID != want.ID || got.Index != want.Index {
			t.Errorf("target at %q = %+v", text, got)
		}
	}
}
