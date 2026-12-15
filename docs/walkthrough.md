# Walkthrough

This page explains how each part of the demo uses the drag and drop API. The API itself is
described in the
[drag and drop documentation](https://github.com/uidbz/fyne/blob/feature/dnd/docs/drag-and-drop.md).

| File | What it shows |
|------|---------------|
| [app/zone.go](../app/zone.go) | `dropZone`, a reusable `DropHoverable`, and `dragItem`, a reusable `DragSource` |
| [app/text.go](../app/text.go) | the built-in Entry and Label support, and text content |
| [app/files.go](../app/files.go) | URIs: files in and out, links, and the move action |
| [app/images.go](../app/images.go) | custom MIME types (`image/png`) and preview images |
| [app/reorder.go](../app/reorder.go) | an app-specific MIME type, insertion feedback, and moves between lists, windows and processes |
| [app/window.go](../app/window.go) | `Window.SetOnDropped` next to drop targets, and several windows |
| [app/log.go](../app/log.go) | the event log |
| [app/reorder_test.go](../app/reorder_test.go) | testing with the `test` package |

## A drop zone (zone.go)

`dropZone` implements all of `fyne.DropHoverable`:

- **`DragEntered`** looks only at `ev.Data.Types()`. The data itself is not available yet: other
  applications provide it at the drop. If it returns true, it highlights the zone.
- **`DragMoved`** is called as the pointer moves over an accepted zone. The demo only counts the
  moves, for the log.
- **`DragExited`** removes the highlight when the drag leaves without dropping.
- **`Dropped`** removes the highlight too, because `DragExited` is not called after a drop, then
  hands the event to the tab's callback, which reads the content.

## Text (text.go)

- The **Entry** and the **selectable Label** need no code: an Entry accepts dropped text and offers its
  selection, a selectable Label offers its selection.
- **`dragItem`** offers `&fyne.DragContent{Text: ...}`. With no `Actions`, it can only be copied.
- **The text zone** accepts `fyne.MimeTypeText` and reads `ev.Data.Text()` in its callback.

Try dragging text from a browser onto the zone or into the Entry, or text from the Entry into an
editor.

## Files (files.go)

- **The file zone** accepts `fyne.MimeTypeURIList` and lists `ev.Data.URIs()` with their sizes.
  Files from file managers, and links from browsers, arrive as URIs.
- **"Drag a new text file"** writes a file to the temporary directory and offers it with
  `Actions: fyne.DragCopy | fyne.DragMove`. A file manager copies it, or moves it when you hold
  the move modifier (Shift on Linux and Windows). `DragFinished` then tells the source which
  happened.
- **"Drag a web link"** offers both `Text` and `URIs`, so a browser or an editor can take whichever
  it prefers.
- **Files dropped outside the zone** reach `Window.SetOnDropped`, as files did before drag and drop
  existed. The event log shows it.

## Images (images.go)

- The picture is offered as **`image/png`** in `Custom`, with a `Text` description for
  applications that only take text.
- **`Preview`** shows the picture next to the pointer while dragging. Fyne draws it inside its
  own windows; on Wayland and Windows the system shows it everywhere.
- **The image zone** accepts `image/png` or `text/uri-list`. Inside `Dropped` it first tries the
  PNG data, then image files among the URIs. Reading inside `Dropped` matters: after the drop,
  data from other applications is no longer available.

## Reorder (reorder.go)

This is the most complete example.

**The rows.** Each row is a `rowItem`, a `DragSource`. It offers:
- its text, so the row can be dropped into a text editor;
- a JSON payload under the app's own MIME type, `application/x-fyne-dnd-demo-row`, with the id of
  its list, its position and its text;
- `Actions: fyne.DragCopy | fyne.DragMove`.

**The list.** The `reorderList` is the `DropTarget`, not the rows. The topmost `DropTarget` under
the pointer is asked, and the rows are not targets, so the list is found. Then:
- `DragEntered` accepts only the app's row type;
- `DragMoved` moves the insertion line to the gap nearest the pointer (`rowAt`);
- `Dropped` decodes the payload:
  - if it comes from **this list**, it reorders, whatever the action;
  - if it comes from **another list** (another window, or another process), it inserts the row.

**Moves.** On `fyne.DragMove`, the *source* removes the row in `DragFinished`. A reorder within
the same list already moved the row, so `Dropped` sets `reorderedHere` to tell the source not to
remove it again.

**Between processes.** The payload is an ordinary MIME type, so the same code moves rows between
two copies of the app. Run it twice and try.

## Windows (window.go)

"Open another window" creates more windows, which share the event log. Drags between them are
handled by Fyne, or by the system where Fyne cannot see other windows (Wayland). Either way, the
same callbacks are called.

## Testing (reorder_test.go)

The tests use the `test` package helpers, which go through the same steps as the real drivers:

- `test.DragAndDrop(c, from, to)` presses on the source, asks it for content, drags it to the
  target, drops, and tells the source the result.
- `test.DragAndDropWithModifier` does the same with a modifier key held, here to ask for a move.
- `test.Drop(c, pos, data)` simulates another application dropping content.
- `test.DragOver(c, pos, data)` checks whether a target would accept it.
