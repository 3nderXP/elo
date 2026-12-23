package cli

import "fmt"

type unknownCommandError struct {
	parent string
	name   string
}

func (e unknownCommandError) Error() string {
	return fmt.Sprintf("Unknown command: %s", e.name)
}
