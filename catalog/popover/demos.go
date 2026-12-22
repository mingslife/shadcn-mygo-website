package popover

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/popover"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Demo(c *ui.Context) {
	b := components.Button(c, "Open popover", components.ButtonProps{Variant: components.ButtonOutline, Title: "Open popover"})
	open := ui.Local(b, "open", func() bool { return false })
	values := ui.Local(b, "dimensions", func() [4]string { return [4]string{"100%", "300px", "25px", "none"} })
	components.Popover(c, b, open, components.PopoverProps{Width: 320, Align: ui.Center}, func() {
		ui.Column(c).FillWidth().Gap(16).Children(func() {
			header(c, "Dimensions", "Set the dimensions for the layer.")
			ui.Column(c).Gap(8).Children(func() {
				for i, label := range []string{"Width", "Max. width", "Height", "Max. height"} {
					field(c, label, &values[i], 89, 16)
				}
			})
		})
	})
}

func header(c *ui.Context, title, description string) {
	popover.Header(c, func() {
		popover.Title(c, title)
		popover.Description(c, description)
	})
}

func field(c *ui.Context, name string, value *string, labelWidth, gap float32) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(gap).Children(func() {
		label := components.Label(c, name, components.LabelProps{}).Width(labelWidth).Shrink(0)
		input := components.Input(c, value, components.InputProps{}).Grow(1)
		components.LabelFor(label, input)
	})
}

func Basic(c *ui.Context) {
	b := components.Button(c, "Open Popover", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.Local(b, "open", func() bool { return false })
	components.Popover(c, b, open, components.PopoverProps{Width: 288, Align: ui.Start}, func() {
		header(c, "Dimensions", "Set the dimensions for the layer.")
	})
}

func Alignments(c *ui.Context) {
	ui.Row(c).Gap(24).Children(func() {
		for _, item := range []struct {
			label string
			align ui.Align
		}{{"Start", ui.Start}, {"Center", ui.Center}, {"End", ui.End}} {
			b := components.Button(c, item.label, components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
			open := ui.Local(b, "open", func() bool { return false })
			components.Popover(c, b, open, components.PopoverProps{Width: 160, Align: item.align}, func() {
				ui.Text(c, "Aligned to "+map[ui.Align]string{ui.Start: "start", ui.Center: "center", ui.End: "end"}[item.align]).FontSize(14)
			})
		}
	})
}

func Form(c *ui.Context) {
	b := components.Button(c, "Open Popover", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.Local(b, "open", func() bool { return false })
	values := ui.Local(b, "dimensions", func() [2]string { return [2]string{"100%", "25px"} })
	components.Popover(c, b, open, components.PopoverProps{Width: 256, Align: ui.Start}, func() {
		header(c, "Dimensions", "Set the dimensions for the layer.")
		ui.Column(c).FillWidth().Gap(16).Children(func() {
			field(c, "Width", &values[0], 108, 16)
			field(c, "Height", &values[1], 108, 16)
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

func RTL(c *ui.Context) {
	page := ui.Column(c).Fill()
	selected := ui.Local(page, "language", func() string { return languages[1] })
	page.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		index := 0
		for i, language := range languages {
			if language == *selected {
				index = i
			}
		}
		dir := components.DirectionLeftToRight
		if index != 0 {
			dir = components.DirectionRightToLeft
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Gap(16).Children(func() {
				for _, row := range [][]int{{0, 1, 2, 3}, {4, 5}} {
					ui.Row(c).Wrap().Center().Gap(8).Children(func() {
						for _, i := range row {
							side := [...]popover.Side{popover.SideLeft, popover.SideTop, popover.SideBottom, popover.SideRight, popover.SideInlineStart, popover.SideInlineEnd}[i]
							b := components.Button(c, locales[index].labels[i], components.ButtonProps{Variant: components.ButtonOutline})
							open := ui.Local(b, "open", func() bool { return false })
							components.Popover(c, b, open, components.PopoverProps{Width: 288, Side: side, Align: ui.Center}, func() {
								header(c, locales[index].title, locales[index].description)
							})
						}
					})
				}
			})
		}).FillWidth().Grow(1)
	})
}
