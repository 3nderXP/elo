package platform

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/3nderXP/elo/internal/loader"
)

// Java runs programs that came as a .jar, with the newest one of this computer.
type Java struct{ launchers Launchers }

func NewJava() Java { return Java{launchers: NewLaunchers()} }

// Run fails with the last lines that the program wrote.
func (j Java) Run(ctx context.Context, folder string, arguments ...string) error {
	java := newestJava(ctx, j.installed())
	if java == "" {
		return errors.Join(ctx.Err(), loader.ErrNoJava)
	}
	command := exec.CommandContext(ctx, java, arguments...)
	command.Dir = folder
	command.WaitDelay = time.Second
	output, err := command.CombinedOutput()
	if err == nil || ctx.Err() != nil {
		return ctx.Err()
	}
	if last := lastLines(string(output), 2); last != "" {
		return errors.New(last)
	}
	return err
}

// lastLines leaves out the trace of an exception, whose lines are indented.
func lastLines(output string, count int) string {
	var lines []string
	for line := range strings.Lines(output) {
		line = strings.TrimRight(line, "\r\n")
		if line != "" && !strings.HasPrefix(line, "\t") && !strings.HasPrefix(line, " ") {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines[max(0, len(lines)-count):], " ")
}

// runtimes are where the launchers keep the Java that they download, inside of the folder of the
// game, and of the settings of Legacy Launcher.
var runtimes = []string{"runtime/*/*/*", "runtime/*/*/*/jre.bundle/Contents/Home", "mojang_jre/*/*/*"}

func (j Java) installed() []string {
	desktop := j.launchers.desktop
	name := "java"
	if desktop.system == "windows" {
		name = "java.exe"
	}
	folders := []string{filepath.Join(desktop.home(), ".tlauncher")}
	for _, folder := range j.launchers.Folders() {
		folders = append(folders, folder.Path)
	}
	var found []string
	if path, exists := desktop.locate(name); exists {
		found = append(found, path)
	}
	if chosen := desktop.getenv("JAVA_HOME"); chosen != "" {
		found = append(found, filepath.Join(chosen, "bin", name))
	}
	for _, folder := range folders {
		for _, runtime := range runtimes {
			paths, _ := filepath.Glob(filepath.Join(folder, filepath.FromSlash(runtime), "bin", name))
			found = append(found, paths...)
		}
	}
	return found
}

// oldestJava is the one that the installers need.
const oldestJava = 8

func newestJava(ctx context.Context, paths []string) string {
	newest, newestVersion := "", oldestJava-1
	for _, path := range paths {
		if version := versionOfJava(ctx, path); version > newestVersion {
			newest, newestVersion = path, version
		}
	}
	return newest
}

// javaVersion knows that Java 8 calls itself 1.8.
var javaVersion = regexp.MustCompile(`version "(?:1\.)?(\d+)`)

// versionOfJava returns 0 for what does not run, such as the java of macOS that only offers a download.
func versionOfJava(ctx context.Context, path string) int {
	if description, err := os.Stat(path); err != nil || description.IsDir() {
		return 0
	}
	output, err := exec.CommandContext(ctx, path, "-version").CombinedOutput()
	found := javaVersion.FindSubmatch(output)
	if err != nil || found == nil {
		return 0
	}
	version, _ := strconv.Atoi(string(found[1]))
	return version
}
