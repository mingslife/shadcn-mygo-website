package dropdownmenu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

type entry struct {
	label, value string
	props        components.DropdownMenuItemProps
	children     []entry
	checked      *bool
	selected     *string
	kind         entryKind
}

type entryKind uint8

const (
	item entryKind = iota
	section
	separator
	submenu
)

var rule = entry{kind: separator}

func heading(label string) entry              { return entry{kind: section, label: label} }
func action(label string, icon *ui.SVG) entry { return command(label, "", icon) }
func command(label, shortcut string, icon *ui.SVG) entry {
	return entry{label: label, props: components.DropdownMenuItemProps{Icon: icon, Shortcut: shortcut}}
}
func danger(label, shortcut string, icon *ui.SVG) entry {
	e := command(label, shortcut, icon)
	e.props.Destructive = true
	return e
}
func sub(label string, icon *ui.SVG, children ...entry) entry {
	return entry{kind: submenu, label: label, props: components.DropdownMenuItemProps{Icon: icon}, children: children}
}
func toggle(label string, value *bool, icon *ui.SVG, disabled bool) entry {
	return entry{label: label, checked: value, props: components.DropdownMenuItemProps{Icon: icon, Disabled: disabled}}
}
func radio(label, value string, selected *string, icon *ui.SVG) entry {
	return entry{label: label, value: value, selected: selected, props: components.DropdownMenuItemProps{Icon: icon}}
}

func button(c *ui.Context, label string) ui.Element {
	return components.Button(c, label, components.ButtonProps{Variant: components.ButtonOutline})
}

type branch struct {
	open     bool
	children map[int]*branch
}

func show(c *ui.Context, trigger ui.Element, width float32, end bool, entries ...entry) {
	root := ui.Local(trigger, "menu", func() branch { return branch{} })
	components.DropdownMenu(c, trigger, &root.open, components.DropdownMenuProps{Width: width, AlignEnd: end}, func() {
		render(c, &root.open, root, entries)
	})
	if !root.open {
		clear(root.children)
	}
}

func render(c *ui.Context, open *bool, at *branch, entries []entry) {
	for i, e := range entries {
		switch {
		case e.kind == section:
			components.DropdownMenuLabel(c, e.label)
		case e.kind == separator:
			components.DropdownMenuSeparator(c)
		case e.kind == submenu:
			if at.children == nil {
				at.children = make(map[int]*branch)
			}
			child := at.children[i]
			if child == nil {
				child = &branch{}
				at.children[i] = child
			}
			childOpen := false
			for _, nested := range child.children {
				childOpen = childOpen || nested.open
			}
			components.DropdownMenuSubMenuWith(c, e.label, &child.open,
				components.DropdownMenuSubMenuProps{Icon: e.props.Icon, ChildOpen: &childOpen}, func() {
					render(c, open, child, e.children)
				})
			if !child.open {
				clear(child.children)
			}
		case e.checked != nil:
			if _, picked := components.DropdownMenuCheckItemWith(c, e.label, *e.checked, e.props); picked {
				*e.checked = !*e.checked
			}
		case e.selected != nil:
			if _, picked := components.DropdownMenuRadioItem(c, e.label, *e.selected == e.value, e.props); picked {
				*e.selected = e.value
			}
		case e.kind == item:
			if _, picked := components.DropdownMenuItem(c, e.label, e.props); picked {
				*open = false
				c.Invalidate()
			}
		}
	}
}
