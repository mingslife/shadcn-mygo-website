package contextmenu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

var (
	copyIcon     = svg(`<rect width="14" height="14" x="8" y="8" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>`)
	scissorsIcon = svg(`<circle cx="6" cy="6" r="3"/><path d="M8.12 8.12 12 12"/><path d="M20 4 8.12 15.88"/><circle cx="6" cy="18" r="3"/><path d="M14.8 14.8 20 20"/>`)
	pasteIcon    = svg(`<path d="M15 2H9a1 1 0 0 0-1 1v2a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1V3a1 1 0 0 0-1-1Z"/><path d="M8 4H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/><path d="M16 4h2a2 2 0 0 1 2 2v2"/>`)
	trashIcon    = svg(`<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>`)
	pencilIcon   = svg(`<path d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z"/>`)
	shareIcon    = svg(`<path d="M4 12v8a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8"/><polyline points="16 6 12 2 8 6"/><line x1="12" x2="12" y1="2" y2="15"/>`)
	backIcon     = svg(`<path d="m12 19-7-7 7-7M19 12H5"/>`)
	forwardIcon  = svg(`<path d="M5 12h14m-7-7 7 7-7 7"/>`)
	reloadIcon   = svg(`<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8m0-5v5h-5m5 4a9 9 0 1 1-18 0"/>`)
)

// trigger is the dashed right-click area the docs share.
func trigger(c *ui.Context, label string) ui.Element {
	tk := theme.TokensOf(c)
	area := ui.Row(c).Width(320).Height(180).Center().Radius(tk.Radius + 2).
		BorderWidth(1).BorderStyle(ui.BorderDashed).BorderColor(tk.Border)
	area.Children(func() {
		ui.Text(c, label).FontSize(14).TextColor(tk.Foreground)
	})
	return area
}

// per-demo state
var (
	demoOpen, demoTools bool
	demoBookmarks       = true
	demoFullURLs        bool
	demoPerson          = "pedro"

	basicOpen bool

	subOpen, subTools bool

	shortOpen bool

	groupsOpen bool

	iconsOpen bool

	checkOpen                bool
	checkBookmarks, checkDev = true, true
	checkFullURLs            bool

	radioOpen  bool
	radioUser  = "pedro"
	radioTheme = "light"

	destructOpen bool

	sideTopOpen, sideRightOpen, sideBottomOpen, sideLeftOpen bool

	rtlOpen, rtlNavigation, rtlTools bool
	rtlBookmarks                     = true
	rtlFullURLs                      bool
	rtlPerson                        = "pedro"
)

// closeOn closes the menu (and submenu) when an item is chosen.
func closeOn(chosen bool, open, sub *bool) {
	if chosen {
		*open, *sub = false, false
	}
}

func Demo(c *ui.Context) {
	area := trigger(c, "Right click here")
	components.ContextMenu(c, area, &demoOpen, components.ContextMenuProps{Width: 192}, func() {
		_, ch := components.ContextMenuItem(c, "Back", components.ContextMenuItemProps{Shortcut: "⌘["})
		closeOn(ch, &demoOpen, &demoTools)
		_, ch = components.ContextMenuItem(c, "Forward", components.ContextMenuItemProps{Shortcut: "⌘]", Disabled: true})
		closeOn(ch, &demoOpen, &demoTools)
		_, ch = components.ContextMenuItem(c, "Reload", components.ContextMenuItemProps{Shortcut: "⌘R"})
		closeOn(ch, &demoOpen, &demoTools)
		components.ContextMenuSubMenu(c, "More Tools", &demoTools, func() {
			_, ch := components.ContextMenuItem(c, "Save Page...", components.ContextMenuItemProps{})
			closeOn(ch, &demoOpen, &demoTools)
			_, ch = components.ContextMenuItem(c, "Create Shortcut...", components.ContextMenuItemProps{})
			closeOn(ch, &demoOpen, &demoTools)
			_, ch = components.ContextMenuItem(c, "Name Window...", components.ContextMenuItemProps{})
			closeOn(ch, &demoOpen, &demoTools)
			components.ContextMenuSeparator(c)
			_, ch = components.ContextMenuItem(c, "Developer Tools", components.ContextMenuItemProps{})
			closeOn(ch, &demoOpen, &demoTools)
			components.ContextMenuSeparator(c)
			_, ch = components.ContextMenuItem(c, "Delete", components.ContextMenuItemProps{Destructive: true})
			closeOn(ch, &demoOpen, &demoTools)
		})
		components.ContextMenuSeparator(c)
		if _, t := components.ContextMenuCheckItem(c, "Show Bookmarks", demoBookmarks); t {
			demoBookmarks = !demoBookmarks
		}
		if _, t := components.ContextMenuCheckItem(c, "Show Full URLs", demoFullURLs); t {
			demoFullURLs = !demoFullURLs
		}
		components.ContextMenuSeparator(c)
		components.ContextMenuLabel(c, "People")
		for _, p := range []struct{ v, label string }{{"pedro", "Pedro Duarte"}, {"colm", "Colm Tuite"}} {
			if _, t := components.ContextMenuRadioItem(c, p.label, demoPerson == p.v); t {
				demoPerson = p.v
				demoOpen = false
			}
		}
	})
}

func Basic(c *ui.Context) {
	area := trigger(c, "Right click here")
	components.ContextMenu(c, area, &basicOpen, components.ContextMenuProps{}, func() {
		_, ch := components.ContextMenuItem(c, "Back", components.ContextMenuItemProps{})
		closeOn(ch, &basicOpen, &basicOpen)
		_, ch = components.ContextMenuItem(c, "Forward", components.ContextMenuItemProps{Disabled: true})
		closeOn(ch, &basicOpen, &basicOpen)
		_, ch = components.ContextMenuItem(c, "Reload", components.ContextMenuItemProps{})
		closeOn(ch, &basicOpen, &basicOpen)
	})
}

func Submenu(c *ui.Context) {
	area := trigger(c, "Right click here")
	components.ContextMenu(c, area, &subOpen, components.ContextMenuProps{}, func() {
		_, ch := components.ContextMenuItem(c, "Copy", components.ContextMenuItemProps{Shortcut: "⌘C"})
		closeOn(ch, &subOpen, &subTools)
		_, ch = components.ContextMenuItem(c, "Cut", components.ContextMenuItemProps{Shortcut: "⌘X"})
		closeOn(ch, &subOpen, &subTools)
		components.ContextMenuSubMenu(c, "More Tools", &subTools, func() {
			_, ch := components.ContextMenuItem(c, "Save Page...", components.ContextMenuItemProps{})
			closeOn(ch, &subOpen, &subTools)
			_, ch = components.ContextMenuItem(c, "Create Shortcut...", components.ContextMenuItemProps{})
			closeOn(ch, &subOpen, &subTools)
			_, ch = components.ContextMenuItem(c, "Name Window...", components.ContextMenuItemProps{})
			closeOn(ch, &subOpen, &subTools)
			components.ContextMenuSeparator(c)
			_, ch = components.ContextMenuItem(c, "Developer Tools", components.ContextMenuItemProps{})
			closeOn(ch, &subOpen, &subTools)
			components.ContextMenuSeparator(c)
			_, ch = components.ContextMenuItem(c, "Delete", components.ContextMenuItemProps{Destructive: true})
			closeOn(ch, &subOpen, &subTools)
		})
	})
}

func Shortcuts(c *ui.Context) {
	area := trigger(c, "Right click here")
	components.ContextMenu(c, area, &shortOpen, components.ContextMenuProps{}, func() {
		for _, it := range []struct {
			label, sc string
			dis       bool
		}{
			{"Back", "⌘[", false}, {"Forward", "⌘]", true}, {"Reload", "⌘R", false},
		} {
			_, ch := components.ContextMenuItem(c, it.label, components.ContextMenuItemProps{Shortcut: it.sc, Disabled: it.dis})
			closeOn(ch, &shortOpen, &shortOpen)
		}
		components.ContextMenuSeparator(c)
		_, ch := components.ContextMenuItem(c, "Save", components.ContextMenuItemProps{Shortcut: "⌘S"})
		closeOn(ch, &shortOpen, &shortOpen)
		_, ch = components.ContextMenuItem(c, "Save As...", components.ContextMenuItemProps{Shortcut: "⇧⌘S"})
		closeOn(ch, &shortOpen, &shortOpen)
	})
}

func Groups(c *ui.Context) {
	area := trigger(c, "Right click here")
	components.ContextMenu(c, area, &groupsOpen, components.ContextMenuProps{}, func() {
		components.ContextMenuLabel(c, "File")
		for _, it := range [][2]string{{"New File", "⌘N"}, {"Open File", "⌘O"}, {"Save", "⌘S"}} {
			_, ch := components.ContextMenuItem(c, it[0], components.ContextMenuItemProps{Shortcut: it[1]})
			closeOn(ch, &groupsOpen, &groupsOpen)
		}
		components.ContextMenuSeparator(c)
		components.ContextMenuLabel(c, "Edit")
		for _, it := range [][2]string{{"Undo", "⌘Z"}, {"Redo", "⇧⌘Z"}} {
			_, ch := components.ContextMenuItem(c, it[0], components.ContextMenuItemProps{Shortcut: it[1]})
			closeOn(ch, &groupsOpen, &groupsOpen)
		}
		components.ContextMenuSeparator(c)
		for _, it := range [][2]string{{"Cut", "⌘X"}, {"Copy", "⌘C"}, {"Paste", "⌘V"}} {
			_, ch := components.ContextMenuItem(c, it[0], components.ContextMenuItemProps{Shortcut: it[1]})
			closeOn(ch, &groupsOpen, &groupsOpen)
		}
		components.ContextMenuSeparator(c)
		_, ch := components.ContextMenuItem(c, "Delete", components.ContextMenuItemProps{Shortcut: "⌫", Destructive: true})
		closeOn(ch, &groupsOpen, &groupsOpen)
	})
}

func Icons(c *ui.Context) {
	area := trigger(c, "Right click here")
	components.ContextMenu(c, area, &iconsOpen, components.ContextMenuProps{}, func() {
		_, ch := components.ContextMenuItem(c, "Copy", components.ContextMenuItemProps{Icon: copyIcon})
		closeOn(ch, &iconsOpen, &iconsOpen)
		_, ch = components.ContextMenuItem(c, "Cut", components.ContextMenuItemProps{Icon: scissorsIcon})
		closeOn(ch, &iconsOpen, &iconsOpen)
		_, ch = components.ContextMenuItem(c, "Paste", components.ContextMenuItemProps{Icon: pasteIcon})
		closeOn(ch, &iconsOpen, &iconsOpen)
		components.ContextMenuSeparator(c)
		_, ch = components.ContextMenuItem(c, "Delete", components.ContextMenuItemProps{Icon: trashIcon, Destructive: true})
		closeOn(ch, &iconsOpen, &iconsOpen)
	})
}

func Checkboxes(c *ui.Context) {
	area := trigger(c, "Right click here")
	components.ContextMenu(c, area, &checkOpen, components.ContextMenuProps{}, func() {
		if _, t := components.ContextMenuCheckItem(c, "Show Bookmarks Bar", checkBookmarks); t {
			checkBookmarks = !checkBookmarks
		}
		if _, t := components.ContextMenuCheckItem(c, "Show Full URLs", checkFullURLs); t {
			checkFullURLs = !checkFullURLs
		}
		if _, t := components.ContextMenuCheckItem(c, "Show Developer Tools", checkDev); t {
			checkDev = !checkDev
		}
	})
}

func Radio(c *ui.Context) {
	area := trigger(c, "Right click here")
	components.ContextMenu(c, area, &radioOpen, components.ContextMenuProps{}, func() {
		components.ContextMenuLabel(c, "People")
		for _, p := range []struct{ v, label string }{{"pedro", "Pedro Duarte"}, {"colm", "Colm Tuite"}} {
			if _, t := components.ContextMenuRadioItem(c, p.label, radioUser == p.v); t {
				radioUser = p.v
				radioOpen = false
			}
		}
		components.ContextMenuSeparator(c)
		components.ContextMenuLabel(c, "Theme")
		for _, t := range []struct{ v, label string }{{"light", "Light"}, {"dark", "Dark"}, {"system", "System"}} {
			if _, ch := components.ContextMenuRadioItem(c, t.label, radioTheme == t.v); ch {
				radioTheme = t.v
				radioOpen = false
			}
		}
	})
}

func Destructive(c *ui.Context) {
	area := trigger(c, "Right click here")
	components.ContextMenu(c, area, &destructOpen, components.ContextMenuProps{}, func() {
		_, ch := components.ContextMenuItem(c, "Edit", components.ContextMenuItemProps{Icon: pencilIcon})
		closeOn(ch, &destructOpen, &destructOpen)
		_, ch = components.ContextMenuItem(c, "Share", components.ContextMenuItemProps{Icon: shareIcon})
		closeOn(ch, &destructOpen, &destructOpen)
		components.ContextMenuSeparator(c)
		_, ch = components.ContextMenuItem(c, "Delete", components.ContextMenuItemProps{Icon: trashIcon, Destructive: true})
		closeOn(ch, &destructOpen, &destructOpen)
	})
}

func sideMenu(c *ui.Context, label string, open *bool, side components.ContextMenuSide) {
	// The official grid is max-w-sm (384) with gap-4: cells of 184×104
	// (aspect-video), smaller than the other demos' 320×180 trigger.
	tk := theme.TokensOf(c)
	area := ui.Row(c).Width(184).Height(104).Center().Radius(tk.Radius + 2).
		BorderWidth(1).BorderStyle(ui.BorderDashed).BorderColor(tk.Border)
	area.Children(func() {
		ui.Text(c, label).FontSize(14).TextColor(tk.Foreground)
	})
	components.ContextMenu(c, area, open, components.ContextMenuProps{Side: side}, func() {
		for _, l := range []string{"Back", "Forward", "Reload"} {
			if _, ch := components.ContextMenuItem(c, l, components.ContextMenuItemProps{}); ch {
				*open = false
			}
		}
	})
}

func Sides(c *ui.Context) {
	ui.Column(c).Gap(16).Children(func() {
		ui.Row(c).Gap(16).Children(func() {
			sideMenu(c, "Right click (top)", &sideTopOpen, components.ContextMenuSideTop)
			sideMenu(c, "Right click (right)", &sideRightOpen, components.ContextMenuSideRight)
		})
		ui.Row(c).Gap(16).Children(func() {
			sideMenu(c, "Right click (bottom)", &sideBottomOpen, components.ContextMenuSideBottom)
			sideMenu(c, "Right click (left)", &sideLeftOpen, components.ContextMenuSideLeft)
		})
	})
}

func rtlSubMenu(c *ui.Context, label string, open, sibling *bool, content func()) {
	row := components.ContextMenuSubMenu(c, label, open, func() {
		// w-44 includes the panel's 4px padding and 1px border on each side.
		ui.Column(c).Width(176 - 2*(4+1)).Gap(2).Children(content)
	})
	if row.Hovered() {
		*sibling = false
	}
}

func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		area := trigger(c, "انقر بزر الماوس الأيمن هنا")
		components.ContextMenu(c, area, &rtlOpen, components.ContextMenuProps{Width: 192}, func() {
			rtlSubMenu(c, "التنقل", &rtlNavigation, &rtlTools, func() {
				_, ch := components.ContextMenuItem(c, "رجوع", components.ContextMenuItemProps{Icon: backIcon, Shortcut: "⌘["})
				closeOn(ch, &rtlOpen, &rtlNavigation)
				components.ContextMenuItem(c, "تقدم", components.ContextMenuItemProps{Icon: forwardIcon, Shortcut: "⌘]", Disabled: true})
				_, ch = components.ContextMenuItem(c, "إعادة تحميل", components.ContextMenuItemProps{Icon: reloadIcon, Shortcut: "R⌘"})
				closeOn(ch, &rtlOpen, &rtlNavigation)
			})
			rtlSubMenu(c, "المزيد من الأدوات", &rtlTools, &rtlNavigation, func() {
				for _, label := range []string{"حفظ الصفحة...", "إنشاء اختصار...", "تسمية النافذة..."} {
					_, ch := components.ContextMenuItem(c, label, components.ContextMenuItemProps{})
					closeOn(ch, &rtlOpen, &rtlTools)
				}
				components.ContextMenuSeparator(c)
				_, ch := components.ContextMenuItem(c, "أدوات المطور", components.ContextMenuItemProps{})
				closeOn(ch, &rtlOpen, &rtlTools)
				components.ContextMenuSeparator(c)
				_, ch = components.ContextMenuItem(c, "حذف", components.ContextMenuItemProps{Destructive: true})
				closeOn(ch, &rtlOpen, &rtlTools)
			})
			components.ContextMenuSeparator(c)
			if _, t := components.ContextMenuCheckItem(c, "إظهار الإشارات المرجعية", rtlBookmarks); t {
				rtlBookmarks = !rtlBookmarks
			}
			if _, t := components.ContextMenuCheckItem(c, "إظهار عناوين URL الكاملة", rtlFullURLs); t {
				rtlFullURLs = !rtlFullURLs
			}
			components.ContextMenuSeparator(c)
			components.ContextMenuLabel(c, "الأشخاص")
			for _, p := range []struct{ v, label string }{{"pedro", "Pedro Duarte"}, {"colm", "Colm Tuite"}} {
				if _, t := components.ContextMenuRadioItem(c, p.label, rtlPerson == p.v); t {
					rtlPerson = p.v
					rtlOpen = false
				}
			}
		})
		if !rtlOpen {
			rtlNavigation, rtlTools = false, false
		}
	})
}
