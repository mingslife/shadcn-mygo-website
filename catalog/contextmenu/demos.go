package contextmenu

import (
	s "github.com/egoist/mygo/style"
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
func trigger(label string) ui.Element {
	tk := theme.TokensOf()
	area := ui.Row().Style(s.Width(320), s.Height(180), s.Align(s.Center), s.Justify(s.Center), s.Radius(tk.Radius+4), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(tk.Border))
	area.Children(func() {
		ui.Text(label).Style(s.FontSize(14), s.TextColor(tk.Foreground))
	})
	return area
}

// per-demo state
var (
	demoOpen, demoTools = ui.NewSignal(false), ui.NewSignal(false)
	demoBookmarks       = ui.NewSignal(true)
	demoFullURLs        = ui.NewSignal(false)
	demoPerson          = ui.NewSignal("pedro")

	basicOpen = ui.NewSignal(false)

	subOpen, subTools = ui.NewSignal(false), ui.NewSignal(false)

	shortOpen = ui.NewSignal(false)

	groupsOpen = ui.NewSignal(false)

	iconsOpen = ui.NewSignal(false)

	checkOpen                = ui.NewSignal(false)
	checkBookmarks, checkDev = ui.NewSignal(true), ui.NewSignal(true)
	checkFullURLs            = ui.NewSignal(false)

	radioOpen  = ui.NewSignal(false)
	radioUser  = ui.NewSignal("pedro")
	radioTheme = ui.NewSignal("light")

	destructOpen = ui.NewSignal(false)

	sideTopOpen, sideRightOpen, sideBottomOpen, sideLeftOpen = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)

	rtlOpen, rtlNavigation, rtlTools = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	rtlBookmarks                     = ui.NewSignal(true)
	rtlFullURLs                      = ui.NewSignal(false)
	rtlPerson                        = ui.NewSignal("pedro")
)

// closeOn closes the menu (and submenu) when an item is chosen.
func closeOn(open, sub *ui.Signal[bool]) func() {
	return func() {
		if open != nil {
			open.Set(false)
		}
		if sub != nil && sub != open {
			sub.Set(false)
		}
	}
}

func Demo() {
	area := trigger("Right click here")
	components.ContextMenu(area, demoOpen, components.ContextMenuProps{Width: 192}, func() {
		components.ContextMenuItem("Back", components.ContextMenuItemProps{Shortcut: "⌘["}).OnClick(closeOn(demoOpen, demoTools))
		components.ContextMenuItem("Forward", components.ContextMenuItemProps{Shortcut: "⌘]", Disabled: true}).OnClick(closeOn(demoOpen, demoTools))
		components.ContextMenuItem("Reload", components.ContextMenuItemProps{Shortcut: "⌘R"}).OnClick(closeOn(demoOpen, demoTools))
		components.ContextMenuSubMenu("More Tools", demoTools, func() {
			// w-44 includes the panel's 4px padding and 1px border on each side.
			ui.Column().Style(s.Width(176 - 2*(4+1))).Children(func() {
				components.ContextMenuItem("Save Page...", components.ContextMenuItemProps{}).OnClick(closeOn(demoOpen, demoTools))
				components.ContextMenuItem("Create Shortcut...", components.ContextMenuItemProps{}).OnClick(closeOn(demoOpen, demoTools))
				components.ContextMenuItem("Name Window...", components.ContextMenuItemProps{}).OnClick(closeOn(demoOpen, demoTools))
				components.ContextMenuSeparator()
				components.ContextMenuItem("Developer Tools", components.ContextMenuItemProps{}).OnClick(closeOn(demoOpen, demoTools))
				components.ContextMenuSeparator()
				components.ContextMenuItem("Delete", components.ContextMenuItemProps{Destructive: true}).OnClick(closeOn(demoOpen, demoTools))
			})
		})
		components.ContextMenuSeparator()
		components.ContextMenuCheckItem("Show Bookmarks", func() bool { return demoBookmarks.Get() }).OnClick(func() {
			demoBookmarks.Set(!demoBookmarks.Peek())
		})
		components.ContextMenuCheckItem("Show Full URLs", func() bool { return demoFullURLs.Get() }).OnClick(func() {
			demoFullURLs.Set(!demoFullURLs.Peek())
		})
		components.ContextMenuSeparator()
		components.ContextMenuLabel("People")
		for _, p := range []struct{ v, label string }{{"pedro", "Pedro Duarte"}, {"colm", "Colm Tuite"}} {
			components.ContextMenuRadioItem(p.label, func() bool { return demoPerson.Get() == p.v }).OnClick(func() {
				demoPerson.Set(p.v)
				demoOpen.Set(false)
			})
		}
	})
}

func Basic() {
	area := trigger("Right click here")
	components.ContextMenu(area, basicOpen, components.ContextMenuProps{}, func() {
		components.ContextMenuItem("Back", components.ContextMenuItemProps{}).OnClick(closeOn(basicOpen, basicOpen))
		components.ContextMenuItem("Forward", components.ContextMenuItemProps{Disabled: true}).OnClick(closeOn(basicOpen, basicOpen))
		components.ContextMenuItem("Reload", components.ContextMenuItemProps{}).OnClick(closeOn(basicOpen, basicOpen))
	})
}

func Submenu() {
	area := trigger("Right click here")
	components.ContextMenu(area, subOpen, components.ContextMenuProps{}, func() {
		components.ContextMenuItem("Copy", components.ContextMenuItemProps{Shortcut: "⌘C"}).OnClick(closeOn(subOpen, subTools))
		components.ContextMenuItem("Cut", components.ContextMenuItemProps{Shortcut: "⌘X"}).OnClick(closeOn(subOpen, subTools))
		components.ContextMenuSubMenu("More Tools", subTools, func() {
			components.ContextMenuItem("Save Page...", components.ContextMenuItemProps{}).OnClick(closeOn(subOpen, subTools))
			components.ContextMenuItem("Create Shortcut...", components.ContextMenuItemProps{}).OnClick(closeOn(subOpen, subTools))
			components.ContextMenuItem("Name Window...", components.ContextMenuItemProps{}).OnClick(closeOn(subOpen, subTools))
			components.ContextMenuSeparator()
			components.ContextMenuItem("Developer Tools", components.ContextMenuItemProps{}).OnClick(closeOn(subOpen, subTools))
			components.ContextMenuSeparator()
			components.ContextMenuItem("Delete", components.ContextMenuItemProps{Destructive: true}).OnClick(closeOn(subOpen, subTools))
		})
	})
}

func Shortcuts() {
	area := trigger("Right click here")
	components.ContextMenu(area, shortOpen, components.ContextMenuProps{}, func() {
		for _, it := range []struct {
			label, sc string
			dis       bool
		}{
			{"Back", "⌘[", false}, {"Forward", "⌘]", true}, {"Reload", "⌘R", false},
		} {
			components.ContextMenuItem(it.label, components.ContextMenuItemProps{Shortcut: it.sc, Disabled: it.dis}).OnClick(closeOn(shortOpen, shortOpen))
		}
		components.ContextMenuSeparator()
		components.ContextMenuItem("Save", components.ContextMenuItemProps{Shortcut: "⌘S"}).OnClick(closeOn(shortOpen, shortOpen))
		components.ContextMenuItem("Save As...", components.ContextMenuItemProps{Shortcut: "⇧⌘S"}).OnClick(closeOn(shortOpen, shortOpen))
	})
}

func Groups() {
	area := trigger("Right click here")
	components.ContextMenu(area, groupsOpen, components.ContextMenuProps{}, func() {
		components.ContextMenuLabel("File")
		for _, it := range [][2]string{{"New File", "⌘N"}, {"Open File", "⌘O"}, {"Save", "⌘S"}} {
			components.ContextMenuItem(it[0], components.ContextMenuItemProps{Shortcut: it[1]}).OnClick(closeOn(groupsOpen, groupsOpen))
		}
		components.ContextMenuSeparator()
		components.ContextMenuLabel("Edit")
		for _, it := range [][2]string{{"Undo", "⌘Z"}, {"Redo", "⇧⌘Z"}} {
			components.ContextMenuItem(it[0], components.ContextMenuItemProps{Shortcut: it[1]}).OnClick(closeOn(groupsOpen, groupsOpen))
		}
		components.ContextMenuSeparator()
		for _, it := range [][2]string{{"Cut", "⌘X"}, {"Copy", "⌘C"}, {"Paste", "⌘V"}} {
			components.ContextMenuItem(it[0], components.ContextMenuItemProps{Shortcut: it[1]}).OnClick(closeOn(groupsOpen, groupsOpen))
		}
		components.ContextMenuSeparator()
		components.ContextMenuItem("Delete", components.ContextMenuItemProps{Shortcut: "⌫", Destructive: true}).OnClick(closeOn(groupsOpen, groupsOpen))
	})
}

func Icons() {
	area := trigger("Right click here")
	components.ContextMenu(area, iconsOpen, components.ContextMenuProps{}, func() {
		components.ContextMenuItem("Copy", components.ContextMenuItemProps{Icon: copyIcon}).OnClick(closeOn(iconsOpen, iconsOpen))
		components.ContextMenuItem("Cut", components.ContextMenuItemProps{Icon: scissorsIcon}).OnClick(closeOn(iconsOpen, iconsOpen))
		components.ContextMenuItem("Paste", components.ContextMenuItemProps{Icon: pasteIcon}).OnClick(closeOn(iconsOpen, iconsOpen))
		components.ContextMenuSeparator()
		components.ContextMenuItem("Delete", components.ContextMenuItemProps{Icon: trashIcon, Destructive: true}).OnClick(closeOn(iconsOpen, iconsOpen))
	})
}

func Checkboxes() {
	area := trigger("Right click here")
	components.ContextMenu(area, checkOpen, components.ContextMenuProps{}, func() {
		components.ContextMenuCheckItem("Show Bookmarks Bar", func() bool { return checkBookmarks.Get() }).OnClick(func() {
			checkBookmarks.Set(!checkBookmarks.Peek())
		})
		components.ContextMenuCheckItem("Show Full URLs", func() bool { return checkFullURLs.Get() }).OnClick(func() {
			checkFullURLs.Set(!checkFullURLs.Peek())
		})
		components.ContextMenuCheckItem("Show Developer Tools", func() bool { return checkDev.Get() }).OnClick(func() {
			checkDev.Set(!checkDev.Peek())
		})
	})
}

func Radio() {
	area := trigger("Right click here")
	components.ContextMenu(area, radioOpen, components.ContextMenuProps{}, func() {
		components.ContextMenuLabel("People")
		for _, p := range []struct{ v, label string }{{"pedro", "Pedro Duarte"}, {"colm", "Colm Tuite"}} {
			components.ContextMenuRadioItem(p.label, func() bool { return radioUser.Get() == p.v }).OnClick(func() {
				radioUser.Set(p.v)
				radioOpen.Set(false)
			})
		}
		components.ContextMenuSeparator()
		components.ContextMenuLabel("Theme")
		for _, t := range []struct{ v, label string }{{"light", "Light"}, {"dark", "Dark"}, {"system", "System"}} {
			components.ContextMenuRadioItem(t.label, func() bool { return radioTheme.Get() == t.v }).OnClick(func() {
				radioTheme.Set(t.v)
				radioOpen.Set(false)
			})
		}
	})
}

func Destructive() {
	area := trigger("Right click here")
	components.ContextMenu(area, destructOpen, components.ContextMenuProps{}, func() {
		components.ContextMenuItem("Edit", components.ContextMenuItemProps{Icon: pencilIcon}).OnClick(closeOn(destructOpen, destructOpen))
		components.ContextMenuItem("Share", components.ContextMenuItemProps{Icon: shareIcon}).OnClick(closeOn(destructOpen, destructOpen))
		components.ContextMenuSeparator()
		components.ContextMenuItem("Delete", components.ContextMenuItemProps{Icon: trashIcon, Destructive: true}).OnClick(closeOn(destructOpen, destructOpen))
	})
}

func sideMenu(label string, open *ui.Signal[bool], side components.ContextMenuSide) {
	// The official grid is max-w-sm (384) with gap-4: cells of 184×104
	// (aspect-video), smaller than the other demos' 320×180 trigger.
	tk := theme.TokensOf()
	area := ui.Row().Style(s.Width(184), s.Height(103.5), s.Align(s.Center), s.Justify(s.Center), s.Radius(tk.Radius+4), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(tk.Border))
	area.Children(func() {
		ui.Text(label).Style(s.FontSize(14), s.TextColor(tk.Foreground))
	})
	components.ContextMenu(area, open, components.ContextMenuProps{Side: side}, func() {
		for _, l := range []string{"Back", "Forward", "Reload"} {
			components.ContextMenuItem(l, components.ContextMenuItemProps{}).OnClick(func() {
				open.Set(false)
			})
		}
	})
}

func Sides() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			sideMenu("Right click (top)", sideTopOpen, components.ContextMenuSideTop)
			sideMenu("Right click (right)", sideRightOpen, components.ContextMenuSideRight)
		})
		ui.Row().Style(s.Gap(16)).Children(func() {
			sideMenu("Right click (bottom)", sideBottomOpen, components.ContextMenuSideBottom)
			sideMenu("Right click (left)", sideLeftOpen, components.ContextMenuSideLeft)
		})
	})
}

func rtlSubMenu(label string, open, sibling *ui.Signal[bool], content func()) {
	components.ContextMenuSubMenu(label, open, func() {
		// w-44 includes the panel's 4px padding and 1px border on each side.
		ui.Column().Style(s.Width(176 - 2*(4+1))).Children(content)
	})
	ui.Watch(func() bool { return open.Get() }, func(on, _ bool) {
		if on {
			sibling.Set(false)
		}
	})
}

func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		area := trigger("انقر بزر الماوس الأيمن هنا")
		components.ContextMenu(area, rtlOpen, components.ContextMenuProps{Width: 192}, func() {
			rtlSubMenu("التنقل", rtlNavigation, rtlTools, func() {
				components.ContextMenuItem("رجوع", components.ContextMenuItemProps{Icon: backIcon, Shortcut: "⌘["}).OnClick(closeOn(rtlOpen, rtlNavigation))
				components.ContextMenuItem("تقدم", components.ContextMenuItemProps{Icon: forwardIcon, Shortcut: "⌘]", Disabled: true})
				components.ContextMenuItem("إعادة تحميل", components.ContextMenuItemProps{Icon: reloadIcon, Shortcut: "R⌘"}).OnClick(closeOn(rtlOpen, rtlNavigation))
			})
			rtlSubMenu("المزيد من الأدوات", rtlTools, rtlNavigation, func() {
				for _, label := range []string{"حفظ الصفحة...", "إنشاء اختصار...", "تسمية النافذة..."} {
					components.ContextMenuItem(label, components.ContextMenuItemProps{}).OnClick(closeOn(rtlOpen, rtlTools))
				}
				components.ContextMenuSeparator()
				components.ContextMenuItem("أدوات المطور", components.ContextMenuItemProps{}).OnClick(closeOn(rtlOpen, rtlTools))
				components.ContextMenuSeparator()
				components.ContextMenuItem("حذف", components.ContextMenuItemProps{Destructive: true}).OnClick(closeOn(rtlOpen, rtlTools))
			})
			components.ContextMenuSeparator()
			components.ContextMenuCheckItem("إظهار الإشارات المرجعية", func() bool { return rtlBookmarks.Get() }).OnClick(func() {
				rtlBookmarks.Set(!rtlBookmarks.Peek())
			})
			components.ContextMenuCheckItem("إظهار عناوين URL الكاملة", func() bool { return rtlFullURLs.Get() }).OnClick(func() {
				rtlFullURLs.Set(!rtlFullURLs.Peek())
			})
			components.ContextMenuSeparator()
			components.ContextMenuLabel("الأشخاص")
			for _, p := range []struct{ v, label string }{{"pedro", "Pedro Duarte"}, {"colm", "Colm Tuite"}} {
				components.ContextMenuRadioItem(p.label, func() bool { return rtlPerson.Get() == p.v }).OnClick(func() {
					rtlPerson.Set(p.v)
					rtlOpen.Set(false)
				})
			}
		})
		ui.Watch(func() bool { return rtlOpen.Get() }, func(on, _ bool) {
			if !on {
				rtlNavigation.Set(false)
				rtlTools.Set(false)
			}
		})
	})
}
