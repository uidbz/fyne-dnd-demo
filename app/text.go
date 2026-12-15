package app

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// textTab shows text drags: built-in Entry and Label support, a custom
// source and a drop zone for text.
func textTab(log *eventLog) fyne.CanvasObject {
	entry := widget.NewMultiLineEntry()
	entry.SetText("Select some of this text and drag it: to the drop zone, to another window, or to a text editor.\n\nDrop text here too. Hold Shift to move instead of copy.")
	entry.Wrapping = fyne.TextWrapWord

	label := widget.NewLabel("This selectable label offers its selection when you drag it (as a copy).")
	label.Selectable = true
	label.Wrapping = fyne.TextWrapWord

	sentence := "The quick brown fox jumps over the lazy dog."
	source := newDragItem("Drag this sentence", "text source", log, func() *fyne.DragContent {
		return &fyne.DragContent{Text: sentence}
	})

	var zone *dropZone
	zone = newDropZone("text zone", "Drop text here", []string{fyne.MimeTypeText}, log, func(ev *fyne.DropEvent) {
		text := ev.Data.Text() // the content is available during Dropped
		zone.showResult(fmt.Sprintf("%q", shorten(text, 200)))
	})

	return container.NewBorder(
		widget.NewLabel("Text drags work between widgets, windows and other applications."),
		nil, nil, nil,
		container.NewGridWithRows(2,
			container.NewGridWithColumns(2, entry, container.NewVBox(label, widget.NewSeparator(), source)),
			zone,
		),
	)
}

// shorten limits text to n runes for display.
func shorten(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
