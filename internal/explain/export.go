package explain

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/parcel"
	"github.com/3nderXP/elo/internal/replica"
)

// ParcelExport lists what a .elo file will have.
func ParcelExport(planned parcel.Export, text i18n.Messages) string {
	lines := []string{contents(planned.Items, text)}
	if planned.Audience == instance.Everything {
		return strings.Join(append(lines, text.Exports.CompleteWarning), "\n")
	}
	return strings.Join(append(lines, forOthers(planned.Items, planned.LeftOut, text.Exports)...), "\n")
}

// forOthers tells what an export for other people keeps, leaves out, and may reveal.
func forOthers(items []replica.Item, leftOut []string, text i18n.ExportMessages) []string {
	var lines []string
	if slices.ContainsFunc(items, func(item replica.Item) bool { return instance.IsSettingsFile(item.Path) }) {
		lines = append(lines, text.WithSettings)
	}
	if len(leftOut) > 0 {
		lines = append(lines, text.LeftOut(leftOut))
	}
	return append(lines, text.SettingsWarning)
}

// ModpackExport lists what other people will receive.
func ModpackExport(planned modpack.Export, text i18n.Messages) string {
	lines := []string{contents(planned.Items, text)}
	if len(planned.Linked) > 0 {
		lines = append(lines, text.Exports.Linked(len(planned.Linked)))
	}
	if len(planned.Copied) > 0 {
		lines = append(lines, text.Exports.Copied(planned.Copied))
	}
	return strings.Join(append(lines, forOthers(planned.Items, planned.LeftOut, text.Exports)...), "\n")
}

// Parcel lists what an exported instance has.
func Parcel(opened parcel.Parcel, text i18n.Messages) string {
	return opened.Target.String() + "\n" + contents(opened.Items, text)
}

func contents(items []replica.Item, text i18n.Messages) string {
	if len(items) == 0 {
		return text.Exports.Contents + "\n" + text.Exports.NothingInside
	}
	return text.Exports.Contents + "\n" + strings.Join(itemLines(items, text.Replicas), "\n")
}

// itemLines makes columns, with the sizes aligned to the right.
func itemLines(items []replica.Item, text i18n.ReplicaMessages) []string {
	longestPath, longestSize := 0, 0
	for _, item := range items {
		longestPath = max(longestPath, utf8.RuneCountInString(item.Path))
		longestSize = max(longestSize, len(text.Size(item.Size)))
	}
	lines := make([]string, len(items))
	for i, item := range items {
		lines[i] = fmt.Sprintf("  %-*s  %*s  %s", longestPath, item.Path, longestSize, text.Size(item.Size), text.Files(item.Files))
	}
	return lines
}
