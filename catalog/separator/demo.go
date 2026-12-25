package separator

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
	"github.com/mingslife/shadcn-mygo/viewport"
)

// Demo is the docs hero: a title and subtitle, a rule, then a description.
func Demo() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(384), s.MaxWidth(s.Percent(100)), s.Gap(16)).Children(func() {
		ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Text("shadcn/ui").Style(s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(14))
			ui.Text("The Foundation for your Design System").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
		})
		components.Separator(components.SeparatorHorizontal)
		ui.Text("A set of beautifully designed components that you can customize, extend, and build on.").
			Style(s.FontSize(14), s.Width(s.Fill))
	})
}

// Vertical separates Blog, Docs and Source in a row.
func Vertical() {
	ui.Row().Style(s.Height(20), s.Align(s.Center), s.Gap(16)).Children(func() {
		ui.Text("Blog").Style(s.FontSize(14))
		components.Separator(components.SeparatorVertical)
		ui.Text("Docs").Style(s.FontSize(14))
		components.Separator(components.SeparatorVertical)
		ui.Text("Source").Style(s.FontSize(14))
	})
}

// menuColumn is a title over a muted description, as the docs' menu items.
func menuColumn(title, description string) {
	tk := theme.TokensOf()
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(title).Style(s.FontSize(14), s.FontWeight(500))
		ui.Text(description).Style(s.FontSize(12), s.TextColor(tk.MutedForeground))
	})
}

// Menu separates Settings, Account and Help, each with a description.
func Menu() {
	width := viewport.Width()
	ui.Dynamic(func() {
		wide := width() >= 768
		gap := float32(8)
		if wide {
			gap = 16
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(gap)).Children(func() {
			menuColumn("Settings", "Manage preferences")
			components.Separator(components.SeparatorVertical)
			menuColumn("Account", "Profile & security")
			if wide {
				components.Separator(components.SeparatorVertical)
				menuColumn("Help", "Support & docs")
			}
		})
	})
}

// listRow is a term and its muted value spread to the row's edges.
func listRow(term, value string) {
	tk := theme.TokensOf()
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text(term).Style(s.FontSize(14))
		ui.Text(value).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
	})
}

// List separates three term/value rows with horizontal rules.
func List() {
	ui.Column().Style(s.Width(384), s.MaxWidth(s.Percent(100)), s.Gap(8)).Children(func() {
		listRow("Item 1", "Value 1")
		components.Separator(components.SeparatorHorizontal)
		listRow("Item 2", "Value 2")
		components.Separator(components.SeparatorHorizontal)
		listRow("Item 3", "Value 3")
	})
}

// RTL demonstrates the separator with English, Arabic, and Hebrew content.
func RTL() {
	choices := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	selected := ui.NewSignal(choices[1])
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.BorderColor(func() s.Color { return theme.TokensOf().Border }), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			components.Select(selected, components.SelectProps{Options: choices, Width: 144, Title: "Language"}).
				Style(s.Height(28), s.Radius(theme.TokensOf().Radius-2))
			info := ui.NewSignal(false)
			icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>`))
			trigger := components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM, Icon: icon, Title: "Toggle"})
			components.Popover(trigger, info, components.PopoverProps{Align: s.End, Width: 224, Padding: 10}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.FontSize(12)).Children(func() {
					for i, note := range []string{
						"I used AI to translate the text for demonstration purposes. It's not perfect and may contain errors.",
						"لقد استخدمت الذكاء الاصطناعي لترجمة النص للأغراض التجريبية فقط. قد لا تكون الترجمة دقيقة وقد تحتوي على أخطاء.",
						"השתמשתי בבינה מלאכותית כדי לתרגם את הטקסט למטרות הדגמה. זה לא מושלם ויכול להכיל שגיאות.",
					} {
						if i > 0 {
							ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Margin(0, -10, 0, -10), s.Background(theme.TokensOf().Border))
						}
						ui.Text(note).Style(s.FixedLineHeight(16))
					}
				})
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Dynamic(func() {
				subtitle := "The Foundation for your Design System"
				description := "A set of beautifully designed components that you can customize, extend, and build on."
				dir := components.DirectionLeftToRight
				switch selected.Get() {
				case choices[1]:
					dir = components.DirectionRightToLeft
					subtitle = "الأساس لنظام التصميم الخاص بك"
					description = "مجموعة من المكونات المصممة بشكل جميل يمكنك تخصيصها وتوسيعها والبناء عليها."
				case choices[2]:
					dir = components.DirectionRightToLeft
					subtitle = "הבסיס למערכת העיצוב שלך"
					description = "סט של רכיבים מעוצבים בצורה יפה שאתה יכול להתאים אישית, להרחיב ולבנות עליהם."
				}
				components.DirectionProvider(dir, func() {
					tk := theme.TokensOf()
					ui.Column().Style(s.Width(384), s.MaxWidth(s.Percent(100)), s.Gap(16)).Children(func() {
						ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
							ui.Text("shadcn/ui").Style(s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(14))
							ui.Text(subtitle).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
						})
						components.Separator(components.SeparatorHorizontal)
						ui.Text(description).Style(s.FontSize(14), s.Width(s.Fill))
					})
				})
			})
		})
	})
}
