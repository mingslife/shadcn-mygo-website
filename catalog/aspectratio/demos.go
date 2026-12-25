package aspectratio

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	_ "image/png"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The docs' photo, avatar.vercel.sh/shadcn1, embedded so the WASM demo needs
// no network.
//
//go:embed photo.png
var photoPNG []byte

var photoLight, photoDark ui.ImageSource

func init() {
	img, _, err := image.Decode(bytes.NewReader(photoPNG))
	if err != nil {
		panic(err)
	}
	photoLight = gray(img, 1)
	// dark:brightness-20
	photoDark = gray(img, 0.2)
}

// gray desaturates img and scales its light, as grayscale and brightness.
func gray(img image.Image, scale float32) ui.ImageSource {
	b := img.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			l := (r*299 + g*587 + bl*114) / 1000 >> 8
			v := uint8(float32(l)*scale + 0.5)
			out.SetRGBA(x, y, color.RGBA{R: v, G: v, B: v, A: uint8(a >> 8)})
		}
	}
	return ui.NewBitmap(out)
}

// photoBox draws the docs' grayscale photo, cover-cropped in the ratio box.
func photoBox(ratio float32) {
	components.AspectRatio(ratio, func() {
		ui.Image(func() ui.ImageSource {
			if ui.Current().Theme().Dark {
				return photoDark
			}
			return photoLight
		}).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

func Demo() {
	ui.Column().Style(s.Width(384)).Children(func() { photoBox(16.0 / 9.0) })
}

func Square() {
	ui.Column().Style(s.Width(192)).Children(func() { photoBox(1) })
}

func Portrait() {
	ui.Column().Style(s.Width(160)).Children(func() { photoBox(9.0 / 16.0) })
}

// RTL is the docs' figure: the ratio box above a centered caption, laid out
// right to left.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		ui.Column().Style(s.Width(384), s.Gap(8)).Children(func() {
			photoBox(16.0 / 9.0)
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
				ui.Text("منظر طبيعي جميل").Style(s.FontSize(14), s.FixedLineHeight(20), s.TextColor(theme.TokensOf().MutedForeground))
			})
		})
	})
}
