# Drag and drop for Fyne: demo

A demo application for drag and drop in [Fyne](https://fyne.io): text, files, images and custom
data, moved between widgets, windows and other applications.

It uses the `feature/dnd` branch of the [uidbz/fyne](https://github.com/uidbz/fyne) fork. That
branch adds drag and drop ([fyne-io/fyne#142](https://github.com/fyne-io/fyne/issues/142)) to
upstream Fyne `develop`, so it can be used now and proposed for upstream Fyne.

![Dragging a sentence onto a drop zone, with the event log](docs/images/text-drop.png)

## What it shows

| Tab | What to try |
|-----|-------------|
| **Text** | Select text in the Entry or the selectable Label and drag it. Drag "Drag this sentence". Drop text from a browser or editor on the zone, or into the Entry. |
| **Files** | Drop files from your file manager. Drag "Drag a new text file" into a file manager, holding Shift to move it. Drag a web link into a browser. |
| **Images** | Drag the picture, with its preview image, into the zone or another application. Drop PNG data or image files. |
| **Reorder** | Drag rows to reorder the list. Open another window, or start the app twice, and drag rows between the lists: a copy, or a move with Shift. |
| **About** | Links to the documentation. |

Every drag and drop callback is written to the **event log**. It shows the offered types, the
negotiated action, which target accepted, and when `DragFinished` arrives.

![A row being dragged, with the insertion line](docs/images/reorder-drag.png)

![A row dragged from one copy of the app to another](docs/images/two-instances.png)

## Build and run

```sh
git clone --recurse-submodules https://github.com/uidbz/fyne-dnd-demo
cd fyne-dnd-demo
go run .
```

The fork is checked out as the `fyne` submodule, and `go.mod` replaces `fyne.io/fyne/v2` with
it. You need what Fyne needs to build: a C compiler and the
[usual system packages](https://docs.fyne.io/started/).

To update to the latest drag and drop work:

```sh
git submodule update --remote fyne
```

On Linux the default build supports both X11 and Wayland, and chooses at run time. Use
`go run -tags wayland .` or `-tags x11` to build for one only.

## Platform support

| | In the app | From other apps | To other apps |
|---|---|---|---|
| Linux and BSD, Wayland | yes | yes | yes |
| Linux and BSD, X11 | yes | yes | yes |
| Windows | yes | yes | yes (compiled, not yet run) |
| macOS | yes | files, at the drop | no |
| Android, iOS, web | in the window | no | no |

Details and limitations are in the [documentation](https://github.com/uidbz/fyne/blob/feature/dnd/docs/drag-and-drop.md#10-platform-support).

## Learn more

- **[docs/walkthrough.md](docs/walkthrough.md)**: how each part of this demo uses the API, file by file.
- **[Drag and drop documentation](https://github.com/uidbz/fyne/blob/feature/dnd/docs/drag-and-drop.md)**:
  the API, the drag lifecycle, content and actions, recipes, testing, and how it works.
- **[harness/](harness/)**: the headless test setup used to test the native integrations against
  other Fyne apps, Firefox and foot.
- **[docs/upstream-proposal-142.md](docs/upstream-proposal-142.md)**: a draft post for proposing
  the work upstream on fyne-io/fyne#142.

## Tests

```sh
go test ./...
```

The tests in [app/reorder_test.go](app/reorder_test.go) show how to test drag and drop code
with the `test` package helpers (`test.DragAndDrop`, `test.Drop`, `test.DragOver`).

## License

BSD 3-Clause, like Fyne. See [LICENSE](LICENSE).
