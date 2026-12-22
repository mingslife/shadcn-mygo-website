package drawer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var nestedTitles = [...]string{"Drawer", "Nested Drawer", "Third Drawer", "Fourth Drawer"}
var nestedDescriptions = [...]string{
	"Open another drawer from the same direction.",
	"The parent drawer stays mounted behind this one.",
	"Two drawers are stacked behind this one.",
	"This is the frontmost drawer in the stack.",
}

func Nested(c *ui.Context) {
	button := components.Button(c, "Open Drawer", components.ButtonProps{Variant: components.ButtonSecondary}).Radius(999)
	open := ui.Local(button, "stack", func() [len(nestedTitles)]bool { return [len(nestedTitles)]bool{} })
	if button.Clicked() {
		open[0] = true
	}
	var show func(int)
	show = func(level int) {
		p := responsiveDrawer(c, nestedTitles[level])
		for i := level + 1; i < len(open) && open[i]; i++ {
			p.StackDepth++
		}
		components.Drawer(c, &open[level], p, func() {
			components.DrawerHeader(c, p.Title, nestedDescriptions[level])
			placeholder(c, 160)
			components.DrawerFooter(c, func() {
				if next := level + 1; next < len(open) {
					if components.Button(c, "Open "+nestedTitles[next], components.ButtonProps{Variant: components.ButtonOutline}).Radius(999).Clicked() {
						open[next] = true
						c.Invalidate()
					}
				}
				closeButton(c, &open[level], "Close", components.ButtonOutline)
			})
			if next := level + 1; next < len(open) {
				show(next)
			}
		})
	}
	show(0)
}
