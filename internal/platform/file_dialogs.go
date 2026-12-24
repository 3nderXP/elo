package platform

import (
	"path/filepath"
	"strings"
)

type fileQuestion struct {
	title      string
	start      string
	extensions []string
	isFolder   bool
}

// patterns has both cases, because cameras and old programs write "PHOTO.JPG".
func (q fileQuestion) patterns(separator string) string {
	var patterns []string
	for _, extension := range q.extensions {
		patterns = append(patterns, "*."+extension, "*."+strings.ToUpper(extension))
	}
	return strings.Join(patterns, separator)
}

// Variables that the script of PowerShell reads, so no text becomes part of the script.
const (
	titleVariable  = "ELO_DIALOG_TITLE"
	filterVariable = "ELO_DIALOG_FILTER"
)

func (q fileQuestion) environment() []string {
	kinds := q.patterns(";")
	return []string{titleVariable + "=" + q.title, filterVariable + "=" + kinds + "|" + kinds}
}

// fileDialog is a program that shows a file window and prints the chosen path.
type fileDialog struct {
	program   string
	arguments func(fileQuestion) []string
}

var zenity = fileDialog{"zenity", func(asked fileQuestion) []string {
	arguments := []string{"--file-selection", "--title=" + asked.title, "--filename=" + asked.start + string(filepath.Separator)}
	if asked.isFolder {
		return append(arguments, "--directory")
	}
	return append(arguments, "--file-filter="+asked.patterns(" "))
}}

var kdialog = fileDialog{"kdialog", func(asked fileQuestion) []string {
	if asked.isFolder {
		return []string{"--title", asked.title, "--getexistingdirectory", asked.start}
	}
	return []string{"--title", asked.title, "--getopenfilename", asked.start, asked.patterns(" ")}
}}

var osascript = fileDialog{"osascript", func(asked fileQuestion) []string {
	question := "choose file with prompt (item 1 of argv) of type (rest of argv)"
	if asked.isFolder {
		question = "choose folder with prompt (item 1 of argv)"
	}
	script := []string{"-e", "on run argv", "-e", "POSIX path of (" + question + ")", "-e", "end run", asked.title}
	return append(script, asked.extensions...)
}}

var powershell = fileDialog{"powershell", func(asked fileQuestion) []string {
	dialog := "$dialog = New-Object System.Windows.Forms.OpenFileDialog; $dialog.Title = $env:" + titleVariable +
		"; $dialog.Filter = $env:" + filterVariable + "; $chosen = 'FileName'"
	if asked.isFolder {
		dialog = "$dialog = New-Object System.Windows.Forms.FolderBrowserDialog; $dialog.Description = $env:" + titleVariable +
			"; $chosen = 'SelectedPath'"
	}
	return []string{"-NoProfile", "-STA", "-Command", "Add-Type -AssemblyName System.Windows.Forms; " +
		"[Console]::OutputEncoding = [Text.Encoding]::UTF8; " + dialog + "; if ($dialog.ShowDialog() -eq 'OK') { $dialog.$chosen }"}
}}
