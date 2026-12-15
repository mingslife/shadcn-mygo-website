package hovercard

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var open bool

func Demo(c *ui.Context) {
	anchor := ui.ButtonBase(c).Radius(999).Cursor(ui.CursorPointer).Label("@shadcn")
	anchor.Children(func() { components.Avatar(c, components.AvatarProps{Fallback: "SC"}) })
	// Card opens on hover by itself, and goes once the pointer has left both
	// the avatar and the card for a moment.
	components.HoverCard(c, anchor, &open, components.HoverCardProps{}, func() {
		ui.Row(c).Gap(10).Children(func() {
			components.Avatar(c, components.AvatarProps{Size: components.AvatarLarge, Fallback: "SC"})
			ui.Column(c).Gap(2).Children(func() {
				components.Small(c, "@shadcn")
				components.Muted(c, "Creates beauty in code.")
			})
		})
		components.Muted(c, "Joined December 2021")
	})
}
