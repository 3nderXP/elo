package cli

import (
	"io"
	"os"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"golang.org/x/term"
)

// Output is stdout or stderr. Programs read what does not go to a terminal, so there it has no marks and
// no colors, and stays as docs/specs/cli-contract.md promises.
type Output struct {
	io.Writer
	IsTerminal bool
	HasColor   bool
	// Width is 0 when the terminal does not tell it.
	Width int
}

func NewOutput(file *os.File, environment []string) Output {
	descriptor := int(file.Fd())
	if !term.IsTerminal(descriptor) {
		return Output{Writer: file}
	}
	// The Command Prompt of Windows shows the codes of the colors as text without this.
	lipgloss.EnableLegacyWindowsANSI(file)
	width, _, _ := term.GetSize(descriptor)
	return Output{
		Writer:     file,
		IsTerminal: true,
		HasColor:   colorprofile.Detect(file, environment) >= colorprofile.ANSI,
		Width:      width,
	}
}
