package app

import (
	"runtime"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/assert"
)

// rowCenter is the canvas position of the middle of row i of a list at the
// top left of the canvas.
func rowCenter(i int) fyne.Position {
	return fyne.NewPos(40, (float32(i)+0.5)*rowHeight())
}

func showLists(t *testing.T, lists ...*reorderList) fyne.Canvas {
	t.Helper()
	objs := make([]fyne.CanvasObject, len(lists))
	for i, l := range lists {
		objs[i] = l
	}
	w := test.NewWindow(container.NewGridWithColumns(len(objs), objs...))
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(float32(300*len(objs)), 400))
	return w.Canvas()
}

func TestReorderList_ReordersWithinList(t *testing.T) {
	test.NewTempApp(t)
	l := newReorderList("a", newEventLog(), []string{"one", "two", "three", "four"})
	c := showLists(t, l)

	// drag "one" below "three": the insertion point between rows 2 and 3
	test.DragAndDrop(c, rowCenter(0), fyne.NewPos(40, 3*rowHeight()))
	assert.Equal(t, []string{"two", "three", "one", "four"}, l.items)
}

func TestReorderList_CopiesAndMovesBetweenLists(t *testing.T) {
	test.NewTempApp(t)
	log := newEventLog()
	a := newReorderList("a", log, []string{"one", "two"})
	b := newReorderList("b", log, []string{"x"})
	c := showLists(t, a, b)
	intoB := fyne.NewPos(340, rowHeight()) // after "x" in the second list

	test.DragAndDrop(c, rowCenter(0), intoB)
	assert.Equal(t, []string{"one", "two"}, a.items, "a copy by default")
	assert.Equal(t, []string{"x", "one"}, b.items)

	test.DragAndDropWithModifier(c, rowCenter(1), intoB, moveModifier())
	assert.Equal(t, []string{"one"}, a.items, "a move removes the row from its list")
	assert.Equal(t, []string{"x", "two", "one"}, b.items)
}

func TestReorderList_RejectsOtherContent(t *testing.T) {
	test.NewTempApp(t)
	l := newReorderList("a", newEventLog(), []string{"one"})
	c := showLists(t, l)

	assert.False(t, test.DragOver(c, rowCenter(0), (&fyne.DragContent{Text: "hello"}).AsData()))
}

func TestDropZones(t *testing.T) {
	test.NewTempApp(t)
	log := newEventLog()
	var got string
	zone := newDropZone("zone", "Drop text", []string{fyne.MimeTypeText}, log, func(ev *fyne.DropEvent) {
		got = ev.Data.Text()
	})
	w := test.NewWindow(zone)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(300, 200))

	action := test.Drop(w.Canvas(), fyne.NewPos(100, 100), (&fyne.DragContent{Text: "hi"}).AsData())
	assert.Equal(t, fyne.DragCopy, action)
	assert.Equal(t, "hi", got)
	assert.NotEmpty(t, log.lines, "the lifecycle is logged")

	files := (&fyne.DragContent{URIs: []fyne.URI{newDemoFile()}}).AsData()
	assert.Equal(t, fyne.DragNone, test.Drop(w.Canvas(), fyne.NewPos(100, 100), files), "a text zone rejects files")
}

// moveModifier is the modifier key that asks for a move on this platform.
func moveModifier() fyne.KeyModifier {
	if runtime.GOOS == "darwin" {
		return fyne.KeyModifierSuper
	}
	return fyne.KeyModifierShift
}
