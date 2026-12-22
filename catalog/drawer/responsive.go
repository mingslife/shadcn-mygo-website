package drawer

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Responsive() {
	trigger := components.Button("Edit Profile", components.ButtonProps{Variant: components.ButtonOutline}).Style(style.Radius(999))
	drawerOpen := ui.NewSignal(false)
	dialogOpen := ui.NewSignal(false)
	draftEmail := ui.NewSignal("shadcn@example.com")
	draftUsername := ui.NewSignal("@shadcn")
	savedEmail := ui.NewSignal("shadcn@example.com")
	savedUsername := ui.NewSignal("@shadcn")
	width := ui.Current().Size().Get().Width
	trigger.OnClick(func() {
		draftEmail.Set(savedEmail.Peek())
		draftUsername.Set(savedUsername.Peek())
		if width >= desktopWidth {
			dialogOpen.Set(true)
		} else {
			drawerOpen.Set(true)
		}
	})
	const title = "Edit profile"
	const description = "Make changes to your profile here. Click save when you're done."
	form := func(open *ui.Signal[bool]) {
		components.FieldGroup(func() {
			components.Field(components.FieldProps{Label: "Email"}, func() ui.Element {
				return components.Input(draftEmail, components.InputProps{}).Style(style.Width(style.Fill))
			})
			components.Field(components.FieldProps{Label: "Username"}, func() ui.Element {
				return components.Input(draftUsername, components.InputProps{}).Style(style.Width(style.Fill))
			})
			components.Button("Save changes", components.ButtonProps{}).Style(style.Radius(999)).OnClick(func() {
				savedEmail.Set(draftEmail.Peek())
				savedUsername.Set(draftUsername.Peek())
				open.Set(false)
			})
		}).Style(style.Gap(20))
	}
	components.Dialog(dialogOpen, components.DialogProps{Title: title, Width: 425}, func() {
		components.DialogHeader(title, description)
		form(dialogOpen)
	})
	components.Drawer(drawerOpen, components.DrawerProps{Title: title}, func() {
		components.DrawerHeader(title, description)
		ui.Column().Style(style.Padding(16)).Children(func() { form(drawerOpen) })
	})
}
