package app

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// eventLog lists the drag and drop events of all windows, newest first.
type eventLog struct {
	mu    sync.Mutex
	lines []string
	list  *widget.List
	start time.Time
}

const maxLogLines = 500

func newEventLog() *eventLog {
	l := &eventLog{start: time.Now()}
	l.list = widget.NewList(
		func() int {
			l.mu.Lock()
			defer l.mu.Unlock()
			return len(l.lines)
		},
		func() fyne.CanvasObject {
			lbl := widget.NewLabel("")
			lbl.Truncation = fyne.TextTruncateEllipsis
			return lbl
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			l.mu.Lock()
			defer l.mu.Unlock()
			if id < len(l.lines) {
				o.(*widget.Label).SetText(l.lines[id])
			}
		})
	return l
}

// add records an event. It must be called on the main goroutine, like every
// drag and drop callback.
func (l *eventLog) add(format string, args ...any) {
	line := fmt.Sprintf("%6.1fs  ", time.Since(l.start).Seconds()) + fmt.Sprintf(format, args...)
	l.mu.Lock()
	l.lines = append([]string{line}, l.lines...)
	if len(l.lines) > maxLogLines {
		l.lines = l.lines[:maxLogLines]
	}
	l.mu.Unlock()
	l.list.Refresh()
}

func (l *eventLog) view() fyne.CanvasObject {
	clear := widget.NewButton("Clear", func() {
		l.mu.Lock()
		l.lines = nil
		l.mu.Unlock()
		l.list.Refresh()
	})
	title := widget.NewLabelWithStyle("Event log", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return container.NewBorder(container.NewBorder(nil, nil, title, clear), nil, nil, nil, l.list)
}

// actionName describes a fyne.DragAction for the log.
func actionName(a fyne.DragAction) string {
	switch a {
	case fyne.DragCopy:
		return "copy"
	case fyne.DragMove:
		return "move"
	case fyne.DragLink:
		return "link"
	case fyne.DragNone:
		return "none"
	}
	var parts []string
	for _, bit := range []fyne.DragAction{fyne.DragCopy, fyne.DragMove, fyne.DragLink} {
		if a&bit != 0 {
			parts = append(parts, actionName(bit))
		}
	}
	return strings.Join(parts, "|")
}

// describeTypes shortens a list of offered MIME types for the log.
func describeTypes(types []string) string {
	if len(types) == 0 {
		return "(no types)"
	}
	return strings.Join(types, ", ")
}
