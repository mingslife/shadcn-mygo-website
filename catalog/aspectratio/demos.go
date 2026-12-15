package aspectratio

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Demo(c *ui.Context) {
	ui.Column(c).Width(320).Children(func() {
		components.AspectRatio(c, 16.0/9.0, func() {
			// A placeholder "photo": the muted fill shows through.
			ui.Row(c).Fill().Center().Children(func() {
				ui.Text(c, "16 : 9").FontSize(14).
					TextColor(theme.TokensOf(c).MutedForeground)
			})
		})
	})
}

func Square(c *ui.Context) {
	ui.Row(c).Gap(12).Children(func() {
		for _, r := range []float32{1, 9.0 / 16.0} {
			r := r
			ui.Column(c).Width(120).Children(func() {
				components.AspectRatio(c, r, func() {
					ui.Row(c).Fill().Center().Children(func() {
						label := "1 : 1"
						if r != 1 {
							label = "9 : 16"
						}
						ui.Text(c, label).FontSize(12).
							TextColor(theme.TokensOf(c).MutedForeground)
					})
				})
			})
		}
	})
}
