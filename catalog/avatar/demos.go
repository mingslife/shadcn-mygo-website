package avatar

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The docs' GitHub portraits, embedded so the WASM demo needs no network.
//
//go:embed avatars/shadcn.jpg
var shadcnJPG []byte

//go:embed avatars/maxleiter.png
var maxleiterPNG []byte

//go:embed avatars/evilrabbit.png
var evilrabbitPNG []byte

//go:embed avatars/pranathip.png
var pranathipPNG []byte

func photo(data []byte) ui.ImageSource {
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return bmp
}

// gray desaturates a picture, as the docs' grayscale class.
func gray(data []byte) ui.ImageSource {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	b := img.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			l := uint8((r*299 + g*587 + bl*114) / 1000 >> 8)
			out.SetRGBA(x, y, color.RGBA{R: l, G: l, B: l, A: uint8(a >> 8)})
		}
	}
	return ui.NewBitmap(out)
}

var (
	shadcn     = photo(shadcnJPG)
	shadcnGray = gray(shadcnJPG)
	maxleiter  = gray(maxleiterPNG)
	evilrabbit = photo(evilrabbitPNG)
	evilGray   = gray(evilrabbitPNG)
	pranathip  = gray(pranathipPNG)
)

// ShadcnPortrait reuses the embedded portrait in other catalog examples.
func ShadcnPortrait() ui.ImageSource { return shadcn }

// TeamPortraits provides the three grayscale portraits used in group demos.
func TeamPortraits() [3]ui.ImageSource {
	return [3]ui.ImageSource{shadcnGray, maxleiter, evilGray}
}

var plusIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="M12 5v14"/></svg>`))

// green is the docs' badge green-600, green-800 in dark.
func green(c *ui.Context) ui.Color {
	if theme.TokensOf(c).Dark {
		return ui.RGB(22, 101, 52)
	}
	return ui.RGB(22, 163, 74)
}

func member(c *ui.Context, img ui.ImageSource, fallback string) {
	components.Avatar(c, components.AvatarProps{Image: img, Fallback: fallback, Ring: true})
}

func trio(c *ui.Context) {
	member(c, shadcnGray, "CN")
	member(c, maxleiter, "LR")
	member(c, evilGray, "ER")
}

// Demo is the docs hero: a portrait, a badged portrait and a counted group.
func Demo(c *ui.Context) {
	ui.Row(c).Gap(24).Center().Children(func() {
		components.Avatar(c, components.AvatarProps{Image: shadcnGray, Fallback: "CN"})
		components.Avatar(c, components.AvatarProps{Image: evilrabbit, Fallback: "ER", Badge: true, BadgeColor: green(c)})
		components.AvatarGroup(c, func() {
			trio(c)
			components.AvatarGroupCount(c, components.AvatarCountProps{Text: "+3"})
		})
	})
}

func Basic(c *ui.Context) {
	components.Avatar(c, components.AvatarProps{Image: shadcnGray, Fallback: "CN"})
}

func Badge(c *ui.Context) {
	components.Avatar(c, components.AvatarProps{Image: shadcn, Fallback: "CN", Badge: true, BadgeColor: green(c)})
}

func BadgeIcon(c *ui.Context) {
	components.Avatar(c, components.AvatarProps{Image: pranathip, Fallback: "PP", Badge: true, BadgeIcon: plusIcon})
}

func Group(c *ui.Context) {
	components.AvatarGroup(c, func() { trio(c) })
}

func GroupCount(c *ui.Context) {
	components.AvatarGroup(c, func() {
		trio(c)
		components.AvatarGroupCount(c, components.AvatarCountProps{Text: "+3"})
	})
}

func GroupCountIcon(c *ui.Context) {
	components.AvatarGroup(c, func() {
		trio(c)
		components.AvatarGroupCount(c, components.AvatarCountProps{Icon: plusIcon})
	})
}

func Sizes(c *ui.Context) {
	ui.Row(c).Gap(8).Center().Children(func() {
		components.Avatar(c, components.AvatarProps{Size: components.AvatarSmall, Image: shadcnGray, Fallback: "CN"})
		components.Avatar(c, components.AvatarProps{Image: shadcnGray, Fallback: "CN"})
		components.Avatar(c, components.AvatarProps{Size: components.AvatarLarge, Image: shadcnGray, Fallback: "CN"})
	})
}

var menuOpen bool

// Dropdown uses the avatar as a ghost round trigger, as the docs.
func Dropdown(c *ui.Context) {
	trigger := ui.Box(c).Radius(999).Cursor(ui.CursorPointer).Focusable().
		Label("Open menu").Children(func() {
		components.Avatar(c, components.AvatarProps{Image: shadcn, Fallback: "CN"})
	})
	components.DropdownMenu(c, trigger, &menuOpen, components.DropdownMenuProps{Width: 128}, func() {
		if _, picked := components.DropdownMenuItem(c, "Profile", components.DropdownMenuItemProps{}); picked {
			menuOpen = false
		}
		if _, picked := components.DropdownMenuItem(c, "Billing", components.DropdownMenuItemProps{}); picked {
			menuOpen = false
		}
		if _, picked := components.DropdownMenuItem(c, "Settings", components.DropdownMenuItemProps{}); picked {
			menuOpen = false
		}
		components.DropdownMenuSeparator(c)
		if _, picked := components.DropdownMenuItem(c, "Log out", components.DropdownMenuItemProps{Destructive: true}); picked {
			menuOpen = false
		}
	})
}

// RTL lays the hero row right to left, with an Arabic count, as the docs.
func RTL(c *ui.Context) {
	direction.Provider(c, direction.RightToLeft, func() {
		ui.Row(c).Gap(24).Center().Children(func() {
			components.Avatar(c, components.AvatarProps{Image: shadcnGray, Fallback: "CN"})
			components.Avatar(c, components.AvatarProps{Image: evilrabbit, Fallback: "ER", Badge: true, BadgeColor: green(c)})
			components.AvatarGroup(c, func() {
				trio(c)
				components.AvatarGroupCount(c, components.AvatarCountProps{Text: "+٣"})
			})
		})
	})
}
