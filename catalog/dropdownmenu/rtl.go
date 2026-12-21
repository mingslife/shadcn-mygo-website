package dropdownmenu

import (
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

func RTL(c *ui.Context) {
	root := ui.Column(c).Fill()
	selected := ui.Local(root, "language", func() string { return languageChoices[1] })
	root.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).Children(func() {
			components.Select(c, selected, components.SelectProps{Options: languageChoices, Width: 144, Title: "Language"})
		})
		index := 0
		for i, choice := range languageChoices {
			if choice == *selected {
				index = i
				break
			}
		}
		t := menuTranslations[index]
		rtl := index != 0
		dir, shortcut := components.DirectionLeftToRight, "⌘+T"
		if rtl {
			dir, shortcut = components.DirectionRightToLeft, "T+⌘"
		}
		ui.Column(c).FillWidth().Grow(1).Center().Children(func() {
			components.DirectionProvider(c, dir, func() {
				b := button(c, t.open)
				type preferences struct {
					appearance
					position string
				}
				s := ui.Local(b, "preferences", func() preferences {
					return preferences{appearance: appearance{status: true}, position: "bottom"}
				})
				show(c, b, 144, rtl,
					sub(t.account, nil, action(t.profile, user), action(t.billing, card), action(t.settings, settings)),
					rule, heading(t.team), action(t.team, nil),
					invitations(t.invite, t.email, t.message, t.more, t.calendar, t.chat, t.webhook, t.advanced),
					command(t.newTeam, shortcut, nil),
					rule, heading(t.view), toggle(t.status, &s.status, nil, false),
					toggle(t.activity, &s.activity, nil, false), toggle(t.panel, &s.panel, nil, false),
					rule, heading(t.position), radio(t.top, "top", &s.position, nil), radio(t.bottom, "bottom", &s.position, nil),
					radio(t.right, "right", &s.position, nil), radio(t.left, "left", &s.position, nil),
					rule, danger(t.logout, "", nil))
			})
		})
	})
}
