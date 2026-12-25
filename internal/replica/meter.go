package replica

import (
	"context"
	"errors"
	"io"

	"github.com/3nderXP/elo/internal/addon"
)

// betweenReports is small enough to cancel in the middle of a big file.
const betweenReports = 8 << 20

// Meter copies files and reports the progress by their size, because one file may have most
// of an instance.
type Meter struct {
	context     context.Context
	report      func(addon.Progress)
	name        string
	done, total int64
	shown       int
}

func NewMeter(ctx context.Context, total int64, report func(addon.Progress)) *Meter {
	return &Meter{context: ctx, report: report, total: total, shown: -1}
}

// Copy reads everything. The name appears in the progress.
func (m *Meter) Copy(name string, destination io.Writer, source io.Reader) (size int64, err error) {
	m.name = name
	for {
		if err := m.context.Err(); err != nil {
			return size, err
		}
		m.show()
		copied, err := io.CopyN(destination, source, betweenReports)
		size += copied
		m.done += copied
		if errors.Is(err, io.EOF) {
			return size, nil
		}
		if err != nil {
			return size, err
		}
	}
}

// show leaves out the progress that nobody would notice.
func (m *Meter) show() {
	const all = 100
	percent := int(min(all, all*m.done/max(1, m.total)))
	if percent == m.shown {
		return
	}
	m.shown = percent
	m.report(addon.Progress{Name: m.name, Done: percent, Total: all, IsPercent: true})
}
