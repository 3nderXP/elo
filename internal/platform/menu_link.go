package platform

import (
	"bytes"
	"encoding/binary"
	"os"
	"strings"
	"unicode/utf16"
)

const (
	// startMenu is inside of the folder where the programs of Windows keep their files.
	startMenu     = "Microsoft/Windows/Start Menu/Programs"
	linkExtension = ".lnk"

	// menuDescription is what Windows shows about the shortcut, and how Elo recognizes its own.
	menuDescription = "Elo: Minecraft instances"
)

// isOwnMenuLink looks for the description in the file, which Windows writes in UTF-16.
func isOwnMenuLink(path string) bool {
	description, err := os.Lstat(path)
	if err != nil || !description.Mode().IsRegular() || !strings.HasSuffix(strings.ToLower(path), linkExtension) {
		return false
	}
	var wanted []byte
	for _, letter := range utf16.Encode([]rune(menuDescription)) {
		wanted = binary.LittleEndian.AppendUint16(wanted, letter)
	}
	content, err := os.ReadFile(path)
	return err == nil && bytes.Contains(content, wanted)
}
