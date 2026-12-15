package app

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// dropZone is a DropTarget that accepts drags offering one of its types. It
// is highlighted while an accepted drag is over it (DropHoverable) and logs
// every callback, so the lifecycle can be followed in the event log.
type dropZone struct {
	widget.BaseWidget
	name   string
	types  []string // accepted MIME types, empty accepts anything
	log    *eventLog
	onDrop func(*fyne.DropEvent)

	bg     *canvas.Rectangle
	label  *widget.Label
	result *widget.Label
	moves  int
}

func newDropZone(name, help string, types []string, log *eventLog, onDrop func(*fyne.DropEvent)) *dropZone {
	z := &dropZone{name: name, types: types, log: log, onDrop: onDrop}
	z.bg = canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	z.bg.StrokeColor = theme.Color(theme.ColorNameInputBorder)
	z.bg.StrokeWidth = 1
	z.bg.CornerRadius = theme.InputRadiusSize()
	z.label = widget.NewLabelWithStyle(help, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	z.label.Wrapping = fyne.TextWrapWord
	z.result = widget.NewLabel("")
	z.result.Alignment = fyne.TextAlignCenter
	z.result.Wrapping = fyne.TextWrapWord
	z.ExtendBaseWidget(z)
	return z
}

func (z *dropZone) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(z.bg, container.NewPadded(container.NewVBox(z.label, z.result))))
}

func (z *dropZone) MinSize() fyne.Size {
	return z.BaseWidget.MinSize().Max(fyne.NewSize(200, 120))
}

// showResult describes what was dropped, below the zone's help text.
func (z *dropZone) showResult(text string) {
	z.result.SetText(text)
}

// DragEntered implements fyne.DropTarget: decide from the offered types only,
// the content itself is available in Dropped.
func (z *dropZone) DragEntered(ev *fyne.DropEvent) bool {
	accept := len(z.types) == 0 || slices.ContainsFunc(z.types, func(t string) bool {
		return slices.Contains(ev.Data.Types(), t)
	})
	z.log.add("%s: DragEntered %s, action %s -> %v", z.name, describeTypes(ev.Data.Types()), actionName(ev.Action), accept)
	if accept {
		z.moves = 0
		z.setHighlight(true)
	}
	return accept
}

// DragMoved implements fyne.DropHoverable.
func (z *dropZone) DragMoved(*fyne.DropEvent) {
	z.moves++
}

// DragExited implements fyne.DropHoverable. It is not called after Dropped.
func (z *dropZone) DragExited() {
	z.log.add("%s: DragExited after %d moves", z.name, z.moves)
	z.setHighlight(false)
}

// Dropped implements fyne.DropTarget.
func (z *dropZone) Dropped(ev *fyne.DropEvent) {
	z.setHighlight(false)
	z.log.add("%s: Dropped as %s at %.0f,%.0f", z.name, actionName(ev.Action), ev.Position.X, ev.Position.Y)
	z.onDrop(ev)
}

func (z *dropZone) setHighlight(on bool) {
	if on {
		z.bg.FillColor = theme.Color(theme.ColorNameSelection)
		z.bg.StrokeColor = theme.Color(theme.ColorNamePrimary)
	} else {
		z.bg.FillColor = theme.Color(theme.ColorNameInputBackground)
		z.bg.StrokeColor = theme.Color(theme.ColorNameInputBorder)
	}
	z.bg.Refresh()
}

// dragItem is a DragSource that shows a label and offers content made on demand.
type dragItem struct {
	widget.Label
	name     string
	log      *eventLog
	content  func() *fyne.DragContent
	finished func(fyne.DragAction)
}

func newDragItem(text, name string, log *eventLog, content func() *fyne.DragContent) *dragItem {
	d := &dragItem{name: name, log: log, content: content}
	d.Text = "⠿ " + text
	d.Importance = widget.HighImportance
	d.ExtendBaseWidget(d)
	return d
}

// DragStarted implements fyne.DragSource.
func (d *dragItem) DragStarted(*fyne.DragEvent) *fyne.DragContent {
	c := d.content()
	if c != nil {
		allowed := actionName(c.Actions)
		if c.Actions == fyne.DragNone {
			allowed = "copy (the default)"
		}
		d.log.add("%s: DragStarted, offering %s, allowing %s", d.name, describeTypes(c.AsData().Types()), allowed)
	}
	return c
}

// DragFinished implements fyne.DragSource.
func (d *dragItem) DragFinished(action fyne.DragAction) {
	d.log.add("%s: DragFinished with %s", d.name, actionName(action))
	if d.finished != nil {
		d.finished(action)
	}
}
