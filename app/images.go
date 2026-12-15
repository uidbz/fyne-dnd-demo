package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // dropped JPEG files
	"image/png"
	"math"
	"os"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// imagesTab drags a generated picture as PNG data, with a preview, and shows
// pictures dropped as PNG data or as image files.
func imagesTab(log *eventLog) fyne.CanvasObject {
	picture := makePicture(160, 120)
	var encoded bytes.Buffer
	_ = png.Encode(&encoded, picture)

	source := newDragItem("Drag this picture", "picture source", log, func() *fyne.DragContent {
		return &fyne.DragContent{
			Text:    "A picture from fyne-dnd-demo",
			Custom:  map[string][]byte{fyne.MimeTypeImagePNG: encoded.Bytes()},
			Preview: picture, // shown next to the pointer while dragging
		}
	})
	shown := canvas.NewImageFromImage(picture)
	shown.FillMode = canvas.ImageFillContain
	shown.SetMinSize(fyne.NewSize(160, 120))

	dropped := canvas.NewImageFromImage(nil)
	dropped.FillMode = canvas.ImageFillContain
	var zone *dropZone
	zone = newDropZone("image zone", "Drop a picture here: PNG data, or an image file",
		[]string{fyne.MimeTypeImagePNG, fyne.MimeTypeURIList}, log, func(ev *fyne.DropEvent) {
			img, from := droppedImage(ev.Data)
			if img == nil {
				zone.showResult("That was no picture")
				return
			}
			dropped.Image = img
			dropped.Refresh()
			zone.showResult(fmt.Sprintf("%dx%d, from %s", img.Bounds().Dx(), img.Bounds().Dy(), from))
		})

	return container.NewBorder(
		widget.NewLabel("Images travel as image/png, and the preview image follows the pointer."),
		nil, nil, nil,
		container.NewGridWithColumns(2,
			container.NewVBox(source, shown),
			container.NewGridWithRows(2, zone, dropped),
		),
	)
}

// droppedImage reads PNG data, or else the first image file, from a drop.
func droppedImage(data fyne.DragData) (image.Image, string) {
	if raw := data.Data(fyne.MimeTypeImagePNG); raw != nil {
		if img, err := png.Decode(bytes.NewReader(raw)); err == nil {
			return img, "PNG data"
		}
	}
	for _, u := range data.URIs() {
		ext := strings.ToLower(u.Extension())
		if u.Scheme() != "file" || (ext != ".png" && ext != ".jpg" && ext != ".jpeg") {
			continue
		}
		f, err := os.Open(u.Path())
		if err != nil {
			continue
		}
		img, _, err := image.Decode(f)
		_ = f.Close()
		if err == nil {
			return img, u.Name()
		}
	}
	return nil, ""
}

// makePicture draws a colourful test image.
func makePicture(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(w)/2, float64(h)/2
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			c := color.NRGBA{R: uint8(255 * x / w), G: uint8(255 * y / h), B: 200, A: 255}
			if d < float64(h)/3 {
				c = color.NRGBA{R: 255, G: 210, B: 40, A: 255}
			}
			img.Set(x, y, c)
		}
	}
	return img
}
