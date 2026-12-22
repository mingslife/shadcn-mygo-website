package buttongroup

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
)

var (
	rtlMenu  = ui.NewSignal(false)
	rtlSub   = ui.NewSignal(false)
	rtlLabel = ui.NewSignal("personal")
)

// RTL lays the message-actions group right to left, in Arabic; the submenu
// opens to the left, as the reading goes.
func RTL() {
	direction.Provider(direction.RightToLeft, func() {
		// Room on the left for the submenu, as the docs' wider preview has.
		ui.Row().Style(s.Width(s.Fill), s.Padding(0, 0, 0, 144)).Children(func() {
			items := []components.ButtonGroupItem{{Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}}
			ui.Watch(rtlMenu.Get, func(open, _ bool) {
				if !open {
					rtlSub.Set(false)
				}
			})
			components.ButtonGroup(components.ButtonGroupProps{Items: items, Title: "Message actions"}, func() {
				components.ButtonGroup(components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
					components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: arrowRight, Title: "Go Back"})
				})
				inner := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
				components.ButtonGroup(components.ButtonGroupProps{Items: inner}, func() {
					components.ButtonGroupStyleItem(components.Button("أرشفة", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, inner)
					components.ButtonGroupStyleItem(components.Button("تقرير", components.ButtonProps{Variant: components.ButtonOutline}), 1, components.ButtonGroupHorizontal, inner)
				})
				inner2 := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
				components.ButtonGroup(components.ButtonGroupProps{Items: inner2}, func() {
					components.ButtonGroupStyleItem(components.Button("تأجيل", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, inner2)
					trigger := components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: more, Title: "More Options"})
					components.ButtonGroupStyleItem(trigger, 1, components.ButtonGroupHorizontal, inner2)
					components.DropdownMenu(trigger, rtlMenu, components.DropdownMenuProps{Width: 160, AlignEnd: true}, func() {
						components.DropdownMenuItem("وضع علامة كمقروء", components.DropdownMenuItemProps{Icon: mailCheck})
						components.DropdownMenuItem("أرشفة", components.DropdownMenuItemProps{Icon: archive})
						components.DropdownMenuSeparator()
						components.DropdownMenuItem("تأجيل", components.DropdownMenuItemProps{Icon: clock})
						components.DropdownMenuItem("إضافة إلى التقويم", components.DropdownMenuItemProps{Icon: calendarPlus})
						components.DropdownMenuItem("إضافة إلى القائمة", components.DropdownMenuItemProps{Icon: listFilter})
						components.DropdownMenuSubMenu("تصنيف كـ...", rtlSub, func() {
							for _, v := range []struct{ value, text string }{
								{"personal", "شخصي"}, {"work", "عمل"}, {"other", "آخر"},
							} {
								v := v
								components.DropdownMenuCheckItem(v.text, func() bool { return rtlLabel.Get() == v.value }).OnClick(func() {
									rtlLabel.Set(v.value)
								})
							}
						})
						components.DropdownMenuSeparator()
						components.DropdownMenuItem("سلة المهملات", components.DropdownMenuItemProps{Icon: trash2, Destructive: true})
					})
				})
			})
		})
	})
}
