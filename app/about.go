package app

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func aboutTab() fyne.CanvasObject {
	docs, _ := url.Parse("https://github.com/uidbz/fyne/blob/feature/dnd/docs/drag-and-drop.md")
	repo, _ := url.Parse("https://github.com/uidbz/fyne-dnd-demo")
	issue, _ := url.Parse("https://github.com/fyne-io/fyne/issues/142")

	text := widget.NewRichTextFromMarkdown(`## Drag and drop for Fyne

This demo uses the **feature/dnd** branch of the uidbz/fyne fork.

- **Text**: the Entry and selectable Label, a custom source and a text drop zone
- **Files**: files from and to file managers, and links
- **Images**: PNG data with a preview image
- **Reorder**: a list you reorder by dragging, also between windows and between two copies of this app

Every callback is written to the event log, so you can follow a drag.
Try the modifier keys: Shift moves, Ctrl copies (on macOS Cmd and Option).

Open another window, or start the app twice, to drag between them.`)
	text.Wrapping = fyne.TextWrapWord

	return container.NewVScroll(container.NewVBox(
		text,
		widget.NewHyperlink("Drag and drop documentation", docs),
		widget.NewHyperlink("This demo on GitHub", repo),
		widget.NewHyperlink("fyne-io/fyne#142", issue),
	))
}
