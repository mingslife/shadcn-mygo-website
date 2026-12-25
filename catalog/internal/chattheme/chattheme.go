// Package chattheme carries the docs' theme-blue tokens and portraits for
// the conversation previews (Message, Message Scroller, Bubble).
package chattheme

import (
	_ "embed"
	_ "image/jpeg"
	_ "image/png"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The docs' portraits, embedded so the WASM demos need no network.
var (
	//go:embed avatars/02.png
	a02 []byte
	//go:embed avatars/03.png
	a03 []byte
	//go:embed avatars/10.png
	a10 []byte
	//go:embed avatars/shadcn.jpg
	shadcnJPG []byte
)

var portraits = map[string]ui.ImageSource{}
var shadcnPortrait ui.ImageSource

func photo(data []byte) ui.ImageSource {
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return bmp
}

// ShadcnPortrait returns the official documentation avatar.
func ShadcnPortrait() ui.ImageSource {
	if shadcnPortrait == nil {
		shadcnPortrait = photo(shadcnJPG)
	}
	return shadcnPortrait
}

// Portrait returns the docs' avatar by number, as /avatars/NN.png:
// "02" the rabbit, "03" the teammate, "10" the reader.
func Portrait(id string) ui.ImageSource {
	if p, ok := portraits[id]; ok {
		return p
	}
	var data []byte
	switch id {
	case "02":
		data = a02
	case "03":
		data = a03
	case "10":
		data = a10
	default:
		return nil
	}
	p := photo(data)
	portraits[id] = p
	return p
}

// Tokens recolors the neutral tokens with the docs' theme-blue primary.
func Tokens() theme.Tokens {
	c := ui.Current()
	t := theme.Light()
	if c.Theme().Dark {
		t = theme.Dark()
	}
	t.PrimaryForeground = theme.OKLCH(0.97, 0.014, 254.604)
	if t.Dark {
		t.Primary = theme.OKLCH(0.424, 0.199, 265.638)
		t.Secondary = theme.OKLCH(0.274, 0.006, 286.033)
	} else {
		t.Primary = theme.OKLCH(0.488, 0.243, 264.376)
		t.Secondary = theme.OKLCH(0.967, 0.001, 286.375)
		t.SecondaryForeground = theme.OKLCH(0.21, 0.006, 285.885)
	}
	return t
}

// With builds content under the blue tokens.
func With(content func()) ui.Element {
	return theme.WithTokens(Tokens(), content)
}
