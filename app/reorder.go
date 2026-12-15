package app

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// rowType is the app specific MIME type of a dragged row. Other windows, and
// other copies of the app, understand it; other applications see the text.
const rowType = "application/x-fyne-dnd-demo-row"

type rowPayload struct {
	List  string `json:"list"`
	Index int    `json:"index"`
	Text  string `json:"text"`
}

var listCount int

// reorderedHere records that the last drop of a row was a reorder within its
// own list, so the source must not also remove it on DragMove.
var reorderedHere bool

func reorderTab(log *eventLog) fyne.CanvasObject {
	listCount++
	l := newReorderList(fmt.Sprintf("%d/%d", os.Getpid(), listCount), log,
		[]string{"Apples", "Bananas", "Cherries", "Dates", "Elderberries", "Figs", "Grapes", "Honeydew"})
	help := widget.NewLabel("Drag rows to reorder them. Drag a row to the list of another window, or another copy " +
		"of this app, to copy it (hold Shift to move it). Rows dropped in a text editor arrive as text.")
	help.Wrapping = fyne.TextWrapWord
	return container.NewBorder(help, nil, nil, nil, container.NewVScroll(l))
}

// reorderList is a list whose rows can be dragged. The list itself is the
// DropTarget, and shows an insertion line while a row is dragged over it.
type reorderList struct {
	widget.BaseWidget
	id    string
	log   *eventLog
	items []string

	rows   *fyne.Container
	marker *canvas.Rectangle
}

func newReorderList(id string, log *eventLog, items []string) *reorderList {
	l := &reorderList{id: id, log: log, items: items}
	l.marker = canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	l.marker.Hide()
	l.rows = container.NewWithoutLayout()
	l.ExtendBaseWidget(l)
	l.rebuild()
	return l
}

func (l *reorderList) CreateRenderer() fyne.WidgetRenderer {
	return &reorderRenderer{l: l}
}

func rowHeight() float32 {
	return widget.NewLabel("Ag").MinSize().Height + theme.Padding()
}

// rowAt is the insertion index for a position within the list.
func (l *reorderList) rowAt(y float32) int {
	i := int(y/rowHeight() + 0.5)
	return max(0, min(i, len(l.items)))
}

func (l *reorderList) rebuild() {
	objs := make([]fyne.CanvasObject, 0, len(l.items)+1)
	for i, text := range l.items {
		objs = append(objs, newRowItem(l, i, text))
	}
	l.rows.Objects = append(objs, l.marker)
	l.Refresh()
}

// DragEntered implements fyne.DropTarget: only rows are accepted.
func (l *reorderList) DragEntered(ev *fyne.DropEvent) bool {
	ok := slices.Contains(ev.Data.Types(), rowType)
	l.log.add("list %s: DragEntered, accepts: %v", l.id, ok)
	return ok
}

// DragMoved implements fyne.DropHoverable: draw the insertion line.
func (l *reorderList) DragMoved(ev *fyne.DropEvent) {
	y := float32(l.rowAt(ev.Position.Y)) * rowHeight()
	l.marker.Move(fyne.NewPos(0, y-1))
	l.marker.Resize(fyne.NewSize(l.Size().Width, 3))
	l.marker.Show()
	l.marker.Refresh()
}

// DragExited implements fyne.DropHoverable.
func (l *reorderList) DragExited() {
	l.marker.Hide()
}

// Dropped implements fyne.DropTarget.
func (l *reorderList) Dropped(ev *fyne.DropEvent) {
	l.marker.Hide()
	var row rowPayload
	if err := json.Unmarshal(ev.Data.Data(rowType), &row); err != nil {
		return
	}
	at := l.rowAt(ev.Position.Y)

	if row.List == l.id {
		// within this list: always a reorder, whatever the action
		reorderedHere = true
		if row.Index < 0 || row.Index >= len(l.items) {
			return
		}
		text := l.items[row.Index]
		l.items = slices.Delete(l.items, row.Index, row.Index+1)
		if at > row.Index {
			at--
		}
		l.items = slices.Insert(l.items, at, text)
		l.log.add("list %s: moved %q to position %d", l.id, text, at)
	} else {
		reorderedHere = false
		l.items = slices.Insert(l.items, at, row.Text)
		l.log.add("list %s: received %q from list %s as %s", l.id, row.Text, row.List, actionName(ev.Action))
	}
	l.rebuild()
}

// removeRow removes a row that was moved to another list.
func (l *reorderList) removeRow(index int, text string) {
	if index >= 0 && index < len(l.items) && l.items[index] == text {
		l.items = slices.Delete(l.items, index, index+1)
		l.rebuild()
	}
}

type reorderRenderer struct {
	l *reorderList
}

func (r *reorderRenderer) Layout(size fyne.Size) {
	h := rowHeight()
	for i, o := range r.l.rows.Objects {
		if o == r.l.marker {
			continue
		}
		o.Move(fyne.NewPos(0, float32(i)*h))
		o.Resize(fyne.NewSize(size.Width, h))
	}
	r.l.rows.Resize(size)
}

func (r *reorderRenderer) MinSize() fyne.Size {
	return fyne.NewSize(200, float32(len(r.l.items)+1)*rowHeight())
}

func (r *reorderRenderer) Refresh() {
	r.Layout(r.l.Size())
	canvas.Refresh(r.l)
}

func (r *reorderRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.l.rows} }
func (r *reorderRenderer) Destroy()                     {}

// rowItem is one row: a DragSource offering the row's text and payload.
type rowItem struct {
	widget.Label
	list    *reorderList
	index   int
	dragged string // the text of the row when its drag started
}

func newRowItem(l *reorderList, index int, text string) *rowItem {
	r := &rowItem{list: l, index: index}
	r.Text = "⠿ " + text
	r.ExtendBaseWidget(r)
	return r
}

// DragStarted implements fyne.DragSource.
func (r *rowItem) DragStarted(*fyne.DragEvent) *fyne.DragContent {
	text := r.list.items[r.index]
	r.dragged = text
	payload, _ := json.Marshal(rowPayload{List: r.list.id, Index: r.index, Text: text})
	r.list.log.add("list %s: DragStarted row %q", r.list.id, text)
	reorderedHere = false
	return &fyne.DragContent{
		Text:    text, // so it can be dropped in other applications too
		Custom:  map[string][]byte{rowType: payload},
		Actions: fyne.DragCopy | fyne.DragMove,
	}
}

// DragFinished implements fyne.DragSource: a row moved to another list is
// removed here. A reorder within this list was already done by Dropped.
func (r *rowItem) DragFinished(action fyne.DragAction) {
	r.list.log.add("list %s: DragFinished with %s", r.list.id, actionName(action))
	if action == fyne.DragMove && !reorderedHere {
		r.list.removeRow(r.index, r.dragged)
	}
	reorderedHere = false
}
