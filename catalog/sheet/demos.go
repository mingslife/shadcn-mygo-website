package sheet

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	sheetui "github.com/mingslife/shadcn-mygo/components/sheet"
	"github.com/mingslife/shadcn-mygo/theme"
)

type labels struct {
	trigger, title, description, name, username, save, close string
}

var english = labels{
	"Open", "Edit profile", "Make changes to your profile here. Click save when you're done.",
	"Name", "Username", "Save changes", "Close",
}

func Demo() {
	profileSheet(english, components.SheetRight, "@peduarte")
}

func profileSheet(l labels, side components.SheetSide, username string) {
	trigger := components.Button(l.trigger, components.ButtonProps{Variant: components.ButtonOutline})
	opened := ui.NewSignal(false)
	draftName := ui.NewSignal("Pedro Duarte")
	draftUsername := ui.NewSignal(username)
	savedName := ui.NewSignal("Pedro Duarte")
	savedUsername := ui.NewSignal(username)
	trigger.OnClick(func() {
		draftName.Set(savedName.Peek())
		draftUsername.Set(savedUsername.Peek())
		opened.Set(true)
	})
	sheetui.SlideUnpadded(opened, components.SheetProps{Side: side, Title: l.title}, func() {
		header(l.title, l.description)
		ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(0, 16, 0, 16), style.Gap(24)).Children(func() {
			components.Field(components.FieldProps{Label: l.name}, func() ui.Element {
				return components.Input(draftName, components.InputProps{})
			})
			components.Field(components.FieldProps{Label: l.username}, func() ui.Element {
				return components.Input(draftUsername, components.InputProps{})
			})
		})
		footer(func() {
			components.Button(l.save, components.ButtonProps{}).Style(style.Width(style.Fill)).OnClick(func() {
				savedName.Set(draftName.Peek())
				savedUsername.Set(draftUsername.Peek())
				opened.Set(false)
			})
			components.Button(l.close, components.ButtonProps{Variant: components.ButtonOutline}).Style(style.Width(style.Fill)).OnClick(func() {
				opened.Set(false)
			})
		})
	})
}

func header(title, description string) {
	headerWithPadding(title, description, 16)
}

func headerWithPadding(title, description string, padding float32) {
	tk := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Padding(padding), style.Gap(2)).Children(func() {
		ui.Text(title).Style(style.FontSize(16), style.FontWeight(500), style.TextColor(tk.Foreground))
		ui.Text(description).Style(style.FontSize(14), style.LineHeight(1.4), style.TextColor(tk.MutedForeground))
	})
}

func footer(content func()) {
	footerWithPadding(16, content)
}

func footerWithPadding(padding float32, content func()) {
	ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Padding(padding), style.Gap(8)).Children(content)
}

const paragraph = "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum."

func Side() {
	ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
		for _, item := range []struct {
			name string
			side components.SheetSide
		}{{"Top", components.SheetTop}, {"Right", components.SheetRight}, {"Bottom", components.SheetBottom}, {"Left", components.SheetLeft}} {
			sideDemo(item.name, item.side)
		}
	})
}

func sideDemo(name string, side components.SheetSide) {
	trigger := components.Button(name, components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.NewSignal(false)
	trigger.OnClick(func() { open.Set(true) })
	h := ui.Current().Size().Get().Height
	p := components.SheetProps{Side: side, Title: english.title}
	if side == components.SheetTop || side == components.SheetBottom {
		p.Size = h / 2
	}
	sheetui.SlideUnpadded(open, p, func() {
		compact := (side == components.SheetTop || side == components.SheetBottom) && h < 480
		padding := float32(16)
		if compact {
			padding = 8
		}
		draw := func() {
			headerWithPadding(english.title, english.description, padding)
			ui.ScrollView().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(0, 16, 0, 16)).Scrollbars(false).Children(func() {
				for range 10 {
					ui.Text(paragraph).Style(style.FontSize(14), style.LineHeight(1.625), style.Margin(0, 0, 8, 0), style.NoShrink(true))
				}
			})
			footerWithPadding(padding, func() {
				components.Button("Save changes", components.ButtonProps{}).Style(style.Width(style.Fill)).OnClick(func() {
					open.Set(false)
				})
				components.Button("Cancel", components.ButtonProps{Variant: components.ButtonOutline}).Style(style.Width(style.Fill)).OnClick(func() {
					open.Set(false)
				})
			})
		}
		if compact {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(4)).Children(draw)
		} else {
			draw()
		}
	})
}

func NoCloseButton() {
	trigger := components.Button("Open Sheet", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.NewSignal(false)
	trigger.OnClick(func() { open.Set(true) })
	sheetui.SlideUnpadded(open, components.SheetProps{Title: "No Close Button", HideClose: true}, func() {
		header("No Close Button", "This sheet doesn't have a close button in the top-right corner. Click outside to close.")
	})
}

func RTL() {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	translations := []labels{
		english,
		{"فتح", "تعديل الملف الشخصي", "قم بإجراء تغييرات على ملفك الشخصي هنا. انقر حفظ عند الانتهاء.", "الاسم", "اسم المستخدم", "حفظ التغييرات", "إغلاق"},
		{"פתח", "עריכת פרופיל", "בצע שינויים בפרופיל שלך כאן. לחץ שמור כשתסיים.", "שם", "שם משתמש", "שמור שינויים", "סגור"},
	}
	page := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
	selected := ui.NewSignal(languages[1])
	page.Children(func() {
		ui.Row().Direction(ui.LeftToRight).Style(style.Height(64), style.NoShrink(true), style.Width(style.Fill), style.Padding(0, 16, 0, 16), style.Align(style.Center), style.BorderColor(theme.TokensOf().Border), style.BorderWidth(0, 0, 1, 0)).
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
			dir, side := components.DirectionLeftToRight, components.SheetRight
			if index != 0 {
				dir, side = components.DirectionRightToLeft, components.SheetLeft
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					profileSheet(translations[index], side, "peduarte")
				})
			}).Style(style.Width(style.Fill)).Style(style.Grow(1))
		})
	})
}

// Left is retained for existing catalog users.
func Left() {
	trigger := components.Button("Open LeftSheet", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.NewSignal(false)
	trigger.OnClick(func() { open.Set(true) })
	components.Sheet(open, components.SheetProps{Side: components.SheetLeft, Title: "Settings"}, func() {
		components.SheetHeader("Settings", "Panel from the left edge.")
	})
}
