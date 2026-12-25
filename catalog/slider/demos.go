package slider

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	demo       = ui.NewSignal(75.0)
	rangeVals  = ui.NewSignalFunc([]float64{25, 50}, slices.Equal)
	multiVals  = ui.NewSignalFunc([]float64{10, 20, 70}, slices.Equal)
	vertA      = ui.NewSignal(50.0)
	vertB      = ui.NewSignal(25.0)
	controlled = ui.NewSignalFunc([]float64{0.3, 0.7}, slices.Equal)
	disabled   = ui.NewSignal(50.0)
	rtlVal     = ui.NewSignal(75.0)
)

// Demo is the docs hero: a single thumb at 75.
func Demo() {
	components.Slider(demo, 0, 100, components.SliderProps{Step: 1, Title: "Value"}).Style(s.Width(s.Fill), s.MaxWidth(320))
}

// Range takes two values, the indicator spanning them.
func Range() {
	components.SliderMulti(rangeVals, 0, 100, components.SliderProps{Step: 5, Title: "Range"}).Style(s.Width(s.Fill), s.MaxWidth(320))
}

// Multiple takes several thumbs.
func Multiple() {
	components.SliderMulti(multiVals, 0, 100, components.SliderProps{Step: 10, Title: "Stops"}).Style(s.Width(s.Fill), s.MaxWidth(320))
}

// Vertical stacks two upright sliders, lo at the bottom.
func Vertical() {
	ui.Row().Style(s.Gap(24), s.Align(s.Center)).Children(func() {
		components.Slider(vertA, 0, 100, components.SliderProps{Step: 1, Vertical: true, Title: "Level A"}).Style(s.Height(160))
		components.Slider(vertB, 0, 100, components.SliderProps{Step: 1, Vertical: true, Title: "Level B"}).Style(s.Height(160))
	})
}

// Controlled reads the values back beside the label, as the docs'
// temperature range.
func Controlled() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("Temperature").Style(s.FontSize(14), s.FontWeight(500))
			ui.Dynamic(func() {
				vals := controlled.Get()
				parts := make([]string, len(vals))
				for i, v := range vals {
					parts[i] = strconv.FormatFloat(v, 'f', -1, 64)
				}
				ui.Text(strings.Join(parts, ", ")).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
			})
		})
		components.SliderMulti(controlled, 0, 1, components.SliderProps{Step: 0.1, Title: "Temperature"}).Style(s.Width(s.Fill))
	})
}

// Disabled fades the slider and stops it responding.
func Disabled() {
	components.Slider(disabled, 0, 100, components.SliderProps{Step: 1, Disabled: true, Title: "Value"}).Style(s.Width(s.Fill), s.MaxWidth(320))
}

// RTL mirrors the track: lo at the right, the fill from the right.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		components.Slider(rtlVal, 0, 100, components.SliderProps{Step: 1, Title: "Value"}).Style(s.Width(s.Fill))
	}).Style(s.Width(s.Fill), s.MaxWidth(320))
}
