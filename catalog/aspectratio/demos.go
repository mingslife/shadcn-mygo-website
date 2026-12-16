package aspectratio

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// photoBox draws the docs' gray photo placeholder: the grayscale avatar on
// the muted box reads ≈ #d3d3d3 in light mode, darker than the muted token
// alone; in dark mode the docs brighten it (brightness-20).
func photoBox(c *ui.Context, ratio float32) {
	tk := theme.TokensOf(c)
	e := components.AspectRatio(c, ratio, func() {})
	if tk.Dark {
		e.Background(theme.Over(tk.Muted, ui.RGBA(255, 255, 255, 0.12)))
	} else {
		e.Background(theme.Over(tk.Muted, tk.Foreground.Alpha(0.13)))
	}
}

func Demo(c *ui.Context) {
	ui.Column(c).Width(384).Children(func() { photoBox(c, 16.0/9.0) })
}

func Square(c *ui.Context) {
	ui.Column(c).Width(192).Children(func() { photoBox(c, 1) })
}

func Portrait(c *ui.Context) {
	ui.Column(c).Width(160).Children(func() { photoBox(c, 9.0/16.0) })
}

// RTL is the docs' figure: the ratio box above a centered caption, laid out
// right to left.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		ui.Column(c).Width(384).Gap(8).Children(func() {
			photoBox(c, 16.0/9.0)
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
				ui.Text(c, "منظر طبيعي جميل").FontSize(14).
					TextColor(theme.TokensOf(c).MutedForeground)
			})
		})
	})
}
