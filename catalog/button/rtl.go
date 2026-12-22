package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
)

// RTL lays the docs row right to left, in Arabic; the trailing arrow points
// the way the reading goes, as rtl:rotate-180 does on ArrowRight.
func RTL() {
	direction.Provider(direction.RightToLeft, func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			components.Button("زر", components.ButtonProps{Variant: components.ButtonOutline})
			components.Button("حذف", components.ButtonProps{Variant: components.ButtonDestructive})
			components.Button("إرسال", components.ButtonProps{Variant: components.ButtonOutline, Icon: arrowLeft, IconEnd: true})
			components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: plus, Title: "Add"})
			components.Button("جاري التحميل", components.ButtonProps{Variant: components.ButtonSecondary, Disabled: true, Spinner: true})
		})
	})
}
