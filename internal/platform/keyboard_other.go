//go:build !darwin

package platform

import "os"

// OpenKeyboard returns where the keys of the user come from.
func OpenKeyboard() (*os.File, error) { return os.Stdin, nil }
