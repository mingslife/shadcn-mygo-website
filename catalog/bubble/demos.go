package bubble

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// Demo is a short conversation: the other side muted, one's own primary
// with a reaction chip.
func Demo(c *ui.Context) {
	ui.Column(c).Width(420).Children(func() {
		components.BubbleGroup(c, func() {
			components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted}, "Hey! How's the new dashboard coming along?")
			components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted}, "No rush — take your time 🙂")
			components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd, Reactions: "👍 2"},
				"Almost done! Shipping the charts today.")
		})
	})
}

// Variants shows each surface.
func Variants(c *ui.Context) {
	ui.Column(c).Width(420).Children(func() {
		components.BubbleGroup(c, func() {
			components.Bubble(c, components.BubbleProps{}, "Default balloon")
			components.Bubble(c, components.BubbleProps{Variant: components.BubbleSecondary}, "Secondary balloon")
			components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted}, "Muted balloon")
			components.Bubble(c, components.BubbleProps{Variant: components.BubbleOutline}, "Outline balloon")
			components.Bubble(c, components.BubbleProps{Variant: components.BubbleDestructive}, "Something went wrong.")
			components.Bubble(c, components.BubbleProps{Variant: components.BubbleGhost}, "Ghost: plain text, no balloon.")
		})
	})
}
