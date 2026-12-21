package drawer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Responsive(c *ui.Context) {
	trigger := components.Button(c, "Edit Profile", components.ButtonProps{Variant: components.ButtonOutline}).Radius(999)
	type profile struct{ email, username string }
	type editor struct {
		drawer, dialog bool
		saved, draft   profile
	}
	s := ui.Local(trigger, "profile", func() editor {
		return editor{saved: profile{"shadcn@example.com", "@shadcn"}}
	})
	width, _ := c.Size()
	if trigger.Clicked() {
		s.draft = s.saved
		s.dialog = width >= desktopWidth
		s.drawer = !s.dialog
	}
	const title = "Edit profile"
	const description = "Make changes to your profile here. Click save when you're done."
	form := func(open *bool) {
		components.FieldGroup(c, func() {
			components.Field(c, components.FieldProps{Label: "Email"}, func() ui.Element {
				return components.Input(c, &s.draft.email, components.InputProps{}).FillWidth()
			})
			components.Field(c, components.FieldProps{Label: "Username"}, func() ui.Element {
				return components.Input(c, &s.draft.username, components.InputProps{}).FillWidth()
			})
			if components.Button(c, "Save changes", components.ButtonProps{}).Radius(999).Clicked() {
				s.saved = s.draft
				*open = false
				c.Invalidate()
			}
		}).Gap(20)
	}
	components.Dialog(c, &s.dialog, components.DialogProps{Title: title, Width: 425}, func() {
		components.DialogHeader(c, title, description)
		form(&s.dialog)
	})
	components.Drawer(c, &s.drawer, components.DrawerProps{Title: title}, func() {
		components.DrawerHeader(c, title, description)
		ui.Column(c).Padding(16).Children(func() { form(&s.drawer) })
	})
}
