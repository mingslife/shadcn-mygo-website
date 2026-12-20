package chart

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var months = []string{"January", "February", "March", "April", "May", "June"}

var (
	desktop = []float64{186, 305, 237, 73, 209, 214}
	mobile  = []float64{80, 200, 120, 190, 130, 140}
)

// shortMonth is the docs' tickFormatter: value.slice(0, 3).
func shortMonth(s string) string {
	if len(s) > 3 {
		return s[:3]
	}
	return s
}

// firstSeries is the docs' chart config: desktop #2563eb, mobile #60a5fa.
func firstSeries() []components.ChartSeries {
	return []components.ChartSeries{
		{Label: "Desktop", Color: ui.Hex("#2563eb"), Values: desktop},
		{Label: "Mobile", Color: ui.Hex("#60a5fa"), Values: mobile},
	}
}

func plot(c *ui.Context, p components.ChartProps, legend bool) {
	p.Tick = shortMonth
	s := firstSeries()
	ui.Column(c).Width(560).Gap(4).Children(func() {
		components.ChartBar(c, months, s, p)
		if legend {
			components.ChartLegend(c, s)
		}
	})
}

// Example is the bare BarChart: two series, no grid, axis or tooltip yet.
func Example(c *ui.Context) { plot(c, components.ChartProps{}, false) }

// ExampleGrid adds the CartesianGrid.
func ExampleGrid(c *ui.Context) { plot(c, components.ChartProps{Grid: true}, false) }

// ExampleAxis adds the XAxis.
func ExampleAxis(c *ui.Context) {
	plot(c, components.ChartProps{Grid: true, Axis: true}, false)
}

// ExampleTooltip adds the ChartTooltip; hover a band to see it.
func ExampleTooltip(c *ui.Context) {
	plot(c, components.ChartProps{Grid: true, Axis: true, Tooltip: true}, false)
}

// ExampleLegend completes the first chart with the ChartLegend.
func ExampleLegend(c *ui.Context) {
	plot(c, components.ChartProps{Grid: true, Axis: true, Tooltip: true}, true)
}

// BarDemo is the interactive card demo's plot: the theme palette
// (var(--chart-2)/var(--chart-1)), grid, axis and tooltip, over 30 days.
var days = func() []string {
	d := make([]string, 30)
	for i := range d {
		d[i] = "Apr " + strconv.Itoa(i+1)
	}
	return d
}()

// heroTick shows every fourth day starting Apr 2, as minTickGap does.
func heroTick(s string) string {
	n, _ := strconv.Atoi(s[4:])
	if (n-2)%4 == 0 {
		return s
	}
	return ""
}

var (
	desktop30 = []float64{222, 97, 167, 242, 373, 301, 245, 409, 59, 261, 327, 292, 342, 137, 120, 138, 446, 364, 243, 89, 137, 224, 138, 387, 215, 75, 383, 122, 315, 454}
	mobile30  = []float64{150, 180, 120, 260, 290, 340, 180, 320, 110, 190, 350, 210, 380, 220, 170, 190, 360, 410, 180, 150, 200, 170, 230, 290, 250, 130, 420, 180, 240, 380}
)

var activeChart = 0 // 0 desktop, 1 mobile

func sum(vs []float64) int {
	t := 0
	for _, v := range vs {
		t += int(v)
	}
	return t
}

// comma formats the total as toLocaleString: 7,324.
func comma(n int) string {
	s := strconv.Itoa(n)
	out := ""
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out += ","
		}
		out += string(ch)
	}
	return out
}

func BarDemo(c *ui.Context) {
	tk := theme.TokensOf(c)
	// The docs' hero carries theme-blue: chart-2 blue-500 for Desktop,
	// chart-1 blue-300 for Mobile, the same in light and dark.
	blue500 := theme.OKLCH(0.623, 0.214, 259.815)
	blue300 := theme.OKLCH(0.809, 0.105, 251.813)
	series := []components.ChartSeries{
		{Label: "Desktop", Color: blue500, Values: desktop30},
		{Label: "Mobile", Color: blue300, Values: mobile30},
	}
	shown := []components.ChartSeries{series[activeChart]}
	totals := []int{sum(desktop30), sum(mobile30)}

	// Full-bleed: no card, the header and plot fill the canvas.
	ui.Column(c).Fill().Background(tk.Background).Children(func() {
		// The header: title block on the left, the two totals as tabs.
		head := ui.Row(c).FillWidth().Shrink(0).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
		head.Children(func() {
			ui.Column(c).Grow(1).Justify(ui.Center).Gap(4).Padding(16, 24).Children(func() {
				ui.Text(c, "Bar Chart - Interactive").FontSize(16).FontWeight(500).TextColor(tk.Foreground)
				ui.Text(c, "Showing total visitors for the last 3 months").FontSize(14).
					TextColor(tk.MutedForeground)
			})
			for i, s := range series {
				i, s := i, s
				tab := ui.Column(c).Gap(4).Justify(ui.Center).Padding(16, 32).
					Cursor(ui.CursorPointer).FocusRing(false).Label(s.Label)
				if i > 0 {
					tab.BorderWidth(0, 0, 0, 1).BorderColor(tk.Border)
				}
				if activeChart == i {
					tab.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
				}
				tab.Children(func() {
					ui.Text(c, s.Label).FontSize(12).TextColor(tk.MutedForeground)
					ui.Text(c, comma(totals[i])).FontSize(24).FontWeight(700).
						TextColor(tk.Foreground)
				})
				if tab.Clicked() || tab.Shortcut(0, ui.KeyEnter) {
					activeChart = i
					c.Invalidate()
				}
			}
		})
		// Side room as the BarChart's margin{left:12,right:12}: the end
		// ticks overflow their bands.
		ui.Column(c).Grow(1).MinHeight(0).Padding(24, 36).FillWidth().Children(func() {
			components.ChartBar(c, days, shown, components.ChartProps{
				Height: 250, Grid: true, Axis: true, Tooltip: true,
				Square: true, Tick: heroTick,
			})
		})
	})
}

// AreaDemo draws the theme-palette data as gradient areas.
func AreaDemo(c *ui.Context) {
	tk := theme.TokensOf(c)
	s := []components.ChartSeries{
		{Label: "Desktop", Color: tk.Chart[1], Values: desktop},
		{Label: "Mobile", Color: tk.Chart[0], Values: mobile},
	}
	ui.Column(c).Width(560).Gap(4).Children(func() {
		components.ChartArea(c, months, s, components.ChartProps{Grid: true, Axis: true, Tick: shortMonth})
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

// RTL lays the chart out right to left with Arabic labels.
func RTL(c *ui.Context) {
	tk := theme.TokensOf(c)
	arMonths := []string{"يناير", "فبراير", "مارس", "أبريل", "مايو", "يونيو"}
	s := []components.ChartSeries{
		{Label: "سطح المكتب", Color: tk.Chart[1], Values: desktop},
		{Label: "الجوال", Color: tk.Chart[0], Values: mobile},
	}
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		ui.Column(c).Width(560).Gap(4).Children(func() {
			components.ChartBar(c, arMonths, s, components.ChartProps{Grid: true, Axis: true, Tooltip: true})
			components.ChartLegend(c, s)
		})
	})
}
