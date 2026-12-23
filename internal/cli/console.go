package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"golang.org/x/term"

	"github.com/3nderXP/elo/internal/i18n"
)

// Input is where answers come from. Only a terminal can answer a question.
type Input interface {
	io.Reader
	IsTerminal() bool
}

type FileInput struct {
	*os.File
}

func (f FileInput) IsTerminal() bool {
	return term.IsTerminal(int(f.Fd()))
}

type Console struct {
	Input  Input
	Stdout io.Writer
	Stderr io.Writer
	// ShowsScreens tells whether Stdout is a terminal.
	ShowsScreens bool
}

func (c Console) ask(question string, messages i18n.ConfirmationMessages) (accepted bool, err error) {
	if !c.Input.IsTerminal() {
		return false, confirmationNeededError{question: question}
	}
	fmt.Fprint(c.Stderr, question, " ", messages.Hint, " ")
	answer, err := bufio.NewReader(c.Input).ReadString('\n')
	if err != nil && err != io.EOF {
		return false, err
	}
	return slices.Contains(messages.Accepted, strings.ToLower(strings.TrimSpace(answer))), nil
}
