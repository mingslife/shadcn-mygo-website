package aspectratio

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// photoBox draws the docs' gray photo placeholder: the grayscale avatar on
// the muted box reads ≈ #d3d3d3 in light mode, darker than the muted token
// alone; in dark mode the docs brighten it (brightness-20).
func photoBox(ratio float32) {
	e := components.AspectRatio(ratio, func() {})
	e.Style(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return theme.Over(t.Muted, s.RGBA(255, 255, 255, 0.12))
		}
		return theme.Over(t.Muted, t.Foreground.Alpha(0.13))
	})))
	_ = e
}

func Demo() {
	ui.Column().Style(s.Width(384)).Children(func() { photoBox(16.0 / 9.0) })
}

func Square() {
	ui.Column().Style(s.Width(192)).Children(func() { photoBox(1) })
}

func Portrait() {
	ui.Column().Style(s.Width(160)).Children(func() { photoBox(9.0 / 16.0) })
}

// RTL is the docs' figure: the ratio box above a centered caption, laid out
// right to left.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		ui.Column().Style(s.Width(384), s.Gap(8)).Children(func() {
			photoBox(16.0 / 9.0)
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
				ui.Text("منظر طبيعي جميل").Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
			})
		})
	})
}
