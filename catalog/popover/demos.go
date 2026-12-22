package popover

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/popover"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Demo() {
	b := components.Button("Open popover", components.ButtonProps{Variant: components.ButtonOutline, Title: "Open popover"})
	open := ui.NewSignal(false)
	values := [4]*ui.Signal[string]{ui.NewSignal("100%"), ui.NewSignal("300px"), ui.NewSignal("25px"), ui.NewSignal("none")}
	components.Popover(b, open, components.PopoverProps{Width: 320, Align: s.Center}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			header("Dimensions", "Set the dimensions for the layer.")
			ui.Column().Style(s.Gap(8)).Children(func() {
				for i, label := range []string{"Width", "Max. width", "Height", "Max. height"} {
					field(label, values[i], 89, 16)
				}
			})
		})
	})
}

func header(title, description string) {
	popover.Header(func() {
		popover.Title(title)
		popover.Description(description)
	})
}

func field(name string, value *ui.Signal[string], labelWidth, gap float32) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(gap)).Children(func() {
		label := components.Label(name, components.LabelProps{}).Style(s.Width(labelWidth)).Style(s.Shrink(0))
		input := components.Input(value, components.InputProps{}).Style(s.Grow(1))
		components.LabelFor(label, input)
	})
}

func Basic() {
	b := components.Button("Open Popover", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.NewSignal(false)
	components.Popover(b, open, components.PopoverProps{Width: 288, Align: s.Start}, func() {
		header("Dimensions", "Set the dimensions for the layer.")
	})
}

func Alignments() {
	ui.Row().Style(s.Gap(24)).Children(func() {
		for _, item := range []struct {
			label string
			align s.Alignment
		}{{"Start", s.Start}, {"Center", s.Center}, {"End", s.End}} {
			b := components.Button(item.label, components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
			open := ui.NewSignal(false)
			components.Popover(b, open, components.PopoverProps{Width: 160, Align: item.align}, func() {
				ui.Text("Aligned to " + map[s.Alignment]string{s.Start: "start", s.Center: "center", s.End: "end"}[item.align]).Style(s.FontSize(14))
			})
		}
	})
}

func Form() {
	b := components.Button("Open Popover", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.NewSignal(false)
	values := [2]*ui.Signal[string]{ui.NewSignal("100%"), ui.NewSignal("25px")}
	components.Popover(b, open, components.PopoverProps{Width: 256, Align: s.Start}, func() {
		header("Dimensions", "Set the dimensions for the layer.")
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			field("Width", values[0], 108, 16)
			field("Height", values[1], 108, 16)
		})
	})
}

type locale struct {
	labels             [6]string
	title, description string
}

var languages = []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
var locales = []locale{
	{[6]string{"Left", "Top", "Bottom", "Right", "Inline Start", "Inline End"}, "Dimensions", "Set the dimensions for the layer."},
	{[6]string{"يسار", "أعلى", "أسفل", "يمين", "بداية السطر", "نهاية السطر"}, "الأبعاد", "تعيين الأبعاد للطبقة."},
	{[6]string{"שמאל", "למעלה", "למטה", "ימין", "תחילת השורה", "סוף השורה"}, "מימדים", "הגדר את המימדים לשכבה."},
}

func RTL() {
	page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	selected := ui.NewSignal(languages[1])
	page.Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		ui.Dynamic(func() {
			index := 0
			for i, language := range languages {
				if language == selected.Get() {
					index = i
				}
			}
			dir := components.DirectionLeftToRight
			if index != 0 {
				dir = components.DirectionRightToLeft
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(16)).Children(func() {
					for _, row := range [][]int{{0, 1, 2, 3}, {4, 5}} {
						ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
							for _, i := range row {
								side := [...]popover.Side{popover.SideLeft, popover.SideTop, popover.SideBottom, popover.SideRight, popover.SideInlineStart, popover.SideInlineEnd}[i]
								b := components.Button(locales[index].labels[i], components.ButtonProps{Variant: components.ButtonOutline})
								open := ui.NewSignal(false)
								components.Popover(b, open, components.PopoverProps{Width: 288, Side: side, Align: s.Center}, func() {
									header(locales[index].title, locales[index].description)
								})
							}
						})
					}
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
