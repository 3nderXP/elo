package cli

import (
	"fmt"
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
	Stdout io.Writer
	Stderr io.Writer
	// ShowsScreens tells whether Stdout is a terminal.
	ShowsScreens bool
	// ShowsNotices tells whether everything goes to a terminal, so nobody reads the output
	// with a program.
	ShowsNotices bool
}

func (c Console) ask(question string, messages i18n.ConfirmationMessages) (accepted bool, err error) {
	if !c.Input.IsTerminal() {
		return false, confirmationNeededError{question: question}
	}
	fmt.Fprint(c.Stderr, question, " ", messages.Hint, " ")
	answer, err := readLine(c.Input)
	if err != nil {
		return false, err
	}
	return slices.Contains(messages.Accepted, strings.ToLower(strings.TrimSpace(answer))), nil
}

// choose returns the position of one of the options. An empty answer is the first one.
func (c Console) choose(question string, options []string, hint string) (int, error) {
	fmt.Fprintln(c.Stderr, question)
	for index, option := range options {
		fmt.Fprintf(c.Stderr, "  %d) %s\n", index+1, option)
	}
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

func (c Console) prompt(question string) (string, error) {
	fmt.Fprint(c.Stderr, question, " ")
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
