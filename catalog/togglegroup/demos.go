package togglegroup

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	bold, italic, underline = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	outlineSel              = ui.NewSignal("all")
	sizesSmallSel           = ui.NewSignal("Top")
	sizesDefaultSel         = ui.NewSignal("Top")
	spacingSel              = ui.NewSignal("Top")
	vBold, vItalic, vUnder  = ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
	fontWeight              = ui.NewSignal("normal")
	rtlSel                  = ui.NewSignal("list")
)

var (
	boldIcon      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 12h9a4 4 0 0 1 0 8H7a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h7a4 4 0 0 1 0 8"/></svg>`))
	italicIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="19" x2="10" y1="4" y2="4"/><line x1="14" x2="5" y1="20" y2="20"/><line x1="15" x2="9" y1="4" y2="20"/></svg>`))
	underlineIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 4v6a6 6 0 0 0 12 0V4"/><line x1="4" x2="20" y1="20" y2="20"/></svg>`))
)

// selectItem binds one item of a single-selection group: on while its
// value is chosen, and choosing it moves the selection.
func singleItem(selected *ui.Signal[string], value string) *ui.Signal[bool] {
	on := ui.NewSignal(selected.Peek() == value)
	ui.Watch(on.Get, func(v, _ bool) {
		if v {
			selected.Set(value)
		} else if selected.Peek() == value {
			on.Set(true)
		}
	})
	ui.Watch(selected.Get, func(v, _ string) {
		if (v == value) != on.Peek() {
			on.Set(v == value)
		}
	})
	return on
}

func selectItem(selected *ui.Signal[string], value, label string) {
	components.ToggleGroupItem(singleItem(selected, value), label, nil)
}

// Demo is the docs hero: three outline format toggles pressing
// independently (multiple).
func Demo() {
	components.ToggleGroup(components.ToggleGroupProps{Variant: components.ToggleOutline}, func() {
		components.ToggleGroupItem(bold, "", boldIcon).Label("Toggle bold")
		components.ToggleGroupItem(italic, "", italicIcon).Label("Toggle italic")
		components.ToggleGroupItem(underline, "", underlineIcon).Label("Toggle strikethrough")
	})
}

// Outline is a single-selection outline group: All or Missed.
func Outline() {
	components.ToggleGroup(components.ToggleGroupProps{Variant: components.ToggleOutline}, func() {
		selectItem(outlineSel, "all", "All")
		selectItem(outlineSel, "missed", "Missed")
	})
}

// Sizes stacks a small and a default group of the same options.
func Sizes() {
	options := []string{"Top", "Bottom", "Left", "Right"}
	ui.Column().Style(s.Gap(16)).Children(func() {
		components.ToggleGroup(components.ToggleGroupProps{
			Variant: components.ToggleOutline, Size: components.ToggleSizeSM,
		}, func() {
			for _, opt := range options {
				selectItem(sizesSmallSel, opt, opt)
			}
		})
		components.ToggleGroup(components.ToggleGroupProps{Variant: components.ToggleOutline}, func() {
			for _, opt := range options {
				selectItem(sizesDefaultSel, opt, opt)
			}
		})
	})
}

// Spacing sets the gap between items explicitly (2 units = 8px).
func Spacing() {
	two := 2
	components.ToggleGroup(components.ToggleGroupProps{
		Variant: components.ToggleOutline, Size: components.ToggleSizeSM, Spacing: &two,
	}, func() {
		for _, opt := range []string{"Top", "Bottom", "Left", "Right"} {
			selectItem(spacingSel, opt, opt)
		}
	})
}

// Vertical stacks the format toggles with a 1-unit gap (multiple).
func Vertical() {
	one := 1
	components.ToggleGroup(components.ToggleGroupProps{
		Orientation: components.ToggleGroupVertical, Spacing: &one,
	}, func() {
		components.ToggleGroupItem(vBold, "", boldIcon).Label("Toggle bold")
		components.ToggleGroupItem(vItalic, "", italicIcon).Label("Toggle italic")
		components.ToggleGroupItem(vUnder, "", underlineIcon).Label("Toggle underline")
	})
}

// Disabled fades the whole group.
func Disabled() {
	b, i, u := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	components.ToggleGroup(components.ToggleGroupProps{Disabled: true}, func() {
		components.ToggleGroupItem(b, "", boldIcon).Label("Toggle bold")
		components.ToggleGroupItem(i, "", italicIcon).Label("Toggle italic")
		components.ToggleGroupItem(u, "", underlineIcon).Label("Toggle strikethrough")
	})
}

// FontWeight is the docs' custom selector: 64px cards of "Aa" specimens
// beneath a label, with a description naming the chosen utility.
func FontWeight() {
	tk := theme.TokensOf()
	two := 2
	weights := []struct {
		value  string
		label  string
		weight int
	}{{"light", "Light", 300}, {"normal", "Normal", 400}, {"medium", "Medium", 500}, {"bold", "Bold", 700}}
	ui.Column().Style(s.Gap(6), s.Width(320)).Children(func() {
		components.FieldLabel("Font Weight", false)
		components.ToggleGroup(components.ToggleGroupProps{
			Variant: components.ToggleOutline, Size: components.ToggleSizeLG, Spacing: &two,
		}, func() {
			for _, w := range weights {
				w := w
				on := singleItem(fontWeight, w.value)
				components.ToggleGroupItemContent(on, func() {
					ui.Column().Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text("Aa").Style(s.FontSize(24), s.FixedLineHeight(24), s.FontWeight(w.weight))
						ui.Text(w.label).Style(s.FontSize(12), s.TextColor(tk.MutedForeground))
					})
				}).Style(s.Width(64), s.Height(64)).Style(s.Radius(tk.Radius + 4)).Label(w.label)
			}
		})
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.Text("Use").Style(s.FontSize(13), s.TextColor(tk.MutedForeground))
			ui.Dynamic(func() {
				ui.Text("font-"+fontWeight.Get()).Style(s.Font("monospace"), s.FontSize(12), s.Background(tk.Muted), s.Padding(2, 4), s.Radius(6))
			})
			ui.Text("to set the font weight.").Style(s.FontSize(13), s.TextColor(tk.MutedForeground))
		})
	})
}

// RTL lays the view group right to left with Arabic labels.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		components.ToggleGroup(components.ToggleGroupProps{Variant: components.ToggleOutline}, func() {
			selectItem(rtlSel, "list", "قائمة")
			selectItem(rtlSel, "grid", "شبكة")
			selectItem(rtlSel, "cards", "بطاقات")
		})
	})
}
