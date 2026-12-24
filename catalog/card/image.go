package card

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	_ "image/png"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// The docs' event cover, avatar.vercel.sh/shadcn1, embedded so the WASM demo
// needs no network.
//
//go:embed photo.png
var photoPNG []byte

var coverLight, coverDark ui.ImageSource

func init() {
	img, _, err := image.Decode(bytes.NewReader(photoPNG))
	if err != nil {
		panic(err)
	}
	// brightness-60 grayscale / dark:brightness-40
	coverLight = gray(img, 0.6)
	coverDark = gray(img, 0.4)
}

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

// Image puts a full-bleed cover above the header, as an <img> first child:
// the card's top padding goes, the Clip rounds the image's corners. A 35%
// black overlay darkens the photo, as the docs' absolute aspect-video div.
func Image() {
	card := components.Card(func() {
		ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9.0), s.Position(s.Relative)).Children(func() {
			ui.Image(func() ui.ImageSource {
				if ui.Current().Theme().Dark {
					return coverDark
				}
				return coverLight
			}).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(s.RGBA(0, 0, 0, 0.35)))
		})
		components.CardHeaderAction("Design systems meetup",
			"A practical talk on component APIs, accessibility, and shipping faster.", func() {
				components.Badge("Featured", components.BadgeProps{Variant: components.BadgeSecondary})
			})
		components.CardFooterCorners(components.CardFooter(func() {
			components.Button("View Event", components.ButtonProps{}).Style(s.Width(s.Fill))
		})).Style(s.Width(s.Fill))
	})
	components.CardWithFooter(card).Style(s.Padding(0, 0, 0, 0)).Style(s.Width(384))
}
