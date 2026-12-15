package avatar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	components.Avatar(c, components.AvatarProps{Fallback: "CN"})
}

func Sizes(c *ui.Context) {
	ui.Row(c).Gap(12).Center().Children(func() {
		components.Avatar(c, components.AvatarProps{Size: components.AvatarSmall, Fallback: "SM"})
		components.Avatar(c, components.AvatarProps{Fallback: "CN"})
		components.Avatar(c, components.AvatarProps{Size: components.AvatarLarge, Fallback: "LG"})
	})
}
