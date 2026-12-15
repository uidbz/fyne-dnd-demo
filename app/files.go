package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// filesTab shows file drags: a drop zone listing dropped files, and sources
// for a file and a web link.
func filesTab(_ fyne.Window, log *eventLog) fyne.CanvasObject {
	var zone *dropZone
	zone = newDropZone("file zone", "Drop files here, for example from a file manager", []string{fyne.MimeTypeURIList}, log, func(ev *fyne.DropEvent) {
		var lines []string
		for _, u := range ev.Data.URIs() {
			lines = append(lines, describeURI(u))
		}
		zone.showResult(strings.Join(lines, "\n"))
	})

	var made fyne.URI
	status := widget.NewLabel("")
	fileSource := newDragItem("Drag a new text file", "file source", log, func() *fyne.DragContent {
		made = newDemoFile()
		if made == nil {
			return nil
		}
		// a file manager copies it, or moves it with the modifier key
		return &fyne.DragContent{URIs: []fyne.URI{made}, Actions: fyne.DragCopy | fyne.DragMove}
	})
	fileSource.finished = func(action fyne.DragAction) {
		switch action {
		case fyne.DragMove:
			status.SetText("The file was moved away from " + made.Path())
		case fyne.DragCopy:
			status.SetText("The file was copied from " + made.Path())
		default:
			status.SetText("The drag was cancelled")
		}
	}

	link, _ := storage.ParseURI("https://fyne.io/")
	linkSource := newDragItem("Drag a web link", "link source", log, func() *fyne.DragContent {
		return &fyne.DragContent{Text: link.String(), URIs: []fyne.URI{link}, Actions: fyne.DragCopy | fyne.DragLink}
	})

	return container.NewBorder(
		widget.NewLabel("Files arrive as URIs. Files dropped outside the zone reach Window.SetOnDropped, see the log."),
		nil, nil, nil,
		container.NewGridWithRows(2,
			zone,
			container.NewVBox(fileSource, linkSource, status),
		),
	)
}

// newDemoFile writes a small file to drag into other applications.
func newDemoFile() fyne.URI {
	name := fmt.Sprintf("fyne-dnd-demo-%s.txt", time.Now().Format("150405"))
	path := filepath.Join(os.TempDir(), name)
	if err := os.WriteFile(path, []byte("Dragged out of fyne-dnd-demo.\n"), 0o644); err != nil {
		fyne.LogError("Could not create the file to drag", err)
		return nil
	}
	return storage.NewFileURI(path)
}

// describeURI shows a dropped URI, with the size of local files.
func describeURI(u fyne.URI) string {
	if u.Scheme() != "file" {
		return u.String()
	}
	info, err := os.Stat(u.Path())
	if err != nil {
		return u.Path()
	}
	if info.IsDir() {
		return u.Path() + " (folder)"
	}
	return fmt.Sprintf("%s (%d bytes)", u.Path(), info.Size())
}
