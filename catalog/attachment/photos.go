package attachment

import (
	_ "embed"

	"github.com/egoist/mygo/ui"
)

// The docs' Unsplash thumbnails are embedded so the WASM demo needs no network.
//
//go:embed photos/workspace.jpg
var workspaceJPG []byte

//go:embed photos/desk.jpg
var deskJPG []byte

//go:embed photos/office.jpg
var officeJPG []byte

func decodePhoto(data []byte) ui.ImageSource {
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return bmp
}

var workspaceImage = decodePhoto(workspaceJPG)
var deskImage = decodePhoto(deskJPG)
var officeImage = decodePhoto(officeJPG)

type photo struct {
	name, meta string
	img        ui.ImageSource
}

var photos = []photo{
	{name: "workspace.png", meta: "PNG · 820 KB", img: workspaceImage},
	{name: "desk-reference.jpg", meta: "JPG · 1.1 MB", img: deskImage},
	{name: "office-reference.jpg", meta: "JPG · 940 KB", img: officeImage},
}

// Photos reuses the embedded Unsplash thumbnails in other catalog examples.
func Photos() [3]ui.ImageSource {
	return [3]ui.ImageSource{workspaceImage, deskImage, officeImage}
}
