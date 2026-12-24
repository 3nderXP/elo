package widget

import "github.com/3nderXP/elo/internal/tui/theme"

// ProgressDialog shows work that takes long and can be cancelled.
type ProgressDialog struct {
	Title    string
	Progress Progress
	Cancel   Button
}

func (d ProgressDialog) Draw(palette theme.Palette, width int) Block {
	return drawAround(palette, d.Title, width, func(width int) Block {
		return Stack(
			Text(""),
			d.Progress.Draw(palette, width),
			Text(""),
			Centered(width, d.Cancel.Draw(palette)),
		)
	})
}
