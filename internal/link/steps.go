package link

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
)

type step int

const (
	copyToActive step = iota
	copyToSelected
	copyOriginalToSelected
	copyToMinecraft
	giveToActive
	removeLink
	keepPrevious
	collectFile
	forgetLink
	recordAbsent
	recordBackup
	backUp
	deleteFiles
	recordRemoved
	recordLink
	createLink
	restoreBackup
	forgetOriginal
)

// linkSteps lead from any safe situation to a link to the instance. Each step is
// recorded in an order that lets these functions continue after an interruption.
func linkSteps(at location, name instance.Name, mode Mode) ([]step, error) {
	if at.occupant == ownLink && at.instance == name {
		return missingRecordSteps(at), nil
	}
	unlink, err := unlinkSteps(at)
	if err != nil {
		return nil, err
	}
	makeRoom, err := makeRoomSteps(at.withoutLink(), mode)
	if err != nil {
		return nil, err
	}
	return slices.Concat(unlink, makeRoom, []step{recordLink, createLink}), nil
}

func missingRecordSteps(at location) []step {
	if !at.isUnrecorded {
		return nil
	}
	return append(recordOriginalSteps(at), recordLink)
}

// releaseSteps lead from any safe situation back to the original one.
func releaseSteps(at location) ([]step, error) {
	unlink, err := unlinkSteps(at)
	if err != nil {
		return nil, err
	}
	restore, err := restoreSteps(at.withoutLink())
	if err != nil {
		return nil, err
	}
	return slices.Concat(unlink, restore), nil
}

func unlinkSteps(at location) ([]step, error) {
	if at.blockedParent != "" {
		return nil, BlockedParentError{Path: at.blockedParent}
	}
	if at.isNew {
		return []step{giveToActive}, nil
	}
	if at.instance == "" {
		return nil, nil
	}
	switch at.occupant {
	case ownLink:
		return []step{removeLink, forgetLink}, nil
	case foreignLink:
		return nil, ForeignLinkError{Path: at.place, Target: at.linkTarget}
	case realFiles:
		return nil, ReplacedLinkError{Path: at.place}
	case rewrittenFile:
		return []step{keepPrevious, collectFile, forgetLink}, nil
	}
	return []step{forgetLink}, nil
}

func makeRoomSteps(at location, mode Mode) ([]step, error) {
	if at.occupant == foreignLink {
		return nil, ForeignLinkError{Path: at.place, Target: at.linkTarget}
	}
	if at.isFree() {
		return recordOriginalSteps(at), nil
	}
	if at.original != "" && at.original != BackedUp {
		return nil, UnexpectedFileError{Path: at.place}
	}
	if at.hasBackup {
		return nil, BackupExistsError{Path: at.place, Backup: at.backup}
	}
	if mode == Replace {
		return []step{deleteFiles, recordRemoved}, nil
	}
	return []step{recordBackup, backUp}, nil
}

// recordOriginalSteps complete the records of a path that has nothing of the user.
func recordOriginalSteps(at location) []step {
	if at.original == "" {
		return []step{recordAbsent}
	}
	if at.original == BackedUp && at.isUnrecorded {
		return []step{recordBackup}
	}
	return nil
}

func restoreSteps(at location) ([]step, error) {
	switch at.original {
	case "":
		return nil, nil
	case Absent, Removed:
		if !at.isFree() {
			return nil, UnexpectedFileError{Path: at.place}
		}
		return []step{forgetOriginal}, nil
	case BackedUp:
		return restoreBackupSteps(at)
	}
	return nil, UnknownOriginalError{Path: at.path, Original: at.original}
}

func restoreBackupSteps(at location) ([]step, error) {
	if at.hasBackup && at.isFree() {
		return []step{restoreBackup, forgetOriginal}, nil
	}
	if at.hasBackup {
		return nil, BackupExistsError{Path: at.place, Backup: at.backup}
	}
	// Interrupted before the files left, or after they came back.
	if at.occupant == realFiles {
		return []step{forgetOriginal}, nil
	}
	return nil, BackupMissingError{Path: at.path, Backup: at.backup}
}

// run executes a step. The name is the instance that recordLink and createLink use.
func (w workspace) run(next step, at location, name instance.Name) error {
	switch next {
	case copyToActive:
		return w.files.Copy(at.place, w.source(w.active, at.path))
	case copyToSelected:
		return w.files.Copy(at.place, w.source(name, at.path))
	case copyOriginalToSelected:
		return w.files.Copy(at.backup, w.source(name, at.path))
	case copyToMinecraft:
		return w.files.Copy(w.source(at.instance, at.path), at.place)
	case giveToActive:
		return w.move(at.place, w.source(w.active, at.path))
	case removeLink:
		return w.files.Unlink(at.place)
	case keepPrevious:
		return w.keepPrevious(w.source(at.instance, at.path))
	case collectFile:
		return w.collect(at)
	case forgetLink:
		return w.records.forgetInstance(at.path)
	case recordAbsent:
		return w.records.setOriginal(at.path, Absent)
	case recordBackup:
		return w.records.setOriginal(at.path, BackedUp)
	case backUp:
		return w.move(at.place, at.backup)
	case deleteFiles:
		return w.files.Delete(at.place)
	case recordRemoved:
		return w.records.setOriginal(at.path, Removed)
	case recordLink:
		return w.records.setInstance(at.path, name)
	case createLink:
		return w.link(at, name)
	case restoreBackup:
		return w.move(at.backup, at.place)
	case forgetOriginal:
		return w.records.forgetOriginal(at.path)
	}
	panic("unknown step")
}

// keepPrevious makes room for a file that the game rewrote. Nothing is there when an
// interrupted operation continues.
func (w workspace) keepPrevious(path string) error {
	found, err := exists(path)
	if err != nil || !found {
		return err
	}
	if err := w.files.Delete(path + instance.PreviousSuffix); err != nil {
		return err
	}
	return w.files.Move(path, path+instance.PreviousSuffix)
}

func (w workspace) link(at location, name instance.Name) error {
	if err := os.MkdirAll(filepath.Dir(at.place), 0o755); err != nil {
		return err
	}
	return w.files.Link(w.source(name, at.path), at.place)
}

func (w workspace) move(source, destination string) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	return w.files.Move(source, destination)
}
