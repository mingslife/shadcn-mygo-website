package sheet

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	sheetui "github.com/mingslife/shadcn-mygo/components/sheet"
	"github.com/mingslife/shadcn-mygo/theme"
)

type profile struct{ name, username string }

type editor struct {
	open         bool
	saved, draft profile
}

type labels struct {
	trigger, title, description, name, username, save, close string
}

var english = labels{
	"Open", "Edit profile", "Make changes to your profile here. Click save when you're done.",
	"Name", "Username", "Save changes", "Close",
}

func Demo(c *ui.Context) {
	profileSheet(c, english, components.SheetRight, "@peduarte")
}

func profileSheet(c *ui.Context, l labels, side components.SheetSide, username string) {
	trigger := components.Button(c, l.trigger, components.ButtonProps{Variant: components.ButtonOutline})
	s := ui.Local(trigger, "profile", func() editor {
		return editor{saved: profile{"Pedro Duarte", username}}
	})
	if trigger.Clicked() {
		s.draft, s.open = s.saved, true
	}
	sheetui.SlideUnpadded(c, &s.open, components.SheetProps{Side: side, Title: l.title}, func() {
		header(c, l.title, l.description)
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).PaddingX(16).Gap(24).Children(func() {
			components.Field(c, components.FieldProps{Label: l.name}, func() ui.Element {
				return components.Input(c, &s.draft.name, components.InputProps{})
			})
			components.Field(c, components.FieldProps{Label: l.username}, func() ui.Element {
				return components.Input(c, &s.draft.username, components.InputProps{})
			})
		})
		footer(c, func() {
			if components.Button(c, l.save, components.ButtonProps{}).FillWidth().Clicked() {
				s.saved, s.open = s.draft, false
			}
			if components.Button(c, l.close, components.ButtonProps{Variant: components.ButtonOutline}).FillWidth().Clicked() {
				s.open = false
			}
		})
	})
}

func header(c *ui.Context, title, description string) {
	headerWithPadding(c, title, description, 16)
}

func headerWithPadding(c *ui.Context, title, description string, padding float32) {
	tk := theme.TokensOf(c)
	ui.Column(c).FillWidth().Shrink(0).Padding(padding).Gap(2).Children(func() {
		ui.Text(c, title).FontSize(16).FontWeight(500).TextColor(tk.Foreground)
		ui.Text(c, description).FontSize(14).LineHeight(1.4).TextColor(tk.MutedForeground)
	})
}

func footer(c *ui.Context, content func()) {
	footerWithPadding(c, 16, content)
}

func footerWithPadding(c *ui.Context, padding float32, content func()) {
	ui.Column(c).FillWidth().Shrink(0).Padding(padding).Gap(8).Children(content)
}

const paragraph = "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum."

func Side(c *ui.Context) {
	ui.Row(c).Wrap().Gap(8).Children(func() {
		for _, item := range []struct {
			name string
			side components.SheetSide
		}{{"Top", components.SheetTop}, {"Right", components.SheetRight}, {"Bottom", components.SheetBottom}, {"Left", components.SheetLeft}} {
			sideDemo(c, item.name, item.side)
		}
	})
}

func sideDemo(c *ui.Context, name string, side components.SheetSide) {
	trigger := components.Button(c, name, components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.Local(trigger, "open", func() bool { return false })
	if trigger.Clicked() {
		*open = true
	}
	_, h := c.Size()
	p := components.SheetProps{Side: side, Title: english.title}
	if side == components.SheetTop || side == components.SheetBottom {
		p.Size = h / 2
	}
	sheetui.SlideUnpadded(c, open, p, func() {
		compact := (side == components.SheetTop || side == components.SheetBottom) && h < 480
		draw := func() {
			padding := float32(16)
			if compact {
				padding = 8
			}
			headerWithPadding(c, english.title, english.description, padding)
			ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).PaddingX(16).Scrollbars(false).Children(func() {
				for range 10 {
					ui.Text(c, paragraph).FontSize(14).LineHeight(1.625).Margin(0, 0, 8, 0).Shrink(0)
				}
			})
			footerWithPadding(c, padding, func() {
				if components.Button(c, "Save changes", components.ButtonProps{}).FillWidth().Clicked() {
					*open = false
				}
				if components.Button(c, "Cancel", components.ButtonProps{Variant: components.ButtonOutline}).FillWidth().Clicked() {
					*open = false
				}
			})
		}
		if compact {
			ui.Column(c).Fill().Gap(4).Children(draw)
		} else {
			draw()
		}
	})
}

func NoCloseButton(c *ui.Context) {
	trigger := components.Button(c, "Open Sheet", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.Local(trigger, "open", func() bool { return false })
	if trigger.Clicked() {
		*open = true
	}
	sheetui.SlideUnpadded(c, open, components.SheetProps{Title: "No Close Button", HideClose: true}, func() {
		header(c, "No Close Button", "This sheet doesn't have a close button in the top-right corner. Click outside to close.")
	})
}

func RTL(c *ui.Context) {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	translations := []labels{
		english,
		{"فتح", "تعديل الملف الشخصي", "قم بإجراء تغييرات على ملفك الشخصي هنا. انقر حفظ عند الانتهاء.", "الاسم", "اسم المستخدم", "حفظ التغييرات", "إغلاق"},
		{"פתח", "עריכת פרופיל", "בצע שינויים בפרופיל שלך כאן. לחץ שמור כשתסיים.", "שם", "שם משתמש", "שמור שינויים", "סגור"},
	}
	page := ui.Column(c).Fill()
	selected := ui.Local(page, "language", func() string { return languages[1] })
	page.Children(func() {
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().PaddingX(16).
			AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(theme.TokensOf(c).Border).
			Children(func() {
				components.Select(c, selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		index := 0
		for i, language := range languages {
			if language == *selected {
				index = i
			}
		}
		dir, side := components.DirectionLeftToRight, components.SheetRight
		if index != 0 {
			dir, side = components.DirectionRightToLeft, components.SheetLeft
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Children(func() {
				profileSheet(c, translations[index], side, "peduarte")
			})
		}).FillWidth().Grow(1)
	})
}

// Left is retained for existing catalog users.
func Left(c *ui.Context) {
	trigger := components.Button(c, "Open LeftSheet", components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.Local(trigger, "open", func() bool { return false })
	if trigger.Clicked() {
		*open = true
	}
	components.Sheet(c, open, components.SheetProps{Side: components.SheetLeft, Title: "Settings"}, func() {
		components.SheetHeader(c, "Settings", "Panel from the left edge.")
	})
}
