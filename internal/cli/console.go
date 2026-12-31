package cli

import (
	"io"
	"os"
	"slices"
	"strconv"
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
	Stdout Output
	Stderr Output
}

// isForAPerson tells whether everything goes to a terminal, so no program reads the output.
func (c Console) isForAPerson() bool { return c.Stdout.IsTerminal && c.Stderr.IsTerminal }

func (c Console) ask(asked string, messages i18n.ConfirmationMessages) (accepted bool, err error) {
	if !c.Input.IsTerminal() {
		return false, confirmationNeededError{question: asked}
	}
	c.Stderr.ask(asked+" ", messages.Hint)
	answer, err := readLine(c.Input)
	if err != nil {
		return false, err
	}
	return slices.Contains(messages.Accepted, strings.ToLower(strings.TrimSpace(answer))), nil
}

// choose returns the position of one of the options. An empty answer is the first one.
func (c Console) choose(asked string, options []string, hint string) (int, error) {
	c.Stderr.offer(asked, options)
	for {
		answer, err := c.prompt(hint)
		if err != nil || answer == "" {
			return 0, err
		}
		if number, err := strconv.Atoi(answer); err == nil && number >= 1 && number <= len(options) {
			return number - 1, nil
		}
	}
}

func (c Console) prompt(asked string) (string, error) {
	c.Stderr.ask(asked, "")
	answer, err := readLine(c.Input)
	return strings.TrimSpace(answer), err
}

// readLine does not read ahead, because the next line may answer another question.
func readLine(input io.Reader) (string, error) {
	var line []byte
	character := make([]byte, 1)
	for {
		_, err := io.ReadFull(input, character)
		if err == io.EOF || (err == nil && character[0] == '\n') {
			return string(line), nil
		}
		if err != nil {
			return "", err
		}
		line = append(line, character[0])
	}
}
