package messagescroller

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	count = 14
	feed  ui.ScrollState
)

// Demo is a live feed: Send appends while the foot stays in view; scrolled
// up, the round jump button appears.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(380).Height(300).Gap(8).Children(func() {
		ui.Column(c).Grow(1).FillWidth().Radius(tk.Radius).
			Border(1, tk.Border).Clip().Children(func() {
			components.MessageScroller(c, &feed, count, func() {
				ui.Column(c).Gap(8).FillWidth().Padding(12).Children(func() {
					for i := 0; i < count; i++ {
						ui.Text(c, "Message "+strconv.Itoa(i+1)+" — the feed keeps its foot in view.").
							FontSize(14).TextColor(tk.Foreground)
					}
				})
			})
		})
		ui.Row(c).Gap(8).Children(func() {
			if components.Button(c, "Send a message", components.ButtonProps{Size: components.ButtonSizeSM}).Clicked() {
				count++
			}
		})
	})
}
