package scrollarea

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var tags = []string{
	"Accessibility", "Adaptive", "Animation", "Arrow", "Audio", "Avatar",
	"Badge", "Battery", "Block", "Bluetooth", "Bookmark", "Border", "Breadcrumb",
	"Button", "Calendar", "Camera", "Card", "Carousel", "Chart", "Checkbox",
}

func Demo(c *ui.Context) {
	components.ScrollArea(c, components.ScrollAreaProps{Height: 200, Width: 300}, func() {
		ui.Column(c).Gap(0).FillWidth().Children(func() {
			for _, tag := range tags {
				ui.Row(c).Padding(8, 4).FillWidth().Children(func() {
					components.Small(c, "v1.2.0-beta."+tag)
				})
				components.Separator(c, components.SeparatorHorizontal)
			}
		})
	})
}
