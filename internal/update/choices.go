package update

import "slices"

// Choices are the terminals that the shortcut may open.
type Choices struct {
	Terminals []Terminal
	// Current is the position of the one that it opens now, or -1 without a shortcut.
	Current int
}

// Choices always have the terminal in use, even when it is no longer installed.
func (i Installation) Choices(desktop Desktop) (Choices, error) {
	shortcut, err := i.Shortcut()
	if err != nil {
		return Choices{}, err
	}
	found := desktop.Terminals()
	if !shortcut.IsEnabled {
		return Choices{Terminals: found, Current: -1}, nil
	}
	saved := shortcut.Terminal
	current := slices.IndexFunc(found, func(terminal Terminal) bool { return terminal.Command == saved.Command })
	if current < 0 {
		return Choices{Terminals: append([]Terminal{saved}, found...)}, nil
	}
	// The way of opening it may be one that the user tested.
	saved.Label = found[current].Label
	found[current] = saved
	return Choices{Terminals: found, Current: current}, nil
}

// InUse is empty without a shortcut.
func (c Choices) InUse() (terminal Terminal, exists bool) {
	if c.Current < 0 {
		return Terminal{}, false
	}
	return c.Terminals[c.Current], true
}

// TerminalToOpen is the one of the shortcut. When it is gone, another one opens Elo, because
// who clicked the shortcut would see no message.
func (i Installation) TerminalToOpen(desktop Desktop) (Terminal, error) {
	shortcut, err := i.Shortcut()
	if err != nil {
		return Terminal{}, err
	}
	if desktop.Has(shortcut.Terminal) {
		return shortcut.Terminal, nil
	}
	others := slices.DeleteFunc(desktop.Terminals(), Terminal.OpensOnlyElo)
	if len(others) == 0 {
		return Terminal{}, TerminalNotFoundError{Command: shortcut.Terminal.Command}
	}
	return others[0], nil
}

// LostTerminal returns the terminal of the shortcut when it is no longer installed.
func (i Installation) LostTerminal(desktop Desktop) (lost Terminal, isLost bool) {
	shortcut, err := i.Shortcut()
	if err != nil || !shortcut.IsEnabled || desktop.Has(shortcut.Terminal) {
		return Terminal{}, false
	}
	return shortcut.Terminal, true
}
