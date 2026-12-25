package modpack

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/3nderXP/elo/internal/instance"
)

// settleGameFiles decides between the choices of the player, such as options.txt, and
// the ones of the modpack. The modpack wins only in an instance that has nothing else,
// and the replaced file is kept beside the new one.
func (i Installation) settleGameFiles(staging, directory string, isEmpty bool) (bringBack func() error, err error) {
	var replaced []string
	bringBack = func() error {
		var problems error
		for _, path := range replaced {
			problems = errors.Join(problems, i.manager.files.Move(path+instance.PreviousSuffix, path))
		}
		return problems
	}
	for _, name := range instance.GameFiles() {
		brought, own := filepath.Join(staging, name), filepath.Join(directory, name)
		if !areBothThere(brought, own) {
			continue
		}
		if !isEmpty {
			if err := os.Remove(brought); err != nil {
				return bringBack, err
			}
			continue
		}
		if err := os.RemoveAll(own + instance.PreviousSuffix); err != nil {
			return bringBack, err
		}
		if err := i.manager.files.Move(own, own+instance.PreviousSuffix); err != nil {
			return bringBack, err
		}
		replaced = append(replaced, own)
	}
	return bringBack, nil
}

func areBothThere(first, second string) bool {
	_, firstErr := os.Lstat(first)
	_, secondErr := os.Lstat(second)
	return !errors.Is(firstErr, fs.ErrNotExist) && !errors.Is(secondErr, fs.ErrNotExist)
}
