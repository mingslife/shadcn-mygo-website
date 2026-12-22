package tabs

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	tabsui "github.com/mingslife/shadcn-mygo/components/tabs"
	"github.com/mingslife/shadcn-mygo/theme"
)

type panel struct {
	label, description, content string
}

var english = []panel{
	{"Overview", "View your key metrics and recent project activity. Track progress across all your active projects.", "You have 12 active projects and 3 pending tasks."},
	{"Analytics", "Track performance and user engagement metrics. Monitor trends and identify growth opportunities.", "Page views are up 25% compared to last month."},
	{"Reports", "Generate and download your detailed reports. Export data in multiple formats for analysis.", "You have 5 reports ready and available to export."},
	{"Settings", "Manage your account preferences and options. Customize your experience to fit your needs.", "Configure notifications, security, and themes."},
}

var arabic = []panel{
	{"نظرة عامة", "عرض مقاييسك الرئيسية وأنشطة المشروع الأخيرة. تتبع التقدم عبر جميع مشاريعك النشطة.", "لديك ١٢ مشروعًا نشطًا و٣ مهام معلقة."},
	{"التحليلات", "تتبع مقاييس الأداء ومشاركة المستخدمين. راقب الاتجاهات وحدد فرص النمو.", "زادت مشاهدات الصفحة بنسبة ٢٥٪ مقارنة بالشهر الماضي."},
	{"التقارير", "إنشاء وتنزيل تقاريرك التفصيلية. تصدير البيانات بتنسيقات متعددة للتحليل.", "لديك ٥ تقارير جاهزة ومتاحة للتصدير."},
	{"الإعدادات", "إدارة تفضيلات حسابك وخياراته. تخصيص تجربتك لتناسب احتياجاتك.", "تكوين الإشعارات والأمان والسمات."},
}

var hebrew = []panel{
	{"סקירה כללית", "הצג את המדדים העיקריים שלך ופעילות הפרויקט האחרונה. עקוב אחר התקדמות בכל הפרויקטים הפעילים שלך.", "יש לך 12 פרויקטים פעילים ו-3 משימות ממתינות."},
	{"אנליטיקה", "עקוב אחר ביצועים ומדדי מעורבות משתמשים. עקוב אחר מגמות וזהה הזדמנויות צמיחה.", "צפיות בדף עלו ב-25% בהשוואה לחודש שעבר."},
	{"דוחות", "צור והורד את הדוחות המפורטים שלך. ייצא נתונים בפורמטים מרובים לניתוח.", "יש לך 5 דוחות מוכנים וזמינים לייצוא."},
	{"הגדרות", "נהל את העדפות החשבון והאפשרויות שלך. התאם אישית את החוויה שלך כך שתתאים לצרכים שלך.", "הגדר התראות, אבטחה וערכות נושא."},
}

var (
	previewIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="4" width="20" height="16" rx="2"/><path d="M2 8h20M6 6h.01M10 6h.01"/></svg>`))
	codeIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m16 18 6-6-6-6M8 6l-6 6 6 6"/></svg>`))
)

func previewWidth(maxWidth float32) float32 {
	w := ui.Current().Size().Get().Width
	return min(maxWidth, max(1, w-40))
}

func overview(selected *ui.Signal[int], panels []panel, width float32) {
	ui.Column().Style(s.Width(width), s.Gap(8)).Children(func() {
		items := make([]tabsui.Item, len(panels))
		for i, p := range panels {
			items[i].Label = p.label
		}
		tabsui.WithProps(selected, items, tabsui.Props{})
		ui.Dynamic(func() {
			idx := selected.Get()
			if idx < 0 || idx >= len(panels) {
				idx = 0
			}
			p := panels[idx]
			components.Card(func() {
				components.CardHeader(p.label, p.description)
				components.CardContent(func() {
					ui.Text(p.content).Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
				})
			}).Style(s.Width(s.Fill)).Role(ui.RoleTabPanel).Label(p.label)
		})
	})
}

func Demo() {
	selected := ui.NewSignal(0)
	ui.Column().Children(func() { overview(selected, english, previewWidth(400)) })
}

func Line() {
	selected := ui.NewSignal(0)
	ui.Column().Children(func() {
		tabsui.WithProps(selected, []tabsui.Item{{Label: "Overview"}, {Label: "Analytics"}, {Label: "Reports"}}, tabsui.Props{Line: true})
	})
}

func Vertical() {
	selected := ui.NewSignal(0)
	ui.Column().Children(func() {
		tabsui.WithProps(selected, []tabsui.Item{{Label: "Account"}, {Label: "Password"}, {Label: "Notifications"}}, tabsui.Props{Vertical: true})
	})
}

func Disabled() {
	selected := ui.NewSignal(0)
	ui.Column().Children(func() {
		tabsui.WithProps(selected, []tabsui.Item{{Label: "Home"}, {Label: "Disabled", Disabled: true}}, tabsui.Props{})
	})
}

func Icons() {
	selected := ui.NewSignal(0)
	ui.Column().Children(func() {
		tabsui.WithProps(selected, []tabsui.Item{{Label: "Preview", Icon: previewIcon}, {Label: "Code", Icon: codeIcon}}, tabsui.Props{})
	})
}

func RTL() {
	language := ui.NewSignal("Arabic (العربية)")
	selected := ui.NewSignal(0)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(language, components.SelectProps{
					Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
					Width:   144, Title: "Language",
				})
			})
		ui.Dynamic(func() {
			panels, dir := arabic, components.DirectionRightToLeft
			switch language.Get() {
			case "English":
				panels, dir = english, components.DirectionLeftToRight
			case "Hebrew (עברית)":
				panels = hebrew
			}
			if selected.Peek() >= len(panels) {
				selected.Set(0)
			}
			// A nested Dynamic keeps the direction read out of this one: setting
			// the direction wakes readers of c.Direction, which would rebuild it.
			components.DirectionProvider(dir, func() {
				ui.Dynamic(func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						overview(selected, panels, previewWidth(384))
					})
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
