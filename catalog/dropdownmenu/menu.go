package dropdownmenu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

type entry struct {
	label, value string
	props        components.DropdownMenuItemProps
	children     []entry
	checked      *ui.Signal[bool]
	selected     *ui.Signal[string]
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

func toggle(label string, value *ui.Signal[bool], icon *ui.SVG, disabled bool) entry {
	return entry{label: label, checked: value, props: components.DropdownMenuItemProps{Icon: icon, Disabled: disabled}}
}

func radio(label, value string, selected *ui.Signal[string], icon *ui.SVG) entry {
	return entry{label: label, value: value, selected: selected, props: components.DropdownMenuItemProps{Icon: icon}}
}

func button(label string) ui.Element {
	return components.Button(label, components.ButtonProps{Variant: components.ButtonOutline})
}

// branch holds one submenu's open state, keyed by position in its parent's
// entries, so items keep their checked state across menu rebuilds.
type branch struct {
	open      *ui.Signal[bool]
	childOpen *ui.Signal[bool]
	children  map[int]*branch
}

func newBranch(entries []entry) *branch {
	b := &branch{open: ui.NewSignal(false), childOpen: ui.NewSignal(false), children: map[int]*branch{}}
	var kids []*branch
	for i, e := range entries {
		if e.kind == submenu {
			k := newBranch(e.children)
			b.children[i] = k
			kids = append(kids, k)
		}
	}
	if len(kids) > 0 {
		ui.Watch(func() bool {
			for _, k := range kids {
				if k.open.Get() || k.childOpen.Get() {
					return true
				}
			}
			return false
		}, func(v, _ bool) { b.childOpen.Set(v) })
	}
	return b
}

func (b *branch) closeAll() {
	b.open.Set(false)
	for _, k := range b.children {
		k.closeAll()
	}
}

func show(trigger ui.Element, width float32, end bool, entries ...entry) {
	root := newBranch(entries)
	components.DropdownMenu(trigger, root.open, components.DropdownMenuProps{Width: width, AlignEnd: end}, func() {
		render(root.open, root, entries)
	})
	ui.Watch(func() bool { return root.open.Get() }, func(on, _ bool) {
		if !on {
			for _, k := range root.children {
				k.closeAll()
			}
		}
	})
}

func render(open *ui.Signal[bool], at *branch, entries []entry) {
	for i, e := range entries {
		switch {
		case e.kind == section:
			components.DropdownMenuLabel(e.label)
		case e.kind == separator:
			components.DropdownMenuSeparator()
		case e.kind == submenu:
			child := at.children[i]
			if child == nil {
				child = newBranch(e.children)
				at.children[i] = child
			}
			components.DropdownMenuSubMenuWith(e.label, child.open,
				components.DropdownMenuSubMenuProps{Icon: e.props.Icon, ChildOpen: child.childOpen}, func() {
					render(open, child, e.children)
				})
		case e.checked != nil:
			checked := e.checked
			components.DropdownMenuCheckItemWith(e.label, func() bool { return checked.Get() }, e.props).OnClick(func() {
				checked.Set(!checked.Peek())
			})
		case e.selected != nil:
			selected := e.selected
			components.DropdownMenuRadioItem(e.label, func() bool { return selected.Get() == e.value }, e.props).OnClick(func() {
				selected.Set(e.value)
			})
		case e.kind == item:
			components.DropdownMenuItem(e.label, e.props).OnClick(func() {
				open.Set(false)
			})
		}
	}
}
