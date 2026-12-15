package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var months = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}

// BarDemo is the docs' interactive bar chart: two series over six months.
func BarDemo(c *ui.Context) {
	tk := theme.TokensOf(c)
	s := []components.ChartSeries{
		{Label: "Desktop", Color: tk.Chart[0], Values: []float64{186, 305, 237, 73, 209, 214}},
		{Label: "Mobile", Color: tk.Chart[1], Values: []float64{80, 200, 120, 190, 130, 140}},
	}
	ui.Column(c).Width(560).Gap(4).Children(func() {
		components.ChartBar(c, months, s, components.ChartProps{})
		components.ChartLegend(c, s)
	})
}

// AreaDemo draws the same data as gradient areas.
func AreaDemo(c *ui.Context) {
	tk := theme.TokensOf(c)
	s := []components.ChartSeries{
		{Label: "Desktop", Color: tk.Chart[0], Values: []float64{186, 305, 237, 73, 209, 214}},
		{Label: "Mobile", Color: tk.Chart[1], Values: []float64{80, 200, 120, 190, 130, 140}},
	}
	ui.Column(c).Width(560).Gap(4).Children(func() {
		components.ChartArea(c, months, s, components.ChartProps{})
		components.ChartLegend(c, s)
	})
}

// PieDemo is the docs' donut with the visitors total in its hole.
func PieDemo(c *ui.Context) {
	tk := theme.TokensOf(c)
	slices := []components.ChartSlice{
		{Label: "Chrome", Value: 275, Color: tk.Chart[0]},
		{Label: "Safari", Value: 200, Color: tk.Chart[1]},
		{Label: "Firefox", Value: 187, Color: tk.Chart[2]},
		{Label: "Edge", Value: 173, Color: tk.Chart[3]},
		{Label: "Other", Value: 90, Color: tk.Chart[4]},
	}
	ui.Column(c).Center().Gap(8).Children(func() {
		components.ChartDonut(c, slices, "925", "Total visitors")
		row := ui.Row(c).Center().Gap(12)
		row.Children(func() {
			for _, s := range slices {
				s := s
				ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
					ui.Box(c).Size(8, 8).Radius(2).Background(s.Color)
					ui.Text(c, s.Label).SingleLine().FontSize(12).
						TextColor(tk.Foreground)
				})
			}
		})
	})
}
