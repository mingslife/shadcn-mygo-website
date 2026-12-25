package chart

import (
	"strconv"

	"github.com/egoist/mygo/style"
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
		{Label: "Desktop", Color: style.Hex("#2563eb"), Values: desktop},
		{Label: "Mobile", Color: style.Hex("#60a5fa"), Values: mobile},
	}
}

func plot(p components.ChartProps) {
	p.Tick = shortMonth
	s := firstSeries()
	ui.Column().Style(style.Width(560), style.Gap(4)).Children(func() {
		components.ChartBar(months, s, p)
	})
}

// Example is the bare BarChart: two series, no grid, axis or tooltip yet.
func Example() { plot(components.ChartProps{}) }

// ExampleGrid adds the CartesianGrid.
func ExampleGrid() { plot(components.ChartProps{Grid: true}) }

// ExampleAxis adds the XAxis.
func ExampleAxis() {
	plot(components.ChartProps{Grid: true, Axis: true})
}

// ExampleTooltip adds the ChartTooltip; hover a band to see it.
func ExampleTooltip() {
	plot(components.ChartProps{Grid: true, Axis: true, Tooltip: true})
}

// ExampleLegend completes the first chart with the ChartLegend.
func ExampleLegend() {
	s := firstSeries()
	ui.Column().Style(style.Width(560), style.Gap(4)).Children(func() {
		components.ChartBar(months, s, components.ChartProps{Grid: true, Axis: true, Tooltip: true, Tick: shortMonth})
		components.ChartLegend(s)
	})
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

var activeChart = ui.NewSignal(0) // 0 desktop, 1 mobile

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

func BarDemo() {
	tk := theme.TokensOf()
	// The docs' hero carries theme-blue: chart-2 blue-500 for Desktop,
	// chart-1 blue-300 for Mobile, the same in light and dark.
	blue500 := theme.OKLCH(0.623, 0.214, 259.815)
	blue300 := theme.OKLCH(0.809, 0.105, 251.813)
	series := []components.ChartSeries{
		{Label: "Desktop", Color: blue500, Values: desktop30},
		{Label: "Mobile", Color: blue300, Values: mobile30},
	}
	totals := []int{sum(desktop30), sum(mobile30)}

	// Full-bleed: no card, the header and plot fill the canvas.
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tk.Background)).Children(func() {
		ui.Dynamic(func() {
			active := activeChart.Get()
			// The header: title block on the left, the two totals as tabs.
			head := ui.Row().Style(style.Width(style.Fill), style.NoShrink(true), style.BorderColor(tk.Border), style.BorderWidth(0, 0, 1, 0))
			head.Children(func() {
				ui.Column().Style(style.Grow(1), style.Justify(style.Center), style.Gap(4), style.Padding(0, 24)).Children(func() {
					ui.Text("Bar Chart - Interactive").Style(style.FontSize(16), style.FontWeight(500), style.TextColor(tk.Foreground))
					ui.Text("Showing total visitors for the last 3 months").Style(style.FontSize(14), style.TextColor(tk.MutedForeground))
				})
				for i, s := range series {
					i, s := i, s
					tab := ui.Column().Style(style.Gap(4), style.Justify(style.Center), style.Padding(24, 32), style.Cursor(style.CursorPointer)).FocusRing(false).Label(s.Label)
					if i > 0 {
						tab.Style(style.BorderWidth(0, 0, 0, 1)).Style(style.BorderColor(tk.Border))
					}
					if active == i {
						tab.Style(style.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5))))
					}
					tab.Children(func() {
						ui.Text(s.Label).Style(style.FontSize(12), style.FixedLineHeight(16), style.TextColor(tk.MutedForeground))
						ui.Text(comma(totals[i])).Style(style.FontSize(30), style.FixedLineHeight(30), style.FontWeight(700), style.TextColor(tk.Foreground))
					})
					tab.OnClick(func() { activeChart.Set(i) })
				}
			})
			// Side room as the BarChart's margin{left:12,right:12}: the end
			// ticks overflow their bands.
			ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(24, 36), style.Width(style.Fill)).Children(func() {
				components.ChartBar(days, []components.ChartSeries{series[active]}, components.ChartProps{
					Height: 250, Grid: true, Axis: true, Tooltip: true,
					Square: true, Tick: heroTick,
				})
			})
		})
	})
}

// AreaDemo draws the theme-palette data as gradient areas.
func AreaDemo() {
	tk := theme.TokensOf()
	s := []components.ChartSeries{
		{Label: "Desktop", Color: tk.Chart[1], Values: desktop},
		{Label: "Mobile", Color: tk.Chart[0], Values: mobile},
	}
	ui.Column().Style(style.Width(560), style.Gap(4)).Children(func() {
		components.ChartArea(months, s, components.ChartProps{Grid: true, Axis: true, Tick: shortMonth})
		components.ChartLegend(s)
	})
}

// PieDemo is the docs' donut with the visitors total in its hole.
func PieDemo() {
	tk := theme.TokensOf()
	slices := []components.ChartSlice{
		{Label: "Chrome", Value: 275, Color: tk.Chart[0]},
		{Label: "Safari", Value: 200, Color: tk.Chart[1]},
		{Label: "Firefox", Value: 187, Color: tk.Chart[2]},
		{Label: "Edge", Value: 173, Color: tk.Chart[3]},
		{Label: "Other", Value: 90, Color: tk.Chart[4]},
	}
	ui.Column().Style(style.Align(style.Center), style.Justify(style.Center), style.Gap(8)).Children(func() {
		components.ChartDonut(slices, "925", "Total visitors")
		row := ui.Row().Style(style.Align(style.Center), style.Justify(style.Center), style.Gap(12))
		row.Children(func() {
			for _, s := range slices {
				s := s
				ui.Row().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
					ui.Box().Style(style.Width(8), style.Height(8), style.Radius(2), style.Background(s.Color))
					ui.Text(s.Label).Style(style.SingleLine(true), style.FontSize(12), style.TextColor(tk.Foreground))
				})
			}
		})
	})
}

// RTL lays the chart out right to left with Arabic labels.
func RTL() {
	tk := theme.TokensOf()
	arMonths := []string{"يناير", "فبراير", "مارس", "أبريل", "مايو", "يونيو"}
	s := []components.ChartSeries{
		{Label: "سطح المكتب", Color: tk.Chart[1], Values: desktop},
		{Label: "الجوال", Color: tk.Chart[0], Values: mobile},
	}
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		ui.Column().Style(style.Width(560), style.Gap(4)).Children(func() {
			components.ChartBar(arMonths, s, components.ChartProps{Grid: true, Axis: true, Tooltip: true})
			components.ChartLegend(s)
		})
	})
}
