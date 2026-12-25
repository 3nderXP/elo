package explain

import (
	"strings"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/parcel"
	"github.com/3nderXP/elo/internal/replica"
)

// CompleteExport lists what a file with everything will have.
func CompleteExport(planned parcel.Export, text i18n.Messages) string {
	lines := []string{contents(planned.Items, text)}
	if len(planned.LeftOut) > 0 {
		lines = append(lines, text.Exports.LeftOut(planned.LeftOut))
	}
	return strings.Join(append(lines, text.Exports.CompleteWarning), "\n")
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
	if len(planned.LeftOut) > 0 {
		lines = append(lines, text.Exports.LeftOut(planned.LeftOut))
	}
	return strings.Join(append(lines, text.Exports.SettingsWarning), "\n")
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

func itemLines(items []replica.Item, text i18n.ReplicaMessages) []string {
	var lines []string
	for _, item := range items {
		lines = append(lines, "  "+text.Item(item.Path, item.Files, text.Size(item.Size)))
	}
	return lines
}
