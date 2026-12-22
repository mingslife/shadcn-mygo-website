package slider

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	demo       = 75.0
	rangeVals  = []float64{25, 50}
	multiVals  = []float64{10, 20, 70}
	vertA      = 50.0
	vertB      = 25.0
	controlled = []float64{0.3, 0.7}
	disabled   = 50.0
	rtlVal     = 75.0
)

// Demo is the docs hero: a single thumb at 75.
func Demo(c *ui.Context) {
	components.Slider(c, &demo, 0, 100, components.SliderProps{Step: 1, Title: "Value"}).Width(320)
}

// Range takes two values, the indicator spanning them.
func Range(c *ui.Context) {
	components.SliderMulti(c, &rangeVals, 0, 100, components.SliderProps{Step: 5, Title: "Range"}).Width(320)
}

// Multiple takes several thumbs.
func Multiple(c *ui.Context) {
	components.SliderMulti(c, &multiVals, 0, 100, components.SliderProps{Step: 10, Title: "Stops"}).Width(320)
}

// Vertical stacks two upright sliders, lo at the bottom.
func Vertical(c *ui.Context) {
	ui.Row(c).Gap(24).AlignItems(ui.Center).Children(func() {
		components.Slider(c, &vertA, 0, 100, components.SliderProps{Step: 1, Vertical: true, Title: "Level A"}).Height(160)
		components.Slider(c, &vertB, 0, 100, components.SliderProps{Step: 1, Vertical: true, Title: "Level B"}).Height(160)
	})
}

// Controlled reads the values back beside the label, as the docs'
// temperature range.
func Controlled(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(320).Gap(12).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, "Temperature").FontSize(14).FontWeight(500)
			parts := make([]string, len(controlled))
			for i, v := range controlled {
				parts[i] = strconv.FormatFloat(v, 'f', -1, 64)
			}
			ui.Text(c, strings.Join(parts, ", ")).FontSize(14).TextColor(tk.MutedForeground)
		})
		components.SliderMulti(c, &controlled, 0, 1, components.SliderProps{Step: 0.1, Title: "Temperature"}).FillWidth()
	})
}

// Disabled fades the slider and stops it responding.
func Disabled(c *ui.Context) {
	components.Slider(c, &disabled, 0, 100, components.SliderProps{Step: 1, Disabled: true, Title: "Value"}).Width(320)
}

// RTL mirrors the track: lo at the right, the fill from the right.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		components.Slider(c, &rtlVal, 0, 100, components.SliderProps{Step: 1, Title: "Value"}).Width(320)
	})
}
