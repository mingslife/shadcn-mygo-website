package togglegroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	bold, italic, underline bool
	outlineSel              = "all"
	sizesSmallSel           = "Top"
	sizesDefaultSel         = "Top"
	spacingSel              = "Top"
	vBold, vItalic, vUnder  = true, true, false
	fontWeight              = "normal"
	rtlSel                  = "list"
)

var (
	boldIcon      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 12h9a4 4 0 0 1 0 8H7a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h7a4 4 0 0 1 0 8"/></svg>`))
	italicIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="19" x2="10" y1="4" y2="4"/><line x1="14" x2="5" y1="20" y2="20"/><line x1="15" x2="9" y1="4" y2="20"/></svg>`))
	underlineIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 4v6a6 6 0 0 0 12 0V4"/><line x1="4" x2="20" y1="20" y2="20"/></svg>`))
)

// selectItem binds one item of a single-selection group: on while its
// value is chosen, and choosing it moves the selection.
func selectItem(c *ui.Context, selected *string, value, label string) {
	on := *selected == value
	if components.ToggleGroupItem(c, &on, label, nil).Changed() && on {
		*selected = value
	}
}

// Demo is the docs hero: three outline format toggles pressing
// independently (multiple).
func Demo(c *ui.Context) {
	components.ToggleGroup(c, components.ToggleGroupProps{Variant: components.ToggleOutline}, func() {
		components.ToggleGroupItem(c, &bold, "", boldIcon).Label("Toggle bold")
		components.ToggleGroupItem(c, &italic, "", italicIcon).Label("Toggle italic")
		components.ToggleGroupItem(c, &underline, "", underlineIcon).Label("Toggle strikethrough")
	})
}

// Outline is a single-selection outline group: All or Missed.
func Outline(c *ui.Context) {
	components.ToggleGroup(c, components.ToggleGroupProps{Variant: components.ToggleOutline}, func() {
		selectItem(c, &outlineSel, "all", "All")
		selectItem(c, &outlineSel, "missed", "Missed")
	})
}

// Sizes stacks a small and a default group of the same options.
func Sizes(c *ui.Context) {
	options := []string{"Top", "Bottom", "Left", "Right"}
	ui.Column(c).Gap(16).Children(func() {
		components.ToggleGroup(c, components.ToggleGroupProps{
			Variant: components.ToggleOutline, Size: components.ToggleSizeSM,
		}, func() {
			for _, opt := range options {
				selectItem(c, &sizesSmallSel, opt, opt)
			}
		})
		components.ToggleGroup(c, components.ToggleGroupProps{Variant: components.ToggleOutline}, func() {
			for _, opt := range options {
				selectItem(c, &sizesDefaultSel, opt, opt)
			}
		})
	})
}

// Spacing sets the gap between items explicitly (2 units = 8px).
func Spacing(c *ui.Context) {
	two := 2
	components.ToggleGroup(c, components.ToggleGroupProps{
		Variant: components.ToggleOutline, Size: components.ToggleSizeSM, Spacing: &two,
	}, func() {
		for _, opt := range []string{"Top", "Bottom", "Left", "Right"} {
			selectItem(c, &spacingSel, opt, opt)
		}
	})
}

// Vertical stacks the format toggles with a 1-unit gap (multiple).
func Vertical(c *ui.Context) {
	one := 1
	components.ToggleGroup(c, components.ToggleGroupProps{
		Orientation: components.ToggleGroupVertical, Spacing: &one,
	}, func() {
		components.ToggleGroupItem(c, &vBold, "", boldIcon).Label("Toggle bold")
		components.ToggleGroupItem(c, &vItalic, "", italicIcon).Label("Toggle italic")
		components.ToggleGroupItem(c, &vUnder, "", underlineIcon).Label("Toggle underline")
	})
}

// Disabled fades the whole group.
func Disabled(c *ui.Context) {
	b, i, u := false, false, false
	components.ToggleGroup(c, components.ToggleGroupProps{Disabled: true}, func() {
		components.ToggleGroupItem(c, &b, "", boldIcon).Label("Toggle bold")
		components.ToggleGroupItem(c, &i, "", italicIcon).Label("Toggle italic")
		components.ToggleGroupItem(c, &u, "", underlineIcon).Label("Toggle strikethrough")
	})
}

// FontWeight is the docs' custom selector: 64px cards of "Aa" specimens
// beneath a label, with a description naming the chosen utility.
func FontWeight(c *ui.Context) {
	tk := theme.TokensOf(c)
	two := 2
	weights := []struct {
		value  string
		label  string
		weight int
	}{{"light", "Light", 300}, {"normal", "Normal", 400}, {"medium", "Medium", 500}, {"bold", "Bold", 700}}
	ui.Column(c).Gap(6).Width(320).Children(func() {
		components.FieldLabel(c, "Font Weight", false)
		components.ToggleGroup(c, components.ToggleGroupProps{
			Variant: components.ToggleOutline, Size: components.ToggleSizeLG, Spacing: &two,
		}, func() {
			for _, w := range weights {
				w := w
				on := fontWeight == w.value
				e := components.ToggleGroupItemContent(c, &on, func() {
					ui.Column(c).Center().Children(func() {
						ui.Text(c, "Aa").FontSize(24).FontWeight(w.weight).FixedLineHeight(24)
						ui.Text(c, w.label).FontSize(12).TextColor(tk.MutedForeground)
					})
				}).Size(64, 64).Radius(tk.Radius + 4).Label(w.label)
				if e.Changed() && on {
					fontWeight = w.value
				}
			}
		})
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Use").FontSize(13).TextColor(tk.MutedForeground)
			ui.Text(c, "font-"+fontWeight).Font("monospace").FontSize(12).
				Background(tk.Muted).Padding(2, 4).Radius(6)
			ui.Text(c, "to set the font weight.").FontSize(13).TextColor(tk.MutedForeground)
		})
	})
}

// RTL lays the view group right to left with Arabic labels.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		components.ToggleGroup(c, components.ToggleGroupProps{Variant: components.ToggleOutline}, func() {
			selectItem(c, &rtlSel, "list", "قائمة")
			selectItem(c, &rtlSel, "grid", "شبكة")
			selectItem(c, &rtlSel, "cards", "بطاقات")
		})
	})
}
