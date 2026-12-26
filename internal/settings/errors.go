package settings

import (
	"errors"

	"github.com/3nderXP/elo/internal/storage"
)

type NotInitializedError struct{}

func (NotInitializedError) Error() string { return "not initialized" }

type AlreadyInitializedError struct {
	Home storage.Home
}

func (e AlreadyInitializedError) Error() string { return "already initialized in " + string(e.Home) }

type MinecraftPathMissingError struct {
	File string
}

func (e MinecraftPathMissingError) Error() string { return "no Minecraft path in " + e.File }

type DirectoryNotFoundError struct {
	Path string
}

func (e DirectoryNotFoundError) Error() string { return "directory not found: " + e.Path }

// HasNoMinecraft tells that an operation stopped because there is no Minecraft directory,
// and not because of a problem with it.
func HasNoMinecraft(err error) bool {
	_, isUnknown := errors.AsType[MinecraftPathMissingError](err)
	_, isGone := errors.AsType[DirectoryNotFoundError](err)
	return isUnknown || isGone
}
