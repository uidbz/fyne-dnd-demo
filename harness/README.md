# Test harness for the native integrations

These scripts test Fyne's drag and drop against real applications, with nothing appearing on
your desktop. They are how the Wayland and X11 support of the `feature/dnd` branch was tested.

| Piece | What it is |
|-------|------------|
| **headless sway** | a Wayland compositor with no screen (`WLR_BACKENDS=headless`), so windows are tiled side by side at known positions |
| **Xephyr** | an X server, run inside sway, for the X11 scenarios |
| [vptr/](vptr/) | a small Wayland client that moves a virtual pointer (`zwlr_virtual_pointer_v1`), from commands written to a FIFO |
| [probe/](probe/) | a Fyne application that logs every drag and drop event, as a source, a target, or both |

## Requirements

- Linux, with `sway`, `wayland-scanner`, `gcc`, and the libwayland and libX11 development files.
- `Xephyr` for the X11 scenarios.
- `firefox` and `foot` for the interoperability checks.
- A Go toolchain and the `fyne` submodule checked out.

## Use

```sh
./harness/setup.sh                      # builds everything into /tmp/fyne-dnd-harness ($H)
/tmp/fyne-dnd-harness/wl-matrix.sh      # Wayland scenarios
/tmp/fyne-dnd-harness/x11-matrix.sh     # X11 scenarios, inside Xephyr
/tmp/fyne-dnd-harness/wl-interop.sh     # Firefox <-> Fyne on Wayland
/tmp/fyne-dnd-harness/x11-interop.sh    # Firefox <-> Fyne on X11
/tmp/fyne-dnd-harness/stop.sh           # stops what the scripts started
```

Each scenario prints one line. It holds the end of the drag as the source saw it, and what the
target or `Window.SetOnDropped` received:

```
=== text copy: SOURCE FINISHED action=1 TARGET-B DROPPED action=1 text="hello from probe" ...
=== rejected: SOURCE FINISHED action=0
```

The action values are 1 (copy), 2 (move) and 0 (none). The full event logs are `A.log` and
`B.log` in `$H`.

## The scenarios

The **matrix** scripts start two probes side by side and drag from the left one to the right one:

- text as a copy, and as a move;
- files to a target, and to a window with only `SetOnDropped`;
- a rejected drag;
- a drag with a preview image.

They then drag several times within one window, from its source to its target, to check that
drops onto the source's own window work and that the state is clean afterwards.

The **interop** scripts drag between a probe and Firefox, in both directions, using
[page.html](page.html). This page has a draggable element and a drop zone that reports what it
received. On Wayland, foot also works as a drop target: dropped text is pasted into the terminal.

## Writing your own scenario

```sh
. $H/env                              # WAYLAND_DISPLAY and SWAYSOCK of the headless sway
$H/run-pair.sh $H/probe-wl -role source -- -role target
$H/drag.sh 320 360 960 360            # press at the first point, release at the second
grep -h "SOURCE\|TARGET" $H/A.log $H/B.log
```

Pointer commands for `$H/vptr.fifo` are `abs X Y`, `down`, `up`, `glide X1 Y1 X2 Y2 STEPS MS`
and `sleep MS`. `grim` takes a screenshot of the headless output.

## Notes

- The scripts only stop processes they started, found by their pid files.
- If Fyne windows on Xwayland report a zero size in your setup (this happened in headless sway),
  use the Xephyr scripts for X11.
- With proprietary NVIDIA drivers sway needs `--unsupported-gpu`, which the scripts pass.
