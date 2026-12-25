package navigationmenu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

type locale struct {
	labels     [4]string
	starting   [3][2]string
	components [6][2]string
	icons      [3]string
}

var rtlLocales = []locale{
	{
		labels: [4]string{"البدء", "المكونات", "مع أيقونة", "الوثائق"},
		starting: [3][2]string{
			{"مقدمة", "مكونات قابلة لإعادة الاستخدام مبنية باستخدام Tailwind CSS."},
			{"التثبيت", "كيفية تثبيت التبعيات وتنظيم تطبيقك."},
			{"الطباعة", "أنماط للعناوين والفقرات والقوائم...إلخ"},
		},
		components: [6][2]string{
			{"حوار التنبيه", "حوار نافذة يقطع المستخدم بمحتوى مهم ويتوقع استجابة."},
			{"بطاقة التحويم", "للمستخدمين المبصرين لمعاينة المحتوى المتاح خلف الرابط."},
			{"التقدم", "يعرض مؤشرًا يوضح تقدم إتمام المهمة، عادةً يتم عرضه كشريط تقدم."},
			{"منطقة التمرير", "يفصل المحتوى بصريًا أو دلاليًا."},
			{"التبويبات", "مجموعة من أقسام المحتوى المتعددة الطبقات—المعروفة بألواح التبويب—التي يتم عرضها واحدة في كل مرة."},
			{"تلميح", "نافذة منبثقة تعرض معلومات متعلقة بعنصر عندما يتلقى العنصر التركيز على لوحة المفاتيح أو عند تحويم الماوس فوقه."},
		},
		icons: [3]string{"قائمة الانتظار", "المهام", "منجز"},
	},
	{
		labels: [4]string{"התחלה", "רכיבים", "עם אייקון", "תיעוד"},
		starting: [3][2]string{
			{"הקדמה", "רכיבים לשימוש חוזר שנבנו עם Tailwind CSS."},
			{"התקנה", "כיצד להתקין תלויות ולבנות את האפליקציה שלך."},
			{"טיפוגרפיה", "סגנונות לכותרות, פסקאות, רשימות...וכו'"},
		},
		components: [6][2]string{
			{"דיאלוג התראה", "דיאלוג מודאלי שמפריע למשתמש עם תוכן חשוב ומצפה לתגובה."},
			{"כרטיס ריחוף", "למשתמשים רואים כדי להציג תצוגה מקדימה של תוכן זמין מאחורי קישור."},
			{"התקדמות", "מציג אינדיקטור המציג את התקדמות ההשלמה של משימה, בדרך כלל מוצג כסרגל התקדמות."},
			{"אזור גלילה", "מפריד תוכן חזותית או סמנטית."},
			{"כרטיסיות", "קבוצה של חלקי תוכן מרובדים—המכונים לוחות כרטיסיות—המוצגים אחד בכל פעם."},
			{"טולטיפ", "חלון קופץ המציג מידע הקשור לאלמנט כאשר האלמנט מקבל מיקוד מקלדת או כאשר העכבר מרחף מעליו."},
		},
		icons: [3]string{"רשימת המתנה", "לעשות", "הושלם"},
	},
}

func RTL() {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	selected := ui.NewSignal(languages[1])
	startOpen := ui.NewSignal(false)
	componentsOpen := ui.NewSignal(false)
	iconsOpen := ui.NewSignal(false)
	page.Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		ui.Dynamic(func() {
			dir := components.DirectionRightToLeft
			if selected.Get() == languages[0] {
				dir = components.DirectionLeftToRight
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					if selected.Get() == languages[0] {
						menu([4]string{"Getting started", "Components", "With Icon", "Docs"},
							[]demoLink{
								{"Introduction", "Re-usable components built with Tailwind CSS.", "/docs"},
								{"Installation", "How to install dependencies and structure your app.", "/docs/installation"},
								{"Typography", "Styles for headings, paragraphs, lists...etc", "/docs/primitives/typography"},
							}, componentLinks, [3]string{"Backlog", "To Do", "Done"}, startOpen, componentsOpen, iconsOpen)
						return
					}
					index := 0
					if selected.Get() == languages[2] {
						index = 1
					}
					l := rtlLocales[index]
					starting := make([]demoLink, len(l.starting))
					for i, item := range l.starting {
						starting[i] = demoLink{item[0], item[1], []string{"/docs", "/docs/installation", "/docs/primitives/typography"}[i]}
					}
					entries := make([]demoLink, len(l.components))
					for i, item := range l.components {
						entries[i] = demoLink{item[0], item[1], componentLinks[i].href}
					}
					menu(l.labels, starting, entries, l.icons, startOpen, componentsOpen, iconsOpen)
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
