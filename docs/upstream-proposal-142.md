# Draft post for fyne-io/fyne#142

This is a draft for proposing the drag and drop work upstream. **It has not been posted.**
Before posting:
- review and adjust it;
- check that the branch links work;
- decide whether to mention which tools helped write the code. The #449 thread did, and
  maintainers appreciate knowing.

---

Hi! I have been working on drag and drop, building on the API discussion in #5863 and the
feedback there. Before turning it into pull requests, I would like your opinion on the API.

**The API** is small and only about content. Cursors stay with `desktop.Cursorable`, as
suggested in #5863:

```go
type DragSource interface {
	DragStarted(*DragEvent) *DragContent // nil: no drag and drop, Draggable continues
	DragFinished(DragAction)             // DragNone if cancelled or rejected
}

type DropTarget interface {
	DragEntered(*DropEvent) bool // accept or reject, from ev.Data.Types()
	Dropped(*DropEvent)          // the content is available here
}

type DropHoverable interface { // optional, for insertion markers and highlights
	DropTarget
	DragMoved(*DropEvent)
	DragExited()
}

type DragContent struct {
	Text    string
	URIs    []URI
	Custom  map[string][]byte // other MIME types
	Actions DragAction        // DragCopy (default), DragMove, DragLink
	Preview image.Image       // optional, shown next to the pointer
}
```

`DropEvent` has the position, a `DragData` (`Types()`, `Text()`, `URIs()`, `Data(mime)`) and the
negotiated action.

**The same API works for every kind of drag:**
- between objects, and between windows of the app;
- from and to other applications. Text, files and custom MIME types are mapped to the
  platform formats: XDND targets on X11, `wl_data_device` on Wayland, clipboard formats on
  Windows.

**Compatibility:**
- `Window.SetOnDropped` keeps working: it receives files no `DropTarget` accepted, always as a
  copy.
- `Draggable` keeps working: a `DragSource` only takes the gesture when it returns content, and
  a `Draggable` inside it (an Entry's scroll bar, for example) still comes first.

**What exists today**, on [uidbz/fyne `feature/dnd`](https://github.com/uidbz/fyne/tree/feature/dnd),
based on `develop`:
- the API and an in-process engine, used by the GLFW, mobile and test drivers, with test helpers
  (`test.DragAndDrop`, `test.Drop`, `test.DragOver`);
- native integration on Wayland and X11. It is tested between Fyne apps and with Firefox, in
  both directions, in headless sway and Xephyr;
- Windows (OLE): it compiles, but I have not run it on Windows yet;
- `widget.Entry` and selectable `widget.Label` text drags;
- a fyne_demo tab, and [documentation](https://github.com/uidbz/fyne/blob/feature/dnd/docs/drag-and-drop.md).

A demo application is at [uidbz/fyne-dnd-demo](https://github.com/uidbz/fyne-dnd-demo).

**One part needs discussion: GLFW's Wayland data device.** GLFW creates its own version 1
`wl_data_device`, and it gets in the way:
- mutter only serves the newest device of a client;
- wlroots treats GLFW destroying its offer, when a drag without files enters, as the end of the
  drop.

The branch currently points GLFW at our own data device by finding the pointer in GLFW's
state, and forwards the clipboard events to GLFW. It works, but a small change in GLFW would be
cleaner: an init hint for taking over the data device. Would you prefer that I propose that to
go-gl/glfw first?

**Not done yet:**
- macOS native integration (it has the in-process engine and GLFW's file drops);
- drag images over other applications on X11;
- testing on GNOME and KDE.

**If the direction looks right**, I would split it into several pull requests:
1. the API, the in-process engine, the test helpers and docs;
2. Entry and Label support;
3. Wayland;
4. X11;
5. Windows.

I'm happy to change names or the shape of the API before anything is reviewed in detail. What
do you think?
