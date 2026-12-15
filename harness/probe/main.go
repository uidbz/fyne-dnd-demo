// The probe is a Fyne app for testing drag and drop: it logs every event as one line.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

var start = time.Now()

func logf(format string, args ...any) {
	fmt.Printf("%6dms "+format+"\n", append([]any{time.Since(start).Milliseconds()}, args...)...)
	os.Stdout.Sync()
}

type target struct {
	widget.BaseWidget
	name   string
	accept string // "*" or a MIME type
	moves  int
}

func (t *target) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.NRGBA{0x30, 0x60, 0x30, 0xff})
	return widget.NewSimpleRenderer(container.NewStack(bg, widget.NewLabel(t.name)))
}

func (t *target) DragEntered(ev *fyne.DropEvent) bool {
	ok := t.accept == "*"
	for _, ty := range ev.Data.Types() {
		if ty == t.accept {
			ok = true
		}
	}
	logf("%s ENTERED types=%v action=%d pos=%v accept=%v", t.name, ev.Data.Types(), ev.Action, ev.Position, ok)
	t.moves = 0
	return ok
}

func (t *target) DragMoved(ev *fyne.DropEvent) {
	t.moves++
	if t.moves == 1 {
		logf("%s MOVED action=%d", t.name, ev.Action)
	}
}

func (t *target) DragExited() { logf("%s EXITED after %d moves", t.name, t.moves) }

func (t *target) Dropped(ev *fyne.DropEvent) {
	var custom []string
	for _, ty := range ev.Data.Types() {
		if ty != fyne.MimeTypeText && ty != fyne.MimeTypeURIList {
			custom = append(custom, fmt.Sprintf("%s=%q", ty, ev.Data.Data(ty)))
		}
	}
	logf("%s DROPPED action=%d text=%q uris=%v custom=[%s]", t.name, ev.Action, ev.Data.Text(), ev.Data.URIs(), strings.Join(custom, " "))
}

type source struct {
	widget.Label
	content *fyne.DragContent
}

func (s *source) DragStarted(*fyne.DragEvent) *fyne.DragContent {
	logf("SOURCE STARTED")
	return s.content
}

func (s *source) DragFinished(a fyne.DragAction) { logf("SOURCE FINISHED action=%d", a) }

func (s *source) MouseDown(ev *desktop.MouseEvent) { logf("SOURCE MOUSEDOWN %v", ev.Position) }
func (s *source) MouseUp(ev *desktop.MouseEvent)   { logf("SOURCE MOUSEUP %v", ev.Position) }

func main() {
	title := flag.String("title", "probe", "window title")
	role := flag.String("role", "both", "source, target or both")
	accept := flag.String("accept", "*", "MIME type the target accepts, * for anything")
	text := flag.String("text", "hello from probe", "text the source offers")
	file := flag.String("file", "", "file the source offers")
	actions := flag.Int("actions", 1, "actions the source allows (1 copy, 2 move, 4 link)")
	preview := flag.Bool("preview", false, "show a preview image while dragging")
	clip := flag.Bool("clip", false, "copy text and log clipboard changes")
	posX := flag.Int("x", -1, "X11 only: move the window to this x position")
	flag.Parse()

	a := app.NewWithID("io.fyne.dndprobe." + *title)
	w := a.NewWindow(*title)
	w.SetOnDropped(func(p fyne.Position, uris []fyne.URI) { logf("WINDOW ONDROPPED pos=%v uris=%v", p, uris) })

	content := &fyne.DragContent{Text: *text, Actions: fyne.DragAction(*actions),
		Custom: map[string][]byte{"application/x-probe": []byte("probe-data")}}
	if *preview {
		img := image.NewRGBA(image.Rect(0, 0, 200, 120))
		for y := 0; y < 120; y++ {
			for x := 0; x < 200; x++ {
				img.Set(x, y, color.NRGBA{uint8(x), uint8(y * 2), 0x80, 0xc0})
			}
		}
		content.Preview = img
	}
	if *file != "" {
		content.URIs = []fyne.URI{storage.NewFileURI(*file)}
	}
	src := &source{content: content}
	src.Text = "SOURCE " + *title
	src.ExtendBaseWidget(src)
	tgt := &target{name: "TARGET-" + *title, accept: *accept}
	tgt.ExtendBaseWidget(tgt)

	switch *role {
	case "source":
		w.SetContent(src)
	case "target":
		w.SetContent(tgt)
	default:
		w.SetContent(container.NewGridWithRows(2, src, tgt))
	}
	w.Resize(fyne.NewSize(400, 300))
	if *posX >= 0 {
		w.Resize(fyne.NewSize(600, 700))
		go func() {
			time.Sleep(700 * time.Millisecond)
			fyne.Do(func() { placeWindow(w, *posX, 0) })
		}()
	}
	if *clip {
		go func() {
			time.Sleep(1500 * time.Millisecond)
			fyne.Do(func() { a.Clipboard().SetContent("copied by " + *title); logf("CLIP SET") })
			last := ""
			for range time.Tick(500 * time.Millisecond) {
				fyne.Do(func() {
					if c := a.Clipboard().Content(); c != last {
						last = c
						logf("CLIP CONTENT %q", c)
					}
				})
			}
		}()
	}
	go func() {
		for i := 0; i < 8; i++ {
			time.Sleep(500 * time.Millisecond)
			fyne.Do(func() { logf("SIZE canvas=%v", w.Canvas().Size()) })
		}
	}()
	logf("READY %s", *title)
	w.ShowAndRun()
}
