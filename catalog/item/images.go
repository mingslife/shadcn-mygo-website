package item

import (
	_ "embed"

	"github.com/egoist/mygo/ui"
)

// Music covers are from avatar.vercel.sh, as in the official item-image.
//go:embed assets/midnight.png
var midnightPNG []byte

//go:embed assets/coffee.png
var coffeePNG []byte

//go:embed assets/digital.png
var digitalPNG []byte

// Model photos are the official Unsplash images: Valeria Reverdo, Michael
// Oeser, and Cherry Laithang, respectively.
//go:embed assets/model-small.jpg
var modelSmallJPG []byte

//go:embed assets/model-large.jpg
var modelLargeJPG []byte

//go:embed assets/model-mini.jpg
var modelMiniJPG []byte

func decodeItemImage(data []byte) ui.ImageSource {
	image, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return image
}

var musicImageSet = [3]ui.ImageSource{decodeItemImage(midnightPNG), decodeItemImage(coffeePNG), decodeItemImage(digitalPNG)}
var modelImageSet = [3]ui.ImageSource{decodeItemImage(modelSmallJPG), decodeItemImage(modelLargeJPG), decodeItemImage(modelMiniJPG)}

func musicImages() [3]ui.ImageSource {
	return musicImageSet
}

func modelImages() [3]ui.ImageSource {
	return modelImageSet
}
