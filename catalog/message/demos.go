package message

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// Demo is a chat: avatars, name-and-time headers and a read footer.
func Demo(c *ui.Context) {
	ui.Column(c).Width(480).Children(func() {
		components.MessageGroup(c, func() {
			components.Message(c, components.MessageStart,
				func() { components.MessageAvatar(c, "PD") },
				func() {
					components.MessageContent(c, components.MessageStart, func() {
						components.MessageHeader(c, "Pedro Duarte · 10:24")
						components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted}, "Hey, are we still on for lunch?")
					})
				})
			components.Message(c, components.MessageEnd,
				func() { components.MessageAvatar(c, "CT") },
				func() {
					components.MessageContent(c, components.MessageEnd, func() {
						components.MessageHeader(c, "Colm Tuite · 10:26")
						components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd}, "Yes! Noon works.")
						components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd}, "See you there 🍜")
						components.MessageFooter(c, "Read")
					})
				})
		})
	})
}
