package platform

import (
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/3nderXP/elo/internal/launcher"
)

// Launchers finds and opens the programs that start Minecraft.
type Launchers struct {
	desktop Desktop
	// optional is where programs go that the system did not install.
	optional string
}

func NewLaunchers() Launchers { return Launchers{desktop: NewDesktop(), optional: "/opt"} }

func (l Launchers) Find(text string) (launcher.Launcher, error) {
	if path, exists := l.desktop.locate(text); exists {
		return l.named(path), nil
	}
	if _, err := os.Stat(text); err == nil {
		path, _ := filepath.Abs(text)
		return l.named(path), l.checkProgram(path)
	}
	applications := l.applications()
	index := slices.IndexFunc(applications, func(found launcher.Launcher) bool {
		return launcher.Simplified(found.Name) == launcher.Simplified(text)
	})
	if text == "" || index < 0 {
		return launcher.Launcher{}, launcher.NotFoundError{Text: text}
	}
	return applications[index], nil
}

// opened are the files that open something else, by system. Any other file has to be a
// program.
var opened = map[string][]string{
	"linux":   {entryExtension, ".jar"},
	"darwin":  {".app", ".jar"},
	"windows": {".exe", ".lnk", ".jar", ".bat", ".cmd"},
}

func (l Launchers) checkProgram(path string) error {
	extension := strings.ToLower(filepath.Ext(path))
	description, err := os.Stat(path)
	if err != nil {
		return err
	}
	if slices.Contains(opened[l.desktop.system], extension) && description.IsDir() == (extension == ".app") {
		return nil
	}
	const canExecute = 0o111
	if description.IsDir() || l.desktop.system == "windows" {
		return launcher.NotProgramError{Path: path}
	}
	if description.Mode()&canExecute != 0 {
		return nil
	}
	if extension == ".appimage" {
		return launcher.NotExecutableError{Path: path}
	}
	return launcher.NotProgramError{Path: path}
}

// named uses the name of the file when it does not say another one.
func (l Launchers) named(path string) launcher.Launcher {
	extension := filepath.Ext(path)
	name := filepath.Base(path)
	if slices.Contains([]string{".app", ".appimage", ".desktop", ".exe", ".jar", ".lnk"}, strings.ToLower(extension)) {
		name = strings.TrimSuffix(name, extension)
	}
	var entry map[string]string
	if extension == entryExtension {
		content, _ := os.ReadFile(path)
		entry = parseEntry(content)
	}
	name = cmp.Or(entry["Name"], name)
	known, _ := recognize(name)
	found := l.at(path, name, known)
	found.Flatpak = entry["X-Flatpak"]
	return found
}

const entryExtension = ".desktop"

func (l Launchers) Open(chosen launcher.Launcher) error { return l.open(chosen.Path) }

func (l Launchers) open(path string, arguments ...string) error {
	command, err := l.commandFor(path)
	if err != nil {
		return err
	}
	command.Args = append(command.Args, arguments...)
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
	done, err := dropRights(command)
	if err != nil {
		return err
	}
	defer done()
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
