package empty

import (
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

var projectLocales = []projectCopy{
	{"No Projects Yet", "You haven't created any projects yet. Get started by creating your first project.", "Create Project", "Import Project", "Learn More"},
	{"لا توجد مشاريع بعد", "لم تقم بإنشاء أي مشاريع بعد. ابدأ بإنشاء مشروعك الأول.", "إنشاء مشروع", "استيراد مشروع", "تعرف على المزيد"},
	{"אין פרויקטים עדיין", "עדיין לא יצרת פרויקטים. התחל על ידי יצירת הפרויקט הראשון שלך.", "צור פרויקט", "ייבא פרויקט", "למד עוד"},
}

func Demo(c *ui.Context) {
	projects(c, projectLocales[0])
}

func projects(c *ui.Context, t projectCopy) {
	tk := theme.TokensOf(c)
	arrow := arrowLTR
	if components.DirectionRTL(c) {
		arrow = arrowRTL
	}
	components.EmptyRoot(c, func() {
		components.EmptyHeader(c, func() {
			components.EmptyMedia(c, components.EmptyMediaIcon, func() { ui.Icon(c, folder) })
			components.EmptyTitle(c, t.title)
			components.EmptyDescription(c, t.description)
		})
		components.EmptyContent(c, func() {
			ui.Row(c).FillWidth().Wrap().Center().Gap(8).Children(func() {
				components.Button(c, t.create, components.ButtonProps{})
				components.Button(c, t.importProject, components.ButtonProps{Variant: components.ButtonOutline})
			})
		})
		link := ui.ButtonBase(c).Height(28).Gap(6).FontSize(14).FontWeight(500).
			Role(ui.RoleLink).Cursor(ui.CursorPointer).TextColor(tk.MutedForeground)
		link.Children(func() {
			label := ui.Text(c, t.learn)
			if link.Hovered() {
				label.Underline()
			}
			ui.Icon(c, arrow).FontSize(16)
		})
	}).Fill()
}

func RTL(c *ui.Context) {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	page := ui.Column(c).Fill()
	selected := ui.Local(page, "language", func() string { return languages[1] })
	page.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		index, dir := 0, components.DirectionLeftToRight
		for i, lang := range languages {
			if lang == *selected {
				index = i
			}
		}
		if index != 0 {
			dir = components.DirectionRightToLeft
		}
		components.DirectionProvider(c, dir, func() {
			projects(c, projectLocales[index])
		}).FillWidth().Grow(1)
	})
}
