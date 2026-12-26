package platform

import (
	"cmp"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/3nderXP/elo/internal/launcher"
)

// Launchers finds and opens the programs that start Minecraft.
type Launchers struct{ desktop Desktop }

func NewLaunchers() Launchers { return Launchers{desktop: NewDesktop()} }

// launchersOfDirectory start the game from the directory of the official launcher.
var launchersOfDirectory = []string{
	"Minecraft", "Minecraft Launcher", "Legacy Launcher", "TLauncher", "SKlauncher", "Shiginima Launcher",
	"HMCL", "Hello Minecraft! Launcher",
}

// launchersOfProfiles have one directory for each profile, so they only help who manages one
// of these directories with Elo.
var launchersOfProfiles = []string{
	"Prism Launcher", "PolyMC", "MultiMC", "ATLauncher", "GDLauncher", "Modrinth App", "CurseForge",
}

func (l Launchers) Installed(minecraft string) []launcher.Launcher {
	return slices.DeleteFunc(l.applications(), func(found launcher.Launcher) bool {
		return !isNameIn(launchersOfDirectory, found.Name) &&
			(!isNameIn(launchersOfProfiles, found.Name) || !strings.Contains(simplified(minecraft), simplified(found.Name)))
	})
}

func isNameIn(names []string, name string) bool {
	return slices.ContainsFunc(names, func(known string) bool { return simplified(known) == simplified(name) })
}

// simplified lets "Prism Launcher" match "PrismLauncher".
func simplified(name string) string {
	return strings.Map(func(letter rune) rune {
		if unicode.IsSpace(letter) {
			return -1
		}
		return unicode.ToLower(letter)
	}, name)
}

func (l Launchers) Find(text string) (launcher.Launcher, error) {
	if path, exists := l.desktop.locate(text); exists {
		return named(path), nil
	}
	if description, err := os.Stat(text); err == nil && (!description.IsDir() || filepath.Ext(text) == ".app") {
		path, err := filepath.Abs(text)
		return named(path), err
	}
	applications := l.applications()
	index := slices.IndexFunc(applications, func(found launcher.Launcher) bool { return simplified(found.Name) == simplified(text) })
	if text == "" || index < 0 {
		return launcher.Launcher{}, launcher.NotFoundError{Text: text}
	}
	return applications[index], nil
}

// named uses the name of the file when it does not say another one.
func named(path string) launcher.Launcher {
	extension := filepath.Ext(path)
	name := filepath.Base(path)
	if slices.Contains([]string{".app", ".desktop", ".exe", ".jar", ".lnk"}, strings.ToLower(extension)) {
		name = strings.TrimSuffix(name, extension)
	}
	if extension == entryExtension {
		content, _ := os.ReadFile(path)
		name = cmp.Or(parseEntry(content)["Name"], name)
	}
	return launcher.Launcher{Name: name, Path: path}
}

const entryExtension = ".desktop"

// applications are the ones that the menu of the system shows.
func (l Launchers) applications() []launcher.Launcher {
	var found []launcher.Launcher
	for _, path := range l.menu() {
		application := named(path)
		isRepeated := slices.ContainsFunc(found, func(other launcher.Launcher) bool { return other.Name == application.Name })
		if !isRepeated && l.isShown(path) {
			found = append(found, application)
		}
	}
	return found
}

func (l Launchers) isShown(path string) bool {
	if filepath.Ext(path) != entryExtension {
		return true
	}
	content, err := os.ReadFile(path)
	entry := parseEntry(content)
	return err == nil && entry["NoDisplay"] != "true" && entry["Hidden"] != "true" && entry["Exec"] != ""
}

func (l Launchers) menu() []string {
	switch l.desktop.system {
	case "darwin":
		mine, _ := filepath.Glob(filepath.Join(l.desktop.home(), "Applications", "*.app"))
		shared, _ := filepath.Glob("/Applications/*.app")
		return append(mine, shared...)
	case "windows":
		const menu = "Microsoft/Windows/Start Menu/Programs"
		return append(filesInside(filepath.Join(l.desktop.getenv("APPDATA"), menu), ".lnk"),
			filesInside(filepath.Join(l.desktop.getenv("PROGRAMDATA"), menu), ".lnk")...)
	}
	var entries []string
	for _, folder := range l.desktop.dataFolders() {
		found, _ := filepath.Glob(filepath.Join(folder, "applications", "*"+entryExtension))
		entries = append(entries, found...)
	}
	return entries
}

// filesInside leaves out what cannot be read.
func filesInside(folder, extension string) []string {
	var found []string
	_ = filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.EqualFold(filepath.Ext(path), extension) {
			found = append(found, path)
		}
		return nil
	})
	return found
}

func (l Launchers) Open(chosen launcher.Launcher) error {
	command, err := l.commandFor(chosen.Path)
	if err != nil {
		return err
	}
	return startAlone(command)
}

func (l Launchers) commandFor(path string) (*exec.Cmd, error) {
	extension := strings.ToLower(filepath.Ext(path))
	switch {
	case l.desktop.system == "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", path), nil
	case extension == ".app":
		return exec.Command("open", path), nil
	case extension == entryExtension:
		return commandOfEntry(path)
	case extension == ".jar":
		return l.commandOfJar(path)
	}
	return exec.Command(path), nil
}

// commandOfJar runs in the folder of the file, because some launchers write beside it.
func (l Launchers) commandOfJar(path string) (*exec.Cmd, error) {
	java, exists := l.desktop.locate("java")
	if !exists {
		return nil, launcher.JavaMissingError{}
	}
	command := exec.Command(java, "-jar", path)
	command.Dir = filepath.Dir(path)
	return command, nil
}

func commandOfEntry(path string) (*exec.Cmd, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	entry := parseEntry(content)
	words := wordsOfExec(entry["Exec"])
	if len(words) == 0 {
		return nil, launcher.NotFoundError{Text: path}
	}
	command := exec.Command(words[0], words[1:]...)
	command.Dir = entry["Path"]
	return command, nil
}

// wordsOfExec leaves out the codes that stand for files, because there is none to open. It follows
// https://specifications.freedesktop.org/desktop-entry/latest/exec-variables.html
func wordsOfExec(line string) []string {
	const quote = '"'
	var words []string
	var word strings.Builder
	isQuoted, isEscaped, isWord := false, false, false
	finish := func() {
		text := word.String()
		isCode := len(text) == 2 && text[0] == '%' && text[1] != '%'
		if isWord && !isCode {
			words = append(words, strings.ReplaceAll(text, "%%", "%"))
		}
		word.Reset()
		isWord = false
	}
	for _, letter := range line {
		switch {
		case isEscaped:
			word.WriteRune(letter)
			isEscaped = false
		case letter == '\\' && isQuoted:
			isEscaped = true
		case letter == quote:
			isQuoted, isWord = !isQuoted, true
		case letter == ' ' && !isQuoted:
			finish()
		default:
			word.WriteRune(letter)
			isWord = true
		}
	}
	finish()
	return words
}

// timeToFail is enough to know that a program could not start.
const timeToFail = time.Second

// startAlone keeps the program open after Elo and its terminal close.
func startAlone(command *exec.Cmd) error {
	detach(command)
	if err := command.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() { ended <- command.Wait() }()
	select {
	case err := <-ended:
		return err
	case <-time.After(timeToFail):
		return nil
	}
}
