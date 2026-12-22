package drawer

import (
	s "github.com/egoist/mygo/style"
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

func Nested() {
	open := make([]*ui.Signal[bool], len(nestedTitles))
	for i := range open {
		open[i] = ui.NewSignal(false)
	}
	components.Button("Open Drawer", components.ButtonProps{Variant: components.ButtonSecondary}).Style(s.Radius(999)).OnClick(func() {
		open[0].Set(true)
	})
	for level := range nestedTitles {
		level := level
		p := responsiveDrawer(nestedTitles[level])
		p.Depth = func() int {
			n := 0
			for i := level + 1; i < len(open); i++ {
				if open[i].Get() {
					n++
				}
			}
			return n
		}
		components.Drawer(open[level], p, func() {
			components.DrawerHeader(p.Title, nestedDescriptions[level])
			placeholder(160)
			components.DrawerFooter(func() {
				if next := level + 1; next < len(open) {
					components.Button("Open "+nestedTitles[next], components.ButtonProps{Variant: components.ButtonOutline}).Style(s.Radius(999)).OnClick(func() {
						open[next].Set(true)
					})
				}
				closeButton(open[level], "Close", components.ButtonOutline)
			})
		})
	}
}
