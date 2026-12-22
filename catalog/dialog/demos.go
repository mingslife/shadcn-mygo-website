package dialog

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	profileDialog(c, labels{
		trigger: "Open Dialog", title: "Edit profile",
		description: "Make changes to your profile here. Click save when you're done.",
		name:        "Name", username: "Username", cancel: "Cancel", save: "Save changes",
	})
}

func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		profileDialog(c, labels{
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

type profile struct{ name, username string }

type editor struct {
	open         bool
	saved, draft profile
}

func profileDialog(c *ui.Context, t labels) {
	trigger := components.Button(c, t.trigger, components.ButtonProps{Variant: components.ButtonOutline})
	s := ui.Local(trigger, "profile", func() editor {
		return editor{saved: profile{"Pedro Duarte", "@peduarte"}}
	})
	if trigger.Clicked() {
		s.draft = s.saved
		s.open = true
	}
	components.Dialog(c, &s.open, components.DialogProps{Title: t.title}, func() {
		components.DialogHeader(c, t.title, t.description)
		components.FieldGroup(c, func() {
			components.Field(c, components.FieldProps{Label: t.name}, func() ui.Element {
				return components.Input(c, &s.draft.name, components.InputProps{})
			})
			components.Field(c, components.FieldProps{Label: t.username}, func() ui.Element {
				return components.Input(c, &s.draft.username, components.InputProps{})
			})
		}).Gap(20)
		components.DialogFooter(c, func() {
			if components.Button(c, t.cancel, components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
				s.open = false
			}
			if components.Button(c, t.save, components.ButtonProps{}).Clicked() {
				s.saved = s.draft
				s.open = false
			}
		})
	})
}
