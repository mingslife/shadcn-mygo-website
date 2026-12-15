package badge

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	components.Badge(c, "Badge", components.BadgeProps{})
}

func Variants(c *ui.Context) {
	ui.Row(c).Gap(8).Children(func() {
		components.Badge(c, "Default", components.BadgeProps{})
		components.Badge(c, "Secondary", components.BadgeProps{Variant: components.BadgeSecondary})
		components.Badge(c, "Destructive", components.BadgeProps{Variant: components.BadgeDestructive})
		components.Badge(c, "Outline", components.BadgeProps{Variant: components.BadgeOutline})
	})
}
