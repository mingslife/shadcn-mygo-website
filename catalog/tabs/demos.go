package tabs

import (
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

func previewWidth(c *ui.Context, maxWidth float32) float32 {
	w, _ := c.Size()
	return min(maxWidth, max(1, w-40))
}

func overview(c *ui.Context, selected *int, panels []panel, width float32) {
	ui.Column(c).Width(width).Gap(8).Children(func() {
		items := make([]tabsui.Item, len(panels))
		for i, p := range panels {
			items[i].Label = p.label
		}
		tabsui.WithProps(c, selected, items, tabsui.Props{})
		p := panels[*selected]
		components.Card(c, func() {
			components.CardHeader(c, p.label, p.description)
			components.CardContent(c, func() {
				ui.Text(c, p.content).FontSize(14).TextColor(theme.TokensOf(c).MutedForeground)
			})
		}).FillWidth().Role(ui.RoleTabPanel).Label(p.label)
	})
}

func Demo(c *ui.Context) {
	root := ui.Column(c)
	selected := ui.Local(root, "selected", func() int { return 0 })
	root.Children(func() { overview(c, selected, english, previewWidth(c, 400)) })
}

func Line(c *ui.Context) {
	root := ui.Column(c)
	selected := ui.Local(root, "selected", func() int { return 0 })
	root.Children(func() {
		tabsui.WithProps(c, selected, []tabsui.Item{{Label: "Overview"}, {Label: "Analytics"}, {Label: "Reports"}}, tabsui.Props{Line: true})
	})
}

func Vertical(c *ui.Context) {
	root := ui.Column(c)
	selected := ui.Local(root, "selected", func() int { return 0 })
	root.Children(func() {
		tabsui.WithProps(c, selected, []tabsui.Item{{Label: "Account"}, {Label: "Password"}, {Label: "Notifications"}}, tabsui.Props{Vertical: true})
	})
}

func Disabled(c *ui.Context) {
	root := ui.Column(c)
	selected := ui.Local(root, "selected", func() int { return 0 })
	root.Children(func() {
		tabsui.WithProps(c, selected, []tabsui.Item{{Label: "Home"}, {Label: "Disabled", Disabled: true}}, tabsui.Props{})
	})
}

func Icons(c *ui.Context) {
	root := ui.Column(c)
	selected := ui.Local(root, "selected", func() int { return 0 })
	root.Children(func() {
		tabsui.WithProps(c, selected, []tabsui.Item{{Label: "Preview", Icon: previewIcon}, {Label: "Code", Icon: codeIcon}}, tabsui.Props{})
	})
}

func RTL(c *ui.Context) {
	root := ui.Column(c).Fill()
	state := ui.Local(root, "state", func() struct {
		Language string
		Selected int
	} {
		return struct {
			Language string
			Selected int
		}{Language: "Arabic (العربية)"}
	})
	root.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, &state.Language, components.SelectProps{
					Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
					Width:   144, Title: "Language",
				})
			})
		panels, dir := arabic, components.DirectionRightToLeft
		switch state.Language {
		case "English":
			panels, dir = english, components.DirectionLeftToRight
		case "Hebrew (עברית)":
			panels = hebrew
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Children(func() {
				overview(c, &state.Selected, panels, previewWidth(c, 384))
			})
		}).FillWidth().Grow(1)
	})
}
