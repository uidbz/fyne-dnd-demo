//go:build x11

package main

/*
#cgo LDFLAGS: -lX11
#include <X11/Xlib.h>
static void moveWin(unsigned long w, int x, int y) {
	Display *d = XOpenDisplay(NULL);
	if (!d) return;
	XMoveWindow(d, w, x, y);
	XFlush(d);
	XCloseDisplay(d);
}
*/
import "C"

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

func placeWindow(w fyne.Window, x, y int) {
	if nw, ok := w.(driver.NativeWindow); ok {
		nw.RunNative(func(ctx any) {
			if c, ok := ctx.(driver.X11WindowContext); ok {
				C.moveWin(C.ulong(c.WindowHandle), C.int(x), C.int(y))
			}
		})
	}
}
