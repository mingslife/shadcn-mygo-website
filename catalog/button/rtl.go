package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
)

// RTL lays the docs row right to left, in Arabic; the trailing arrow points
// the way the reading goes, as rtl:rotate-180 does on ArrowRight.
func RTL(c *ui.Context) {
	direction.Provider(c, direction.RightToLeft, func() {
		ui.Row(c).Gap(8).Center().Children(func() {
			components.Button(c, "زر", components.ButtonProps{Variant: components.ButtonOutline})
			components.Button(c, "حذف", components.ButtonProps{Variant: components.ButtonDestructive})
			components.Button(c, "إرسال", components.ButtonProps{Variant: components.ButtonOutline, Icon: arrowLeft, IconEnd: true})
			components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: plus, Title: "Add"})
			components.Button(c, "جاري التحميل", components.ButtonProps{Variant: components.ButtonSecondary, Disabled: true, Spinner: true})
		})
	})
}