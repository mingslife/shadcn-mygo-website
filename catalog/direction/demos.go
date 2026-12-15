package direction

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Demo shows the same row both ways: the window's own, and right to left.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	row := func(label string) func() {
		return func() {
			ui.Row(c).Gap(8).Children(func() {
				ui.Text(c, "1").FontSize(14).TextColor(tk.Foreground)
				ui.Text(c, "2").FontSize(14).TextColor(tk.Foreground)
				ui.Text(c, "3").FontSize(14).TextColor(tk.Foreground)
				ui.Text(c, label).FontSize(12).TextColor(tk.MutedForeground)
			})
		}
	}
	ui.Column(c).Gap(10).Children(func() {
		row("left to right")()

		components.DirectionProvider(c, components.DirectionRightToLeft, row("right to left"))
	})
}
