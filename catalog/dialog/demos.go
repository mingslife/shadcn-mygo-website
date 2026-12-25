package dialog

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo() {
	profileDialog(labels{
		trigger: "Open Dialog", title: "Edit profile",
		description: "Make changes to your profile here. Click save when you're done.",
		name:        "Name", username: "Username", cancel: "Cancel", save: "Save changes",
	})
}

func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		profileDialog(labels{
			trigger: "فتح الحوار", title: "تعديل الملف الشخصي",
			description: "قم بإجراء تغييرات على ملفك الشخصي هنا. انقر فوق حفظ عند الانتهاء.",
			name:        "الاسم", username: "اسم المستخدم", cancel: "إلغاء", save: "حفظ التغييرات",
		})
	})
}

type labels struct {
	trigger, title, description  string
	name, username, cancel, save string
}

func profileDialog(t labels) {
	trigger := components.Button(t.trigger, components.ButtonProps{Variant: components.ButtonOutline})
	open := ui.NewSignal(false)
	draftName, draftUsername := ui.NewSignal("Pedro Duarte"), ui.NewSignal("@peduarte")
	savedName, savedUsername := ui.NewSignal("Pedro Duarte"), ui.NewSignal("@peduarte")
	trigger.OnClick(func() {
		draftName.Set(savedName.Peek())
		draftUsername.Set(savedUsername.Peek())
		open.Set(true)
	})
	components.Dialog(open, components.DialogProps{Title: t.title}, func() {
		components.DialogHeader(t.title, t.description)
		components.FieldGroup(func() {
			components.Field(components.FieldProps{Label: t.name}, func() ui.Element {
				return components.Input(draftName, components.InputProps{})
			})
			components.Field(components.FieldProps{Label: t.username}, func() ui.Element {
				return components.Input(draftUsername, components.InputProps{})
			})
		}).Style(s.Gap(20))
		components.DialogFooter(func() {
			components.Button(t.cancel, components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
				open.Set(false)
			})
			components.Button(t.save, components.ButtonProps{}).OnClick(func() {
				savedName.Set(draftName.Peek())
				savedUsername.Set(draftUsername.Peek())
				open.Set(false)
			})
		})
	})
}
