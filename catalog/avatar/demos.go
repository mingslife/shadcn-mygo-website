package avatar

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"

	s "github.com/egoist/mygo/style"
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

// ShadcnGrayPortrait provides the grayscale portrait used in other examples.
func ShadcnGrayPortrait() ui.ImageSource { return shadcnGray }

// TeamPortraits provides the three grayscale portraits used in group demos.
func TeamPortraits() [3]ui.ImageSource {
	return [3]ui.ImageSource{shadcnGray, maxleiter, evilGray}
}

var plusIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="M12 5v14"/></svg>`))

// green is the docs' badge green-600, green-800 in dark.
func green() s.Color {
	return theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return s.RGB(22, 101, 52)
		}
		return s.RGB(22, 163, 74)
	})
}

func member(img ui.ImageSource, fallback string) {
	components.Avatar(components.AvatarProps{Image: img, Fallback: fallback, Ring: true})
}

func trio() {
	member(shadcnGray, "CN")
	member(maxleiter, "LR")
	member(evilGray, "ER")
}

// Demo is the docs hero: a portrait, a badged portrait and a counted group.
func Demo() {
	// gap-6 md:gap-12: the docs' preview is desktop wide, so 48.
	ui.Row().Style(s.Gap(48), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		components.Avatar(components.AvatarProps{Image: shadcnGray, Fallback: "CN"})
		components.Avatar(components.AvatarProps{Image: evilrabbit, Fallback: "ER", Badge: true, BadgeColor: green()})
		components.AvatarGroup(func() {
			trio()
			components.AvatarGroupCount(components.AvatarCountProps{Text: "+3"})
		})
	})
}

func Basic() {
	components.Avatar(components.AvatarProps{Image: shadcnGray, Fallback: "CN"})
}

func Badge() {
	components.Avatar(components.AvatarProps{Image: shadcn, Fallback: "CN", Badge: true, BadgeColor: green()})
}

func BadgeIcon() {
	components.Avatar(components.AvatarProps{Image: pranathip, Fallback: "PP", Badge: true, BadgeIcon: plusIcon})
}

func Group() {
	components.AvatarGroup(func() { trio() })
}

func GroupCount() {
	components.AvatarGroup(func() {
		trio()
		components.AvatarGroupCount(components.AvatarCountProps{Text: "+3"})
	})
}

func GroupCountIcon() {
	components.AvatarGroup(func() {
		trio()
		components.AvatarGroupCount(components.AvatarCountProps{Icon: plusIcon})
	})
}

func Sizes() {
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		components.Avatar(components.AvatarProps{Size: components.AvatarSmall, Image: shadcnGray, Fallback: "CN"})
		components.Avatar(components.AvatarProps{Image: shadcnGray, Fallback: "CN"})
		components.Avatar(components.AvatarProps{Size: components.AvatarLarge, Image: shadcnGray, Fallback: "CN"})
	})
}

var menuOpen = ui.NewSignal(false)

// Dropdown uses the avatar as a ghost round trigger, as the docs'
// Button variant="ghost" size="icon" className="rounded-full".
func Dropdown() {
	trigger := components.Button("", components.ButtonProps{
		Variant: components.ButtonGhost, Size: components.ButtonSizeIcon, Title: "Open menu",
	}).Style(s.Radius(999))
	trigger.Children(func() {
		components.Avatar(components.AvatarProps{Image: shadcn, Fallback: "CN"})
	})
	components.DropdownMenu(trigger, menuOpen, components.DropdownMenuProps{Width: 128}, func() {
		components.DropdownMenuItem("Profile", components.DropdownMenuItemProps{}).OnClick(func() { menuOpen.Set(false) })
		components.DropdownMenuItem("Billing", components.DropdownMenuItemProps{}).OnClick(func() { menuOpen.Set(false) })
		components.DropdownMenuItem("Settings", components.DropdownMenuItemProps{}).OnClick(func() { menuOpen.Set(false) })
		components.DropdownMenuSeparator()
		components.DropdownMenuItem("Log out", components.DropdownMenuItemProps{Destructive: true}).OnClick(func() { menuOpen.Set(false) })
	})
}

// RTL lays the hero row right to left, with an Arabic count, as the docs.
func RTL() {
	direction.Provider(direction.RightToLeft, func() {
		ui.Row().Style(s.Gap(48), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			components.Avatar(components.AvatarProps{Image: shadcnGray, Fallback: "CN"})
			components.Avatar(components.AvatarProps{Image: evilrabbit, Fallback: "ER", Badge: true, BadgeColor: green()})
			components.AvatarGroup(func() {
				trio()
				components.AvatarGroupCount(components.AvatarCountProps{Text: "+٣"})
			})
		})
	})
}
