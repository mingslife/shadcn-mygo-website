package contextmenu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The menu's own state, as the docs demo: a browser's menu with a submenu, two
// checkable items and a list of people.
var (
	open      bool
	tools     bool
	bookmarks = true
	fullURLs  = false
	person    = 0
	peoples   = []string{"Pedro Duarte", "Colm Tuite"}
)

func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	area := ui.Row(c).Width(320).Height(140).Center().Radius(tk.Radius).
		BorderWidth(1).BorderStyle(ui.BorderDashed).BorderColor(tk.Border)
	area.Children(func() {
		ui.Text(c, "Right-click here").FontSize(14).TextColor(tk.MutedForeground)
	})
	components.ContextMenu(c, area, &open, components.ContextMenuProps{Width: 224}, func() {
		// A chosen item closes the menu, the submenu with it.
		choose := func(chosen bool) {
			if chosen {
				open, tools = false, false
			}
		}
		_, chosen := components.ContextMenuItem(c, "Back", components.ContextMenuItemProps{Shortcut: "⌘["})
		choose(chosen)
		_, chosen = components.ContextMenuItem(c, "Forward", components.ContextMenuItemProps{Shortcut: "⌘]", Disabled: true})
		choose(chosen)
		_, chosen = components.ContextMenuItem(c, "Reload", components.ContextMenuItemProps{Shortcut: "⌘R"})
		choose(chosen)

		components.ContextMenuSubMenu(c, "More Tools", &tools, func() {
			_, chosen := components.ContextMenuItem(c, "Save Page…", components.ContextMenuItemProps{Shortcut: "⌘S"})
			choose(chosen)
			_, chosen = components.ContextMenuItem(c, "Create Shortcut…", components.ContextMenuItemProps{})
			choose(chosen)
			_, chosen = components.ContextMenuItem(c, "Name Window…", components.ContextMenuItemProps{})
			choose(chosen)
			components.ContextMenuSeparator(c)
			_, chosen = components.ContextMenuItem(c, "Developer Tools", components.ContextMenuItemProps{Shortcut: "⌥⌘I"})
			choose(chosen)
			_, chosen = components.ContextMenuItem(c, "Delete", components.ContextMenuItemProps{Destructive: true})
			choose(chosen)
		})

		components.ContextMenuSeparator(c)
		_, chosen = components.ContextMenuCheckItem(c, "Show Bookmarks", bookmarks)
		if chosen {
			bookmarks = !bookmarks
		}
		_, chosen = components.ContextMenuCheckItem(c, "Show Full URLs", fullURLs)
		if chosen {
			fullURLs = !fullURLs
		}

		components.ContextMenuSeparator(c)
		components.ContextMenuLabel(c, "People")
		for i, name := range peoples {
			_, chosen := components.ContextMenuCheckItem(c, name, person == i)
			if chosen {
				person = i
				open = false
			}
		}
	})
}
