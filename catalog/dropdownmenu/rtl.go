package dropdownmenu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

type translations struct {
	open, account, profile, billing, settings, logout, team                  string
	invite, email, message, more, calendar, chat, webhook, advanced, newTeam string
	view, status, activity, panel, position, top, bottom, right, left        string
}

var languageChoices = []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}

var menuTranslations = []translations{
	{
		"Open", "Account", "Profile", "Billing", "Settings", "Log out", "Team",
		"Invite users", "Email", "Message", "More", "Calendar", "Chat", "Webhook", "Advanced...", "New Team",
		"View", "Status Bar", "Activity Bar", "Panel", "Position", "Top", "Bottom", "Right", "Left",
	},
	{
		"افتح القائمة", "الحساب", "الملف الشخصي", "الفوترة", "الإعدادات", "تسجيل الخروج", "الفريق",
		"دعوة المستخدمين", "البريد الإلكتروني", "رسالة", "المزيد", "تقويم", "دردشة", "خطاف ويب", "متقدم...", "فريق جديد",
		"عرض", "شريط الحالة", "شريط النشاط", "اللوحة", "الموضع", "أعلى", "أسفل", "يمين", "يسار",
	},
	{
		"פתח תפריט", "חשבון", "פרופיל", "חיוב", "הגדרות", "התנתק", "הצוות",
		"הזמן משתמשים", "אימייל", "הודעה", "עוד", "יומן", "צ'אט", "Webhook", "מתקדם...", "צוות חדש",
		"תצוגה", "שורת סטטוס", "שורת פעילות", "לוח", "מיקום", "למעלה", "למטה", "ימין", "שמאל",
	},
}

func RTL() {
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	selected := ui.NewSignal(languageChoices[1])
	prefs := struct {
		appearance
		position *ui.Signal[string]
	}{
		appearance: appearance{status: ui.NewSignal(true), activity: ui.NewSignal(false), panel: ui.NewSignal(false)},
		position:   ui.NewSignal("bottom"),
	}
	root.Children(func() {
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center),
			s.BorderColor(func() s.Color { return theme.TokensOf().Border }), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			components.Select(selected, components.SelectProps{Options: languageChoices, Width: 144, Title: "Language"})
		})
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Dynamic(func() {
				t := menuTranslations[0]
				for i, choice := range languageChoices {
					if choice == selected.Get() {
						t = menuTranslations[i]
						break
					}
				}
				rtl := selected.Get() != languageChoices[0]
				dir, shortcut := components.DirectionLeftToRight, "⌘+T"
				if rtl {
					dir, shortcut = components.DirectionRightToLeft, "T+⌘"
				}
				components.DirectionProvider(dir, func() {
					b := button(t.open)
					show(b, 144, rtl,
						sub(t.account, nil, action(t.profile, user), action(t.billing, card), action(t.settings, settings)),
						rule, heading(t.team), action(t.team, nil),
						invitations(t.invite, t.email, t.message, t.more, t.calendar, t.chat, t.webhook, t.advanced),
						command(t.newTeam, shortcut, nil),
						rule, heading(t.view), toggle(t.status, prefs.status, nil, false),
						toggle(t.activity, prefs.activity, nil, false), toggle(t.panel, prefs.panel, nil, false),
						rule, heading(t.position), radio(t.top, "top", prefs.position, nil), radio(t.bottom, "bottom", prefs.position, nil),
						radio(t.right, "right", prefs.position, nil), radio(t.left, "left", prefs.position, nil),
						rule, danger(t.logout, "", nil))
				})
			})
		})
	})
}
