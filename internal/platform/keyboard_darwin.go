package platform

import "os"

// OpenKeyboard opens the terminal by its name. macOS cannot wait for keys in a standard
// input that comes from /dev/tty, as in an installation through a pipe, and Bubble Tea only
// avoids the problem when it recognizes the name.
func OpenKeyboard() (*os.File, error) { return os.Open("/dev/tty") }
