package menubar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

var (
	fileIcon     = svg(`<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>`)
	folderIcon   = svg(`<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`)
	saveIcon     = svg(`<path d="M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8a2 2 0 0 1 .6 1.4V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M17 21v-7a1 1 0 0 0-1-1H8a1 1 0 0 0-1 1v7"/><path d="M7 3v4a1 1 0 0 0 1 1h7"/>`)
	settingsIcon = svg(`<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>`)
	helpIcon     = svg(`<circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><path d="M12 17h.01"/>`)
	trashIcon    = svg(`<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>`)
)

// per-demo state
var (
	dFile, dEdit, dView, dProfiles bool
	dShare, dFind                  bool
	dBookmarks                     bool
	dFullURLs                      = true
	dProfile                       = "Benoit"

	cView, cFormat bool
	cBookmarks     bool
	cURLs          = true
	cStrike        = true
	cCode, cSuper  bool

	rProfiles, rTheme bool
	rUser             = "Benoit"
	rAppearance       = "System"

	sFile, sEdit  bool
	sShare, sFind bool

	iFile, iMore bool

	tFile, tEdit, tView, tProfiles bool
	tShare, tFind                  bool
	tBookmarks                     bool
	tFullURLs                      = true
	tProfile                       = "Benoit"
)

// lift holds the bar high in the preview so its panel opens fully below it.
func lift(c *ui.Context, content func()) {
	ui.Column(c).Fill().PaddingBottom(240).Center().Children(content)
}

// closeAll closes every flag after a choice, as picking an item dismisses
// the bar.
func closeAll(flags ...*bool) {
	for _, f := range flags {
		*f = false
	}
}

func Demo(c *ui.Context) {
	lift(c, func() {
		components.MenubarWidth(c, 288, []components.MenubarMenu{
			{Title: "File", Open: &dFile, Content: func() {
				_, a := components.MenubarItem(c, "New Tab", components.MenubarItemProps{Shortcut: "⌘T"})
				_, b := components.MenubarItem(c, "New Window", components.MenubarItemProps{Shortcut: "⌘N"})
				components.MenubarItem(c, "New Incognito Window", components.MenubarItemProps{Disabled: true})
				if a || b {
					closeAll(&dFile)
				}
				components.MenubarSeparator(c)
				components.MenubarSubMenu(c, "Share", &dShare, func() {
					_, a := components.MenubarItem(c, "Email link", components.MenubarItemProps{})
					_, b := components.MenubarItem(c, "Messages", components.MenubarItemProps{})
					_, d := components.MenubarItem(c, "Notes", components.MenubarItemProps{})
					if a || b || d {
						closeAll(&dFile, &dShare)
					}
				})
				components.MenubarSeparator(c)
				if _, ok := components.MenubarItem(c, "Print...", components.MenubarItemProps{Shortcut: "⌘P"}); ok {
					closeAll(&dFile)
				}
			}},
			{Title: "Edit", Open: &dEdit, Content: func() {
				_, a := components.MenubarItem(c, "Undo", components.MenubarItemProps{Shortcut: "⌘Z"})
				_, b := components.MenubarItem(c, "Redo", components.MenubarItemProps{Shortcut: "⇧⌘Z"})
				if a || b {
					closeAll(&dEdit)
				}
				components.MenubarSeparator(c)
				components.MenubarSubMenu(c, "Find", &dFind, func() {
					_, a := components.MenubarItem(c, "Search the web", components.MenubarItemProps{})
					if a {
						closeAll(&dEdit, &dFind)
					}
					components.MenubarSeparator(c)
					_, b := components.MenubarItem(c, "Find...", components.MenubarItemProps{})
					_, d := components.MenubarItem(c, "Find Next", components.MenubarItemProps{})
					_, e := components.MenubarItem(c, "Find Previous", components.MenubarItemProps{})
					if b || d || e {
						closeAll(&dEdit, &dFind)
					}
				})
				components.MenubarSeparator(c)
				_, x := components.MenubarItem(c, "Cut", components.MenubarItemProps{})
				_, y := components.MenubarItem(c, "Copy", components.MenubarItemProps{})
				_, z := components.MenubarItem(c, "Paste", components.MenubarItemProps{})
				if x || y || z {
					closeAll(&dEdit)
				}
			}},
			{Title: "View", Open: &dView, Width: 176, Content: func() {
				if _, ok := components.MenubarCheckItem(c, "Bookmarks Bar", dBookmarks); ok {
					dBookmarks = !dBookmarks
				}
				if _, ok := components.MenubarCheckItem(c, "Full URLs", dFullURLs); ok {
					dFullURLs = !dFullURLs
				}
				components.MenubarSeparator(c)
				_, a := components.MenubarItem(c, "Reload", components.MenubarItemProps{Shortcut: "⌘R", Inset: true})
				components.MenubarItem(c, "Force Reload", components.MenubarItemProps{Shortcut: "⇧⌘R", Disabled: true, Inset: true})
				components.MenubarSeparator(c)
				_, b := components.MenubarItem(c, "Toggle Fullscreen", components.MenubarItemProps{Inset: true})
				components.MenubarSeparator(c)
				_, d := components.MenubarItem(c, "Hide Sidebar", components.MenubarItemProps{Inset: true})
				if a || b || d {
					closeAll(&dView)
				}
			}},
			{Title: "Profiles", Open: &dProfiles, Content: func() {
				for _, p := range []string{"Andy", "Benoit", "Luis"} {
					if _, ok := components.MenubarRadioItem(c, p, dProfile == p, components.MenubarItemProps{}); ok {
						dProfile, dProfiles = p, false
					}
				}
				components.MenubarSeparator(c)
				_, a := components.MenubarItem(c, "Edit...", components.MenubarItemProps{Inset: true})
				components.MenubarSeparator(c)
				_, b := components.MenubarItem(c, "Add Profile...", components.MenubarItemProps{Inset: true})
				if a || b {
					closeAll(&dProfiles)
				}
			}},
		})
	})
}

func Checkbox(c *ui.Context) {
	lift(c, func() {
		components.MenubarWidth(c, 288, []components.MenubarMenu{
			{Title: "View", Open: &cView, Width: 256, Content: func() {
				if _, ok := components.MenubarCheckItem(c, "Always Show Bookmarks Bar", cBookmarks); ok {
					cBookmarks = !cBookmarks
				}
				if _, ok := components.MenubarCheckItem(c, "Always Show Full URLs", cURLs); ok {
					cURLs = !cURLs
				}
				components.MenubarSeparator(c)
				if _, ok := components.MenubarItem(c, "Reload", components.MenubarItemProps{Shortcut: "⌘R", Inset: true}); ok {
					closeAll(&cView)
				}
				components.MenubarItem(c, "Force Reload", components.MenubarItemProps{Shortcut: "⇧⌘R", Disabled: true, Inset: true})
			}},
			{Title: "Format", Open: &cFormat, Content: func() {
				if _, ok := components.MenubarCheckItem(c, "Strikethrough", cStrike); ok {
					cStrike = !cStrike
				}
				if _, ok := components.MenubarCheckItem(c, "Code", cCode); ok {
					cCode = !cCode
				}
				if _, ok := components.MenubarCheckItem(c, "Superscript", cSuper); ok {
					cSuper = !cSuper
				}
			}},
		})
	})
}

func Radio(c *ui.Context) {
	lift(c, func() {
		components.MenubarWidth(c, 288, []components.MenubarMenu{
			{Title: "Profiles", Open: &rProfiles, Content: func() {
				for _, p := range []string{"Andy", "Benoit", "Luis"} {
					if _, ok := components.MenubarRadioItem(c, p, rUser == p, components.MenubarItemProps{}); ok {
						rUser, rProfiles = p, false
					}
				}
				components.MenubarSeparator(c)
				_, a := components.MenubarItem(c, "Edit...", components.MenubarItemProps{Inset: true})
				_, b := components.MenubarItem(c, "Add Profile...", components.MenubarItemProps{Inset: true})
				if a || b {
					closeAll(&rProfiles)
				}
			}},
			{Title: "Theme", Open: &rTheme, Content: func() {
				for _, t := range []string{"Light", "Dark", "System"} {
					if _, ok := components.MenubarRadioItem(c, t, rAppearance == t, components.MenubarItemProps{}); ok {
						rAppearance, rTheme = t, false
					}
				}
			}},
		})
	})
}

func Submenu(c *ui.Context) {
	lift(c, func() {
		components.MenubarWidth(c, 288, []components.MenubarMenu{
			{Title: "File", Open: &sFile, Content: func() {
				components.MenubarSubMenu(c, "Share", &sShare, func() {
					_, a := components.MenubarItem(c, "Email link", components.MenubarItemProps{})
					_, b := components.MenubarItem(c, "Messages", components.MenubarItemProps{})
					_, d := components.MenubarItem(c, "Notes", components.MenubarItemProps{})
					if a || b || d {
						closeAll(&sFile, &sShare)
					}
				})
				components.MenubarSeparator(c)
				if _, ok := components.MenubarItem(c, "Print...", components.MenubarItemProps{Shortcut: "⌘P"}); ok {
					closeAll(&sFile)
				}
			}},
			{Title: "Edit", Open: &sEdit, Content: func() {
				_, a := components.MenubarItem(c, "Undo", components.MenubarItemProps{Shortcut: "⌘Z"})
				_, b := components.MenubarItem(c, "Redo", components.MenubarItemProps{Shortcut: "⇧⌘Z"})
				if a || b {
					closeAll(&sEdit)
				}
				components.MenubarSeparator(c)
				components.MenubarSubMenu(c, "Find", &sFind, func() {
					_, a := components.MenubarItem(c, "Find...", components.MenubarItemProps{})
					_, b := components.MenubarItem(c, "Find Next", components.MenubarItemProps{})
					_, d := components.MenubarItem(c, "Find Previous", components.MenubarItemProps{})
					if a || b || d {
						closeAll(&sEdit, &sFind)
					}
				})
				components.MenubarSeparator(c)
				_, x := components.MenubarItem(c, "Cut", components.MenubarItemProps{})
				_, y := components.MenubarItem(c, "Copy", components.MenubarItemProps{})
				_, z := components.MenubarItem(c, "Paste", components.MenubarItemProps{})
				if x || y || z {
					closeAll(&sEdit)
				}
			}},
		})
	})
}

func Icons(c *ui.Context) {
	lift(c, func() {
		components.MenubarWidth(c, 288, []components.MenubarMenu{
			{Title: "File", Open: &iFile, Content: func() {
				_, a := components.MenubarItem(c, "New File", components.MenubarItemProps{Icon: fileIcon, Shortcut: "⌘N"})
				_, b := components.MenubarItem(c, "Open Folder", components.MenubarItemProps{Icon: folderIcon})
				components.MenubarSeparator(c)
				_, d := components.MenubarItem(c, "Save", components.MenubarItemProps{Icon: saveIcon, Shortcut: "⌘S"})
				if a || b || d {
					closeAll(&iFile)
				}
			}},
			{Title: "More", Open: &iMore, Content: func() {
				_, a := components.MenubarItem(c, "Settings", components.MenubarItemProps{Icon: settingsIcon})
				_, b := components.MenubarItem(c, "Help", components.MenubarItemProps{Icon: helpIcon})
				components.MenubarSeparator(c)
				_, d := components.MenubarItem(c, "Delete", components.MenubarItemProps{Icon: trashIcon, Destructive: true})
				if a || b || d {
					closeAll(&iMore)
				}
			}},
		})
	})
}

func RTL(c *ui.Context) {
	ui.Column(c).Fill().Center().Children(func() {
		components.DirectionProvider(c, components.DirectionRightToLeft, func() {
			lift(c, func() {
				components.MenubarWidth(c, 288, []components.MenubarMenu{
					{Title: "ملف", Open: &tFile, Content: func() {
						_, a := components.MenubarItem(c, "علامة تبويب جديدة", components.MenubarItemProps{Shortcut: "⌘T"})
						_, b := components.MenubarItem(c, "نافذة جديدة", components.MenubarItemProps{Shortcut: "⌘N"})
						components.MenubarItem(c, "نافذة التصفح المتخفي الجديدة", components.MenubarItemProps{Disabled: true})
						if a || b {
							closeAll(&tFile)
						}
						components.MenubarSeparator(c)
						components.MenubarSubMenu(c, "مشاركة", &tShare, func() {
							_, a := components.MenubarItem(c, "رابط البريد الإلكتروني", components.MenubarItemProps{})
							_, b := components.MenubarItem(c, "الرسائل", components.MenubarItemProps{})
							_, d := components.MenubarItem(c, "الملاحظات", components.MenubarItemProps{})
							if a || b || d {
								closeAll(&tFile, &tShare)
							}
						})
						components.MenubarSeparator(c)
						if _, ok := components.MenubarItem(c, "طباعة...", components.MenubarItemProps{Shortcut: "⌘P"}); ok {
							closeAll(&tFile)
						}
					}},
					{Title: "تعديل", Open: &tEdit, Content: func() {
						_, a := components.MenubarItem(c, "تراجع", components.MenubarItemProps{Shortcut: "⌘Z"})
						_, b := components.MenubarItem(c, "إعادة", components.MenubarItemProps{Shortcut: "⇧⌘Z"})
						if a || b {
							closeAll(&tEdit)
						}
						components.MenubarSeparator(c)
						components.MenubarSubMenu(c, "بحث", &tFind, func() {
							_, a := components.MenubarItem(c, "البحث على الويب", components.MenubarItemProps{})
							if a {
								closeAll(&tEdit, &tFind)
							}
							components.MenubarSeparator(c)
							_, b := components.MenubarItem(c, "بحث...", components.MenubarItemProps{})
							_, d := components.MenubarItem(c, "البحث التالي", components.MenubarItemProps{})
							_, e := components.MenubarItem(c, "البحث السابق", components.MenubarItemProps{})
							if b || d || e {
								closeAll(&tEdit, &tFind)
							}
						})
						components.MenubarSeparator(c)
						_, x := components.MenubarItem(c, "قص", components.MenubarItemProps{})
						_, y := components.MenubarItem(c, "نسخ", components.MenubarItemProps{})
						_, z := components.MenubarItem(c, "لصق", components.MenubarItemProps{})
						if x || y || z {
							closeAll(&tEdit)
						}
					}},
					{Title: "عرض", Open: &tView, Width: 200, Content: func() {
						if _, ok := components.MenubarCheckItem(c, "شريط الإشارات المرجعية", tBookmarks); ok {
							tBookmarks = !tBookmarks
						}
						if _, ok := components.MenubarCheckItem(c, "عناوين URL الكاملة", tFullURLs); ok {
							tFullURLs = !tFullURLs
						}
						components.MenubarSeparator(c)
						_, a := components.MenubarItem(c, "إعادة تحميل", components.MenubarItemProps{Shortcut: "⌘R", Inset: true})
						components.MenubarItem(c, "إعادة تحميل قسري", components.MenubarItemProps{Shortcut: "⇧⌘R", Disabled: true, Inset: true})
						components.MenubarSeparator(c)
						_, b := components.MenubarItem(c, "تبديل وضع ملء الشاشة", components.MenubarItemProps{Inset: true})
						components.MenubarSeparator(c)
						_, d := components.MenubarItem(c, "إخفاء الشريط الجانبي", components.MenubarItemProps{Inset: true})
						if a || b || d {
							closeAll(&tView)
						}
					}},
					{Title: "الملفات الشخصية", Open: &tProfiles, Content: func() {
						for _, p := range []string{"Andy", "Benoit", "Luis"} {
							if _, ok := components.MenubarRadioItem(c, p, tProfile == p, components.MenubarItemProps{}); ok {
								tProfile, tProfiles = p, false
							}
						}
						components.MenubarSeparator(c)
						_, a := components.MenubarItem(c, "تعديل...", components.MenubarItemProps{Inset: true})
						components.MenubarSeparator(c)
						_, b := components.MenubarItem(c, "إضافة ملف شخصي...", components.MenubarItemProps{Inset: true})
						if a || b {
							closeAll(&tProfiles)
						}
					}},
				})
			})
		})
	})
}
