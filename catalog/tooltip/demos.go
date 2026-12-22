package tooltip

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	buttonui "github.com/mingslife/shadcn-mygo/components/button"
	tooltipui "github.com/mingslife/shadcn-mygo/components/tooltip"
	"github.com/mingslife/shadcn-mygo/theme"
)

var saveIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8A2 2 0 0 1 21 8.8V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M17 21v-8H7v8M7 3v5h8"/></svg>`))

func previewWidth() float32 {
	w := ui.Current().Size().Get().Width
	return min(400, max(1, w-40))
}

func Demo() {
	b := components.Button("Hover", components.ButtonProps{Variant: components.ButtonOutline}).Description("Add to library")
	components.Tooltip(b, "Add to library")
}

func Sides() {
	ui.Row().Style(s.Width(previewWidth()), s.Wrap(true), s.Justify(s.Center), s.Gap(8)).Children(func() {
		for _, item := range []struct {
			label string
			side  tooltipui.Side
		}{{"Left", tooltipui.SideLeft}, {"Top", tooltipui.SideTop}, {"Bottom", tooltipui.SideBottom}, {"Right", tooltipui.SideRight}} {
			b := components.Button(item.label, components.ButtonProps{Variant: components.ButtonOutline}).Description("Add to library")
			tooltipui.TooltipSide(b, "Add to library", item.side)
		}
	})
}

func Keyboard() {
	b := buttonui.Button("", buttonui.ButtonProps{
		Variant: buttonui.Outline, Size: buttonui.SizeIconSM, Icon: saveIcon, Title: "Save Changes",
	})
	components.TooltipWithText(b, "Save Changes, S", func() {
		ui.Text("Save Changes").Style(s.SingleLine(true))
		components.KbdWith("S", components.KbdProps{InTooltip: true})
	})
}

func Disabled() {
	anchor := ui.Row().Focusable().Role(ui.RoleGroup).Label("Disabled feature").
		Description("This feature is currently unavailable")
	anchor.Children(func() {
		components.Button("Disabled", components.ButtonProps{Variant: components.ButtonOutline, Disabled: true})
	})
	components.Tooltip(anchor, "This feature is currently unavailable")
}

type translations struct {
	content, start, left, top, bottom, right, end string
}

func RTL() {
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	language := ui.NewSignal("Arabic (العربية)")
	root.Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(language, components.SelectProps{
					Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
					Width:   144, Title: "Language",
				})
			})
		ui.Dynamic(func() {
			t := translations{"إضافة إلى المكتبة", "بداية السطر", "يسار", "أعلى", "أسفل", "يمين", "نهاية السطر"}
			dir := components.DirectionRightToLeft
			switch language.Get() {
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
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Column().Style(s.Width(previewWidth()), s.Gap(16)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Justify(s.Center), s.Gap(8)).Children(func() {
							for _, item := range []struct {
								label string
								side  tooltipui.Side
							}{{t.left, tooltipui.SideLeft}, {t.top, tooltipui.SideTop}, {t.bottom, tooltipui.SideBottom}, {t.right, tooltipui.SideRight}} {
								b := components.Button(item.label, components.ButtonProps{Variant: components.ButtonOutline}).Description(t.content)
								tooltipui.TooltipSide(b, t.content, item.side)
							}
						})
						ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Justify(s.Center), s.Gap(8)).Children(func() {
							for _, item := range []struct {
								label string
								side  tooltipui.Side
							}{{t.start, start}, {t.end, end}} {
								b := components.Button(item.label, components.ButtonProps{Variant: components.ButtonOutline}).Description(t.content)
								tooltipui.TooltipSide(b, t.content, item.side)
							}
						})
					})
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
