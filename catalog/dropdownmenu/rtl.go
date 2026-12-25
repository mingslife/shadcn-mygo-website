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

var alertCircle = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>`))

// The docs' RTL preview chrome puts an AI-translation notice behind an info
// button beside the language selector, one paragraph per language.
var translationNote = []string{
	"I used AI to translate the text for demonstration purposes. It's not perfect and may contain errors.",
	"لقد استخدمت الذكاء الاصطناعي لترجمة النص للأغراض التجريبية فقط. قد لا تكون الترجمة دقيقة وقد تحتوي على أخطاء.",
	"השתמשתי בבינה מלאכותית כדי לתרגם את הטקסט למטרות הדגמה. זה לא מושלם ויכול להכיל שגיאות.",
}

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
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.BorderColor(func() s.Color { return theme.TokensOf().Border }), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			// LanguageSelector size="sm": h-7 (28) and the smaller radius.
			components.Select(selected, components.SelectProps{Options: languageChoices, Width: 144, Title: "Language"}).
				Style(s.Height(28), s.Radius(tk.Radius-2))
			info := ui.NewSignal(false)
			toggle := components.Button("", components.ButtonProps{
				Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM,
				Icon: alertCircle, Title: "Toggle",
			})
			components.Popover(toggle, info, components.PopoverProps{Align: s.End, Width: 224, Padding: 10}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.FontSize(12), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground }))).Children(func() {
					rule := func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Margin(0, -10, 0, -10), s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })))
					}
					for i, note := range translationNote {
						if i > 0 {
							rule()
						}
						ui.Text(note).Style(s.FixedLineHeight(16))
					}
				})
			})
		})
		// The canvas cannot show a menu past the frame: keep the trigger near the
		// top below the chrome bar, as the date picker demos do.
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Padding(12, 0, 0, 0)).Children(func() {
			ui.Dynamic(func() {
				t := menuTranslations[0]
				for i, choice := range languageChoices {
					if choice == selected.Get() {
						t = menuTranslations[i]
						break
					}
				}
				rtl := selected.Get() != languageChoices[0]
				dir := components.DirectionLeftToRight
				if rtl {
					dir = components.DirectionRightToLeft
				}
				const shortcut = "⌘+T"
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
