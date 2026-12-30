package platform

import (
	"os/exec"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/update"
)

const programMark = update.ProgramMark

// argumentsOf has what makes a terminal open a program.
var argumentsOf = map[update.LaunchMode][]string{
	update.Direct:        {programMark},
	update.AfterDashes:   {"--", programMark},
	update.AfterE:        {"-e", programMark},
	update.AfterX:        {"-x", programMark},
	update.XfceCommand:   {"--command=" + programMark},
	update.WezTermStart:  {"start", "--", programMark},
	update.WarpFile:      {warpAddress},
	update.AppleTerminal: {"-a", "Terminal", programMark},
	update.ByHand:        {},

	update.WindowsTerminal: {"-w", "new", programMark},
	// Another window that is already open may not have the rights of an administrator.
	update.WezTermAlone:  {"start", "--always-new-process", "--", programMark},
	update.PowerShell:    {"-NoLogo", "-NoProfile", "-Command", "& " + programMark},
	update.ConsoleWindow: {programMark},
}

// readableArguments ask XTerm for all colors, a scalable font, and space for the windows of
// Elo. It has all of it, but turned off.
var readableArguments = []string{
	"-tn", "xterm-256color", "-fa", "Monospace", "-fs", "11", "-geometry", "120x36",
	"-e", "env", "COLORTERM=truecolor", programMark,
}

func argumentsFor(terminal update.Terminal) []string {
	if terminal.HidesTitleBar {
		return slices.Concat(titleBarArguments(terminal), programArguments(terminal))
	}
	return programArguments(terminal)
}

func programArguments(terminal update.Terminal) []string {
	if terminal.Mode == update.Written {
		words, _ := shellWords(terminal.Arguments)
		return words
	}
	if terminal.ID == plainTerminal && terminal.Mode == update.AfterE {
		return readableArguments
	}
	// Its command is the one of macOS that opens applications, so it always needs a name.
	if terminal.ID == appleTerminal.ID && terminal.Mode == update.ByHand {
		return []string{"-a", "Terminal"}
	}
	arguments, isKnown := argumentsOf[terminal.Mode]
	if !isKnown {
		return argumentsOf[update.Direct]
	}
	return arguments
}

// opensAsFile are the modes where an application of macOS receives something to open, and not
// arguments.
var opensAsFile = []update.LaunchMode{update.Direct, update.WarpFile, update.ByHand}

// commandToRun returns what opens a program in a terminal. An application of macOS is not a
// program, so another one opens it. It only reads its arguments when it starts, which -n makes
// sure of.
func commandToRun(terminal update.Terminal, program string) (command string, arguments []string) {
	if terminal.Mode == update.PowerShell {
		program = quoteForPowerShell(program)
	}
	for _, argument := range argumentsFor(terminal) {
		arguments = append(arguments, strings.ReplaceAll(argument, programMark, program))
	}
	if isShell(terminal) {
		return inConsole(terminal, arguments)
	}
	if !isApplication(terminal.Command) {
		return terminal.Command, arguments
	}
	if slices.Contains(opensAsFile, terminal.Mode) {
		return opener, append([]string{"-a", terminal.Command}, arguments...)
	}
	return opener, append([]string{"-n", "-a", terminal.Command, "--args"}, arguments...)
}

// OpenIn puts a terminal in the place of this process.
func OpenIn(terminal update.Terminal, program string) error {
	command, arguments := commandToRun(terminal, program)
	return handOver(command, arguments...)
}

// Open does not wait for the window to close.
func (d Desktop) Open(terminal update.Terminal, program string) (ended <-chan error, err error) {
	name, arguments := commandToRun(terminal, program)
	command := exec.Command(name, arguments...)
	detach(command)
	if err := command.Start(); err != nil {
		return nil, err
	}
	end := make(chan error, 1)
	go func() { end <- command.Wait() }()
	return end, nil
}

// waysToTry start with the most common ones.
var waysToTry = []update.LaunchMode{
	update.AfterE, update.AfterDashes, update.Direct, update.AfterX, update.XfceCommand, update.WezTermStart,
}

// WaysToOpen has only one for what needs a file, what the user wrote, and Apple Terminal.
func (d Desktop) WaysToOpen(terminal update.Terminal) []update.Terminal {
	isUsual := slices.Contains(waysToTry, terminal.Mode)
	if isShell(terminal) {
		known, _ := d.knownAs(commandName(terminal.Command))
		return []update.Terminal{terminal.In(known.Mode)}
	}
	if !isUsual && terminal.Mode != update.ByHand {
		return []update.Terminal{terminal}
	}
	var ways []update.Terminal
	if isUsual {
		ways = append(ways, terminal)
	}
	for _, mode := range waysToTry {
		if mode != terminal.Mode {
			guess := terminal.In(mode)
			guess.IsGuess = true
			ways = append(ways, guess)
		}
	}
	return ways
}
