package dropdownmenu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	open        bool
	showToolbar = true
)

var (
	userIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>`))
	editIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>`))
	copyIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="14" height="14" x="8" y="8" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>`))
	trashIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/></svg>`))
)

func Demo(c *ui.Context) {
	b := components.Button(c, "Open Menu", components.ButtonProps{Variant: components.ButtonOutline, Title: "Open menu"})
	components.DropdownMenu(c, b, &open, components.DropdownMenuProps{Width: 200}, func() {
		components.DropdownMenuLabel(c, "My Account")
		components.DropdownMenuSeparator(c)
		_, profile := components.DropdownMenuItem(c, "Profile", components.DropdownMenuItemProps{Icon: userIcon, Shortcut: "⇧⌘P"})
		_, billing := components.DropdownMenuItem(c, "Billing", components.DropdownMenuItemProps{Shortcut: "⌘B"})
		if profile || billing {
			open = false
		}
		components.DropdownMenuSeparator(c)
		if _, picked := components.DropdownMenuCheckItem(c, "Show Toolbar", showToolbar); picked {
			showToolbar = !showToolbar
		}
		components.DropdownMenuSeparator(c)
		if _, deleted := components.DropdownMenuItem(c, "Delete", components.DropdownMenuItemProps{Icon: trashIcon, Destructive: true}); deleted {
			open = false
		}
	})
}

func WithIcons(c *ui.Context) {
	b := components.Button(c, "Edit", components.ButtonProps{Variant: components.ButtonOutline, Title: "Edit menu"})
	components.DropdownMenu(c, b, &open, components.DropdownMenuProps{Width: 200}, func() {
		components.DropdownMenuItem(c, "Edit", components.DropdownMenuItemProps{Icon: editIcon})
		components.DropdownMenuItem(c, "Copy", components.DropdownMenuItemProps{Icon: copyIcon})
		components.DropdownMenuSeparator(c)
		components.DropdownMenuItem(c, "Delete", components.DropdownMenuItemProps{Icon: trashIcon, Destructive: true})
	})
}
