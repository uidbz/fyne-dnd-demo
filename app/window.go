package app

import (
	"fmt"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

var (
	sharedLog   *eventLog
	windowCount int
)

// NewMainWindow creates the demo window. More windows can be opened from it,
// they share the event log so drags between them can be followed.
func NewMainWindow(a fyne.App) fyne.Window {
	sharedLog = newEventLog()
	return newDemoWindow(a)
}

func newDemoWindow(a fyne.App) fyne.Window {
	windowCount++
	id := windowCount
	title := fmt.Sprintf("Drag and drop demo, window %d (process %d)", id, os.Getpid())
	w := a.NewWindow(title)

	// Files nobody else accepts reach the window callback, as before drag and drop.
	w.SetOnDropped(func(pos fyne.Position, uris []fyne.URI) {
		sharedLog.add("window %d: SetOnDropped at %.0f,%.0f with %d URIs", id, pos.X, pos.Y, len(uris))
	})

	tabs := container.NewAppTabs(
		container.NewTabItem("Text", textTab(sharedLog)),
		container.NewTabItem("Files", filesTab(w, sharedLog)),
		container.NewTabItem("Images", imagesTab(sharedLog)),
		container.NewTabItem("Reorder", reorderTab(sharedLog)),
		container.NewTabItem("About", aboutTab()),
	)

	another := widget.NewButton("Open another window", func() {
		nw := newDemoWindow(a)
		nw.Resize(fyne.NewSize(960, 680))
		nw.Show()
	})
	main := container.NewBorder(nil, container.NewPadded(another), nil, nil, tabs)

	split := container.NewHSplit(main, sharedLog.view())
	split.Offset = 0.62
	w.SetContent(split)
	return w
}
