//go:build unix

package platform

import "os/exec"

// dropRights does nothing: Elo has no more rights than who opens it.
func dropRights(*exec.Cmd) (done func(), err error) { return func() {}, nil }
