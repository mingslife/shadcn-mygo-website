package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
)

var (
	rtlMenu  bool
	rtlSub   bool
	rtlLabel = "personal"
)

// RTL lays the message-actions group right to left, in Arabic; the submenu
// opens to the left, as the reading goes.
func RTL(c *ui.Context) {
	direction.Provider(c, direction.RightToLeft, func() {
		// Room on the left for the submenu, as the docs' wider preview has.
		ui.Row(c).FillWidth().Padding(0, 0, 0, 144).Children(func() {
			items := []components.ButtonGroupItem{{Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}}
			components.ButtonGroup(c, components.ButtonGroupProps{Items: items, Title: "Message actions"}, func() {
				components.ButtonGroup(c, components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
					components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: arrowRight, Title: "Go Back"})
				})
				inner := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
				components.ButtonGroup(c, components.ButtonGroupProps{Items: inner}, func() {
					components.ButtonGroupStyleItem(c, components.Button(c, "أرشفة", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, inner)
					components.ButtonGroupStyleItem(c, components.Button(c, "تقرير", components.ButtonProps{Variant: components.ButtonOutline}), 1, components.ButtonGroupHorizontal, inner)
				})
				inner2 := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
				components.ButtonGroup(c, components.ButtonGroupProps{Items: inner2}, func() {
					components.ButtonGroupStyleItem(c, components.Button(c, "تأجيل", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, inner2)
					trigger := components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: more, Title: "More Options"})
					components.ButtonGroupStyleItem(c, trigger, 1, components.ButtonGroupHorizontal, inner2)
					components.DropdownMenu(c, trigger, &rtlMenu, components.DropdownMenuProps{Width: 160, AlignEnd: true}, func() {
						components.DropdownMenuItem(c, "وضع علامة كمقروء", components.DropdownMenuItemProps{Icon: mailCheck})
						components.DropdownMenuItem(c, "أرشفة", components.DropdownMenuItemProps{Icon: archive})
						components.DropdownMenuSeparator(c)
						components.DropdownMenuItem(c, "تأجيل", components.DropdownMenuItemProps{Icon: clock})
						components.DropdownMenuItem(c, "إضافة إلى التقويم", components.DropdownMenuItemProps{Icon: calendarPlus})
						components.DropdownMenuItem(c, "إضافة إلى القائمة", components.DropdownMenuItemProps{Icon: listFilter})
						components.DropdownMenuSubMenu(c, "تصنيف كـ...", &rtlSub, func() {
							for _, v := range []struct{ value, text string }{
								{"personal", "شخصي"}, {"work", "عمل"}, {"other", "آخر"},
							} {
								v := v
								if _, picked := components.DropdownMenuCheckItem(c, v.text, rtlLabel == v.value); picked {
									rtlLabel = v.value
								}
							}
						})
						components.DropdownMenuSeparator(c)
						components.DropdownMenuItem(c, "سلة المهملات", components.DropdownMenuItemProps{Icon: trash2, Destructive: true})
					})
					if !rtlMenu {
						rtlSub = false
					}
				})
			})
		})
	})
}
