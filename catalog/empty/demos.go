package empty

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func icon(paths string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + paths + `</svg>`))
}

var (
	folder   = icon(`<path d="M10 19H5a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v3m-7 3-2 2 2 2m4-4 2 2-2 2"/>`)
	arrowLTR = icon(`<path d="M7 17 17 7M7 7h10v10"/>`)
	arrowRTL = icon(`<path d="M17 17 7 7m10 0H7v10"/>`)
)

type projectCopy struct{ title, description, create, importProject, learn string }

var projectEnglish = projectCopy{"No Projects Yet", "You haven't created any projects yet. Get started by creating your first project.", "Create Project", "Import Project", "Learn More"}

var projectLocales = []projectCopy{
	projectEnglish,
	{"لا توجد مشاريع بعد", "لم تقم بإنشاء أي مشاريع بعد. ابدأ بإنشاء مشروعك الأول.", "إنشاء مشروع", "استيراد مشروع", "تعرف على المزيد"},
	{"אין פרויקטים עדיין", "עדיין לא יצרת פרויקטים. התחל על ידי יצירת הפרויקט הראשון שלך.", "צור פרויקט", "ייבא פרויקט", "למד עוד"},
}

func Demo() {
	projects(projectEnglish, arrowLTR)
}

func projects(t projectCopy, arrow *ui.SVG) {
	tk := theme.TokensOf()
	components.EmptyRoot(func() {
		components.EmptyHeader(func() {
			components.EmptyMedia(components.EmptyMediaIcon, func() { ui.Icon(folder) })
			components.EmptyTitle(t.title)
			components.EmptyDescription(t.description)
		})
		components.EmptyContent(func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				components.Button(t.create, components.ButtonProps{})
				components.Button(t.importProject, components.ButtonProps{Variant: components.ButtonOutline})
			})
		})
		link := ui.ButtonBase().Style(s.Height(28), s.Gap(6), s.FontSize(14), s.FontWeight(500), s.Cursor(s.CursorPointer),
			s.TextColor(tk.MutedForeground), s.Hover(s.Underline(true))).Role(ui.RoleLink).Group()
		link.Children(func() {
			ui.Text(t.learn)
			ui.Icon(arrow).Style(s.FontSize(16))
		})
	}).Style(s.Width(s.Fill), s.Height(s.Fill))
}

func RTL() {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	selected := ui.NewSignal(languages[1])
	page.Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		ui.Dynamic(func() {
			index, dir, arrow := 0, components.DirectionLeftToRight, arrowLTR
			for i, lang := range languages {
				if lang == selected.Get() {
					index = i
				}
			}
			if index != 0 {
				dir = components.DirectionRightToLeft
				arrow = arrowRTL
			}
			components.DirectionProvider(dir, func() {
				projects(projectLocales[index], arrow)
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
