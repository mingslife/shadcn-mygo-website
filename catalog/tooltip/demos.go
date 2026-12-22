package tooltip

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	buttonui "github.com/mingslife/shadcn-mygo/components/button"
	tooltipui "github.com/mingslife/shadcn-mygo/components/tooltip"
	"github.com/mingslife/shadcn-mygo/theme"
)

var saveIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8A2 2 0 0 1 21 8.8V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M17 21v-8H7v8M7 3v5h8"/></svg>`))

func previewWidth(c *ui.Context) float32 {
	w, _ := c.Size()
	return min(400, max(1, w-40))
}

func Demo(c *ui.Context) {
	b := components.Button(c, "Hover", components.ButtonProps{Variant: components.ButtonOutline}).Description("Add to library")
	components.Tooltip(c, b, "Add to library")
}

func Sides(c *ui.Context) {
	ui.Row(c).Width(previewWidth(c)).Wrap().Justify(ui.Center).Gap(8).Children(func() {
		for _, item := range []struct {
			label string
			side  tooltipui.Side
		}{{"Left", tooltipui.SideLeft}, {"Top", tooltipui.SideTop}, {"Bottom", tooltipui.SideBottom}, {"Right", tooltipui.SideRight}} {
			b := components.Button(c, item.label, components.ButtonProps{Variant: components.ButtonOutline}).Description("Add to library")
			tooltipui.TooltipSide(c, b, "Add to library", item.side)
		}
	})
}

func Keyboard(c *ui.Context) {
	b := buttonui.Button(c, "", buttonui.ButtonProps{
		Variant: buttonui.Outline, Size: buttonui.SizeIconSM, Icon: saveIcon, Title: "Save Changes",
	}).Description("Save Changes, S")
	components.TooltipWith(c, b, func() {
		ui.Text(c, "Save Changes").SingleLine()
		components.KbdWith(c, "S", components.KbdProps{InTooltip: true})
	})
}

func Disabled(c *ui.Context) {
	anchor := ui.Row(c).Focusable().Role(ui.RoleGroup).Label("Disabled feature").
		Description("This feature is currently unavailable")
	anchor.Children(func() {
		components.Button(c, "Disabled", components.ButtonProps{Variant: components.ButtonOutline, Disabled: true})
	})
	components.Tooltip(c, anchor, "This feature is currently unavailable")
}

type translations struct {
	content, start, left, top, bottom, right, end string
}

func RTL(c *ui.Context) {
	root := ui.Column(c).Fill()
	language := ui.Local(root, "language", func() string { return "Arabic (العربية)" })
	root.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, language, components.SelectProps{
					Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
					Width:   144, Title: "Language",
				})
			})
		t := translations{"إضافة إلى المكتبة", "بداية السطر", "يسار", "أعلى", "أسفل", "يمين", "نهاية السطر"}
		dir := components.DirectionRightToLeft
		switch *language {
		case "English":
			t = translations{"Add to library", "Inline Start", "Left", "Top", "Bottom", "Right", "Inline End"}
			dir = components.DirectionLeftToRight
		case "Hebrew (עברית)":
			t = translations{"הוסף לספרייה", "תחילת השורה", "שמאל", "למעלה", "למטה", "ימין", "סוף השורה"}
		}
		start, end := tooltipui.SideLeft, tooltipui.SideRight
		if dir == components.DirectionRightToLeft {
			start, end = end, start
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Children(func() {
				ui.Column(c).Width(previewWidth(c)).Gap(16).Children(func() {
					ui.Row(c).FillWidth().Wrap().Justify(ui.Center).Gap(8).Children(func() {
						for _, item := range []struct {
							label string
							side  tooltipui.Side
						}{{t.left, tooltipui.SideLeft}, {t.top, tooltipui.SideTop}, {t.bottom, tooltipui.SideBottom}, {t.right, tooltipui.SideRight}} {
							b := components.Button(c, item.label, components.ButtonProps{Variant: components.ButtonOutline}).Description(t.content)
							tooltipui.TooltipSide(c, b, t.content, item.side)
						}
					})
					ui.Row(c).FillWidth().Wrap().Justify(ui.Center).Gap(8).Children(func() {
						for _, item := range []struct {
							label string
							side  tooltipui.Side
						}{{t.start, start}, {t.end, end}} {
							b := components.Button(c, item.label, components.ButtonProps{Variant: components.ButtonOutline}).Description(t.content)
							tooltipui.TooltipSide(c, b, t.content, item.side)
						}
					})
				})
			})
		}).FillWidth().Grow(1)
	})
}
