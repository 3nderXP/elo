package link_test

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

func TestActivateSwitchAndReset(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("alpha", link.Backup))
	w.requireActive("alpha")
	if got := readFile(t, w.inMinecraft("options.txt")); got != "alpha options" {
		t.Errorf("options.txt = %q, want the one of alpha", got)
	}
	if got := readFile(t, w.inMinecraft("macros/scripts/start.js")); got != "alpha script" {
		t.Errorf("nested file = %q, want the one of alpha", got)
	}

	w.must(w.activate("beta", link.Backup))
	w.requireActive("beta")
	// beta has no options.txt, so it starts with the one in use.
	if got := readFile(t, w.inMinecraft("options.txt")); got != "alpha options" {
		t.Errorf("options.txt = %q, want a copy of the one in use", got)
	}

	w.must(w.reset())
	w.requireOriginal()
}

func TestActivatingTwiceChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("alpha", link.Backup))
	before := w.snapshot()
	w.must(w.activate("alpha", link.Backup))
	if after := w.snapshot(); !maps.Equal(before, after) {
		t.Errorf("got %v, want %v", after, before)
	}
}

func TestReplaceDeletesOnlyWhatItAnnounces(t *testing.T) {
	w := newWorld(t)
	activation, err := w.manager().PlanActivation("beta", link.Replace)
	w.must(err)
	want := []string{w.inMinecraft("mods"), w.inMinecraft("saves"), w.inMinecraft("options.txt")}
	if got := activation.Deletes(); !slices.Equal(got, want) {
		t.Errorf("announced %v, want %v", got, want)
	}
	w.must(activation.Apply())
	w.must(w.reset())
	delete(w.original, filepath.Join("mods", "original.jar"))
	delete(w.original, filepath.Join("saves", "World", "level.dat"))
	delete(w.original, "options.txt")
	w.requireOriginal()
}

func TestRemovingTheLinkByHandIsHarmless(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("alpha", link.Backup))
	w.must(os.Remove(w.inMinecraft("mods")))
	if got := w.stateOf("mods"); got != link.MissingLink {
		t.Errorf("state = %v, want MissingLink", got)
	}
	w.must(w.reset())
	w.requireOriginal()
}

func TestWhatIsNotRecordedIsAdopted(t *testing.T) {
	active := func(w *world) { w.must(w.activate("alpha", link.Backup)) }
	tests := map[string]func(*world){
		"backup": func(w *world) { w.backUpLikeBash("saves") },
		"link": func(w *world) {
			w.backUpLikeBash("saves")
			writeFile(w.t, w.home.StateFile(), "ORIGINAL_saves=backed_up\n")
			w.must(os.Symlink(w.inInstance("alpha", "saves"), w.inMinecraft("saves")))
		},
		"original of an active instance": func(w *world) {
			active(w)
			state := readFile(w.t, w.home.StateFile())
			writeFile(w.t, w.home.StateFile(), strings.Replace(state, "ORIGINAL_saves=backed_up\n", "", 1))
		},
		"everything about an active instance": func(w *world) {
			active(w)
			writeFile(w.t, w.home.StateFile(), "")
		},
	}
	for name, damage := range tests {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			damage(w)
			status, err := w.manager().Status()
			w.must(err)
			if status.IsConsistent() {
				t.Error("the status hides that something is not recorded")
			}
			w.must(w.reset())
			w.requireOriginal()
		})
		t.Run(name+", activated again", func(t *testing.T) {
			w := newWorld(t)
			damage(w)
			w.must(w.activate("alpha", link.Backup))
			w.requireActive("alpha")
			w.must(w.reset())
			w.requireOriginal()
		})
	}
}

func TestResetFindsBackupsOfUnknownPaths(t *testing.T) {
	w := newWorld(t)
	writeFile(t, w.inMinecraft("macros/start.js"), "original script")
	w.original = w.snapshot()
	w.backUpLikeBash("macros/start.js")

	w.must(w.activate("alpha", link.Backup))
	if got := w.stateOf("macros/start.js"); got != link.MissingLink {
		t.Errorf("state = %v, want MissingLink", got)
	}
	w.must(w.reset())
	w.requireOriginal()
}

func TestALinkWithoutRecordProtectsTheInstance(t *testing.T) {
	w := newWorld(t)
	w.backUpLikeBash("saves")
	w.must(os.Symlink(w.inInstance("alpha", "saves"), w.inMinecraft("saves")))
	if _, err := w.manager().PlanRemoval("alpha"); !is[instance.ActiveError](err) {
		t.Errorf("got %v, want ActiveError", err)
	}
	if _, err := w.manager().PlanRemoval("beta"); err != nil {
		t.Errorf("beta is not linked, but its removal returned %v", err)
	}
}

func TestRemovalChecksAgainAfterTheQuestion(t *testing.T) {
	w := newWorld(t)
	removal, err := w.manager().PlanRemoval("alpha")
	w.must(err)
	w.must(w.activate("alpha", link.Backup))
	if err := removal.Apply(); !is[instance.ActiveError](err) {
		t.Errorf("got %v, want ActiveError", err)
	}
	w.requireActive("alpha")
}

func TestAnotherMinecraftDirectoryIsRefused(t *testing.T) {
	configure := func(w *world, minecraft string) {
		config := readFile(w.t, w.home.ConfigFile())
		writeFile(w.t, w.home.ConfigFile(), strings.Replace(config, "MINECRAFT_PATH="+w.minecraft, "MINECRAFT_PATH="+minecraft, 1))
	}

	w := newWorld(t)
	w.must(w.activate("alpha", link.Backup))
	records, old, other := readFile(t, w.home.StateFile()), w.minecraft, t.TempDir()
	configure(w, other)
	for _, err := range []error{w.reset(), w.activate("beta", link.Backup)} {
		if !is[link.MinecraftChangedError](err) {
			t.Errorf("got %v, want MinecraftChangedError", err)
		}
	}
	if entries, _ := os.ReadDir(other); len(entries) != 0 {
		t.Errorf("the other directory received %v", entries)
	}
	if got := readFile(t, w.home.StateFile()); got != records {
		t.Errorf("records changed: %q", got)
	}

	// The same directory with a new name still has the links.
	renamed := old + "-renamed"
	w.must(os.Rename(old, renamed))
	w.minecraft = other
	configure(w, renamed)
	w.minecraft = renamed
	w.must(w.reset())
	w.requireOriginal()
}

func TestOverlappingDirectoriesAreRefused(t *testing.T) {
	tests := map[string]func(*world){
		"Elo inside a managed folder": func(w *world) {
			home := storage.Home(w.inMinecraft("config/elo"))
			w.must(os.MkdirAll(w.inMinecraft("config"), 0o755))
			w.must(os.Rename(string(w.home), string(home)))
			w.home, w.library = home, instance.NewLibrary(home, time.Now)
		},
		"worlds of the instance are the original ones": func(w *world) {
			w.must(os.RemoveAll(w.inInstance("alpha", "saves")))
			w.must(os.Symlink(w.inMinecraft("saves"), w.inInstance("alpha", "saves")))
		},
		"instance is .minecraft": func(w *world) {
			w.must(os.RemoveAll(w.home.InstanceDirectory("alpha")))
			w.must(os.Symlink(w.minecraft, w.home.InstanceDirectory("alpha")))
		},
	}
	for name, prepare := range tests {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			prepare(w)
			before := w.snapshot()
			for _, mode := range []link.Mode{link.Backup, link.Replace} {
				if err := w.activate("alpha", mode); !is[storage.OverlapError](err) {
					t.Errorf("%s: got %v, want OverlapError", mode, err)
				}
			}
			after := w.snapshot()
			for _, found := range []map[string]string{before, after} {
				delete(found, filepath.Join("config", "elo", "elo.lock"))
			}
			if !maps.Equal(before, after) {
				t.Errorf("got %v, want %v", after, before)
			}
		})
	}
}

func TestAPathInsideANewManagedFolderIsReleased(t *testing.T) {
	w := newWorld(t)
	writeFile(t, w.inMinecraft("macros/macros/start.js"), "original script")
	w.original = w.snapshot()
	w.must(w.activate("alpha", link.Backup))
	config := readFile(t, w.home.ConfigFile())
	writeFile(t, w.home.ConfigFile(), strings.Replace(config, "config saves", "config saves macros", 1))

	w.must(w.activate("alpha", link.Backup))
	w.requireActive("alpha")
	if got := w.stateOf("macros"); got != link.Linked {
		t.Errorf("macros: state = %v, want Linked", got)
	}
	w.must(w.reset())
	w.requireOriginal()
}

func TestPathsThatCannotBeLinkedAreIgnored(t *testing.T) {
	w := newWorld(t)
	metadata := w.inInstance("beta", "instance.conf")
	w.appendTo(metadata, "MANAGED_PATHS=macros/facing=north.json,/a.js,Saves,Config/x.toml,config.bak/notes.txt,options.txt")
	writeFile(t, w.inInstance("beta", "options.txt"), "beta options")

	activation, err := w.manager().PlanActivation("beta", link.Backup)
	w.must(err)
	want := []string{"macros/facing=north.json", "/a.js", "Saves", "Config/x.toml", "config.bak/notes.txt"}
	if !slices.Equal(activation.Ignored, want) {
		t.Errorf("ignored %q, want %q", activation.Ignored, want)
	}
	w.must(activation.Apply())
	w.requireActive("beta")
	if got := w.stateOf("options.txt"); got != link.Linked {
		t.Errorf("options.txt: state = %v, want Linked", got)
	}
	w.must(w.reset())
	w.requireOriginal()
}

type filesWithoutLinks struct{ platform.Files }

func (filesWithoutLinks) CheckLinks(directory string) error {
	return link.LinksUnsupportedError{Directory: directory, Cause: errors.ErrUnsupported}
}

func TestNothingIsDeletedWhenLinksDoNotWork(t *testing.T) {
	w := newWorld(t)
	w.files = filesWithoutLinks{}
	if err := w.activate("alpha", link.Replace); !is[link.LinksUnsupportedError](err) {
		t.Errorf("got %v, want LinksUnsupportedError", err)
	}
	w.requireOriginal()
}

type filesInUse struct {
	platform.Files
	held string
}

func (f filesInUse) CheckUnused(path string) error {
	if filepath.Base(path) == f.held {
		return link.InUseError{Path: path}
	}
	return nil
}

func TestNothingChangesWhileAFileIsInUse(t *testing.T) {
	w := newWorld(t)
	w.files = filesInUse{held: "saves"}
	if err := w.activate("alpha", link.Replace); !is[link.InUseError](err) || is[link.IncompleteError](err) {
		t.Errorf("got %v, want only InUseError", err)
	}
	w.requireOriginal()

	w.files = platform.Files{}
	w.must(w.activate("alpha", link.Backup))
	w.files = filesInUse{held: "saves"}
	if err := w.reset(); !is[link.InUseError](err) || is[link.IncompleteError](err) {
		t.Errorf("got %v, want only InUseError", err)
	}
	w.requireActive("alpha")
}

func TestSimultaneousActivationsNeverMix(t *testing.T) {
	w := newWorld(t)
	first, err := w.manager().PlanActivation("alpha", link.Backup)
	w.must(err)
	second, err := w.manager().PlanActivation("beta", link.Backup)
	w.must(err)

	unlock, err := w.files.Lock(w.home.LockFile())
	w.must(err)
	if err := first.Apply(); !is[link.BusyError](err) {
		t.Errorf("got %v, want BusyError", err)
	}
	w.must(unlock())

	w.must(first.Apply())
	if err := second.Apply(); !is[link.ChangedError](err) {
		t.Errorf("got %v, want ChangedError", err)
	}
	w.requireActive("alpha")
	w.must(w.reset())
	w.requireOriginal()
}

func TestStateOfABashInstallationIsRecognized(t *testing.T) {
	w := newWorld(t)
	for _, folder := range []string{"mods", "saves"} {
		w.must(os.Rename(w.inMinecraft(folder), filepath.Join(w.home.BackupsDirectory(), folder+".bak")))
		w.must(os.Symlink(w.inInstance("beta", folder), w.inMinecraft(folder)))
	}
	writeFile(t, w.home.StateFile(), "ORIGINAL_mods=backed_up\nLINKED_mods=beta\nORIGINAL_saves=backed_up\nLINKED_saves=beta\n")
	w.must(settings.SetActiveInstance(w.home, "beta"))

	w.requireActive("beta")
	w.must(w.reset())
	w.requireOriginal()
}

func TestUnsafeSituationsChangeNothing(t *testing.T) {
	linkTo := func(target, path string) func(*world) {
		return func(w *world) {
			w.must(os.RemoveAll(w.inMinecraft(path)))
			w.must(os.Symlink(target, w.inMinecraft(path)))
		}
	}
	replaceLink := func(w *world) {
		w.must(os.Remove(w.inMinecraft("saves")))
		writeFile(w.t, w.inMinecraft("saves/New/level.dat"), "new world")
	}
	backupOf := func(path string) func(*world) {
		return func(w *world) { writeFile(w.t, filepath.Join(w.home.BackupsDirectory(), path+".bak"), "older") }
	}
	record := func(line string) func(*world) {
		return func(w *world) { writeFile(w.t, w.home.StateFile(), readFile(w.t, w.home.StateFile())+line+"\n") }
	}
	elsewhere := t.TempDir()

	tests := map[string]struct {
		active  bool
		damage  func(*world)
		refused func(error) bool
	}{
		"foreign link":               {false, linkTo(elsewhere, "mods"), is[link.ForeignLinkError]},
		"link changed outside":       {true, linkTo(elsewhere, "mods"), is[link.ForeignLinkError]},
		"link became a directory":    {true, replaceLink, is[link.ReplacedLinkError]},
		"backup already exists":      {false, backupOf("saves"), is[link.BackupExistsError]},
		"parent is a link":           {false, linkTo(elsewhere, "macros"), is[link.BlockedParentError]},
		"file that should not exist": {false, record("ORIGINAL_mods=absent"), is[link.UnexpectedFileError]},
		"path that escapes":          {false, record("LINKED_../../escape=alpha"), is[link.InvalidPathError]},
		"instance that escapes":      {false, record("LINKED_mods=../escape"), is[instance.InvalidNameError]},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			if test.active {
				w.must(w.activate("alpha", link.Backup))
			}
			test.damage(w)
			files, records := w.snapshot(), readFile(t, w.home.StateFile())

			if err := w.activate("alpha", link.Backup); !test.refused(err) {
				t.Errorf("activation returned %v", err)
			}
			if got := w.snapshot(); !maps.Equal(got, files) {
				t.Errorf("files changed\n got: %v\nwant: %v", got, files)
			}
			if got := readFile(t, w.home.StateFile()); got != records {
				t.Errorf("records changed\n got: %q\nwant: %q", got, records)
			}
		})
	}
}

func TestResetReleasesWhatItCanAndReportsTheRest(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("alpha", link.Backup))
	backup := filepath.Join(w.home.BackupsDirectory(), "mods.bak")
	w.must(os.Rename(backup, backup+"-lost"))
	w.must(os.Remove(w.inMinecraft("options.txt")))
	writeFile(t, w.inMinecraft("options.txt/new"), "not a file anymore")
	w.appendTo(w.home.StateFile(), "ORIGINAL_data=lost")

	for range 2 {
		err := w.reset()
		if !is[link.BackupMissingError](err) || !is[link.ReplacedLinkError](err) || !is[link.UnknownOriginalError](err) {
			t.Errorf("got %v, want the three problems", err)
		}
		if got := readFile(t, w.inMinecraft("saves/World/level.dat")); got != "original world" {
			t.Errorf("the world has %q", got)
		}
		if got := readFile(t, w.inMinecraft("options.txt/new")); got != "not a file anymore" {
			t.Errorf("options.txt has %q", got)
		}
	}

	w.must(os.Rename(backup+"-lost", backup))
	w.must(os.RemoveAll(w.inMinecraft("options.txt")))
	state := readFile(t, w.home.StateFile())
	writeFile(t, w.home.StateFile(), strings.Replace(state, "ORIGINAL_data=lost\n", "", 1))
	w.must(w.reset())
	w.requireOriginal()
}

func TestAChangeDuringTheQuestionIsNoticed(t *testing.T) {
	w := newWorld(t)
	activation, err := w.manager().PlanActivation("alpha", link.Replace)
	w.must(err)
	writeFile(t, w.inMinecraft("config/new.toml"), "written while the user decides")
	if err := activation.Apply(); !is[link.ChangedError](err) {
		t.Errorf("got %v, want ChangedError", err)
	}
	if got := readFile(t, w.inMinecraft("config/new.toml")); got == "" {
		t.Error("the new file was lost")
	}
}

func TestMissingMinecraftDirectoryChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("alpha", link.Backup))
	records := readFile(t, w.home.StateFile())
	w.must(os.Rename(w.minecraft, w.minecraft+"-unmounted"))

	if err := w.reset(); !is[settings.DirectoryNotFoundError](err) {
		t.Errorf("got %v, want DirectoryNotFoundError", err)
	}
	if got := readFile(t, w.home.StateFile()); got != records {
		t.Errorf("records changed: %q", got)
	}
}

func TestStatusFindsEveryState(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("alpha", link.Backup))
	w.must(os.RemoveAll(w.inInstance("alpha", "resourcepacks")))
	w.must(os.Remove(w.inMinecraft("shaderpacks")))
	w.must(os.Remove(w.inMinecraft("config")))
	w.must(os.Symlink(t.TempDir(), w.inMinecraft("config")))
	writeFile(t, w.home.StateFile(), readFile(t, w.home.StateFile())+
		"LINKED_scripts=beta\nORIGINAL_notes=absent\nORIGINAL_logs=absent\nORIGINAL_maps=absent\n")
	writeFile(t, w.inMinecraft("notes/file"), "real")
	w.must(os.Symlink(t.TempDir(), w.inMinecraft("logs")))

	for path, want := range map[link.Path]link.State{
		"mods":          link.Linked,
		"resourcepacks": link.BrokenLink,
		"config":        link.DivergentLink,
		"shaderpacks":   link.MissingLink,
		"scripts":       link.InstanceMismatch,
		"logs":          link.ExternalLink,
		"notes":         link.RealDirectory,
		"maps":          link.Unmanaged,
	} {
		if got := w.stateOf(path); got != want {
			t.Errorf("%s: state = %v, want %v", path, got, want)
		}
	}
}

func TestParsePath(t *testing.T) {
	for _, text := range []string{"mods", "options.txt", "macros/scripts/a b.js", "...", "ação"} {
		if _, err := link.ParsePath(text); err != nil {
			t.Errorf("%q was refused: %v", text, err)
		}
	}
	for _, text := range []string{"", "/", "/etc", "mods/", "a//b", ".", "..", "../x", "a/../b", "a/./b", "a\\b", "C:", "c:/x", "a=b", "a\nb", "a\tb", "a\rb"} {
		if _, err := link.ParsePath(text); !is[link.InvalidPathError](err) {
			t.Errorf("%q was accepted", text)
		}
	}
}

func is[E error](err error) bool {
	_, matches := errors.AsType[E](err)
	return matches
}
