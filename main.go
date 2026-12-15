// fyne-dnd-demo shows the drag and drop support of the uidbz/fyne fork: text,
// files, images and custom data, between widgets, windows and applications.
package main

import (
	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"

	"github.com/uidbz/fyne-dnd-demo/app"
)

func main() {
	a := fyneapp.NewWithID("io.github.uidbz.fyne-dnd-demo")
	w := app.NewMainWindow(a)
	w.Resize(fyne.NewSize(960, 680))
	w.ShowAndRun()
}
