package menubar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	file, edit, view, profiles bool
	showBookmarks              = true
	showFullURLs               bool
	person                     = 0
)

func Demo(c *ui.Context) {
	choose := func(chosen bool) {
		if chosen {
			file, edit, view = false, false, false
		}
	}
	components.Menubar(c, []components.MenubarMenu{
		{Title: "File", Open: &file, Width: 200, Content: func() {
			_, a := components.MenubarItem(c, "New Tab", components.MenubarItemProps{Shortcut: "⌘T"})
			_, b := components.MenubarItem(c, "New Window", components.MenubarItemProps{Shortcut: "⌘N"})
			choose(a || b)
			components.MenubarSeparator(c)
			_, d := components.MenubarItem(c, "Print…", components.MenubarItemProps{Shortcut: "⌘P"})
			choose(d)
		}},
		{Title: "Edit", Open: &edit, Width: 200, Content: func() {
			_, a := components.MenubarItem(c, "Undo", components.MenubarItemProps{Shortcut: "⌘Z"})
			_, b := components.MenubarItem(c, "Redo", components.MenubarItemProps{Shortcut: "⇧⌘Z", Disabled: true})
			choose(a || b)
			components.MenubarSeparator(c)
			components.MenubarSubMenu(c, "Find", &profiles, func() {
				components.MenubarItem(c, "Find…", components.MenubarItemProps{Shortcut: "⌘F"})
				components.MenubarItem(c, "Find Next", components.MenubarItemProps{Shortcut: "⌘G"})
			})
		}},
		{Title: "View", Open: &view, Width: 224, Content: func() {
			if _, picked := components.MenubarCheckItem(c, "Show Bookmarks", showBookmarks); picked {
				showBookmarks = !showBookmarks
			}
			if _, picked := components.MenubarCheckItem(c, "Show Full URLs", showFullURLs); picked {
				showFullURLs = !showFullURLs
			}
			components.MenubarSeparator(c)
			components.MenubarLabel(c, "People")
			for i, name := range []string{"Pedro Duarte", "Colm Tuite"} {
				if _, picked := components.MenubarCheckItem(c, name, person == i); picked {
					person, view = i, false
				}
			}
		}},
	})
}
