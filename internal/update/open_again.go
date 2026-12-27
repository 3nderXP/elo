package update

import "time"

// timeToFail is how long a terminal has to say that it could not open. One that opened says
// nothing until its window closes.
const timeToFail = 2 * time.Second

// OpenAgain opens Elo in a new window of the shortcut, for what only changes when a window opens.
func (i Installation) OpenAgain(desktop Desktop, hidesTitleBar bool) error {
	terminal, err := i.TerminalToOpen(desktop)
	if err != nil {
		return err
	}
	terminal.HidesTitleBar = hidesTitleBar
	ended, err := desktop.Open(terminal, i.Program())
	if err != nil {
		return WindowNotOpenedError{Terminal: terminal.Name(), Cause: err}
	}
	select {
	case problem := <-ended:
		if problem != nil {
			return WindowNotOpenedError{Terminal: terminal.Name(), Cause: problem}
		}
	case <-time.After(timeToFail):
	}
	return nil
}
