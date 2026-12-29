package platform

import (
	"os/exec"
	"runtime"
)

// Browser opens an address in the browser that the user chose for the system.
type Browser struct{}

func (Browser) Open(address string) error {
	switch runtime.GOOS {
	case "windows":
		return startAlone(exec.Command("rundll32", "url.dll,FileProtocolHandler", address))
	case "darwin":
		return startAlone(exec.Command("open", address))
	}
	return startAlone(exec.Command("xdg-open", address))
}
