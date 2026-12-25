package drawer

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Responsive() {
	tk := theme.TokensOf()
	trigger := rheaButtonStyle(components.Button("Edit Profile", components.ButtonProps{Variant: components.ButtonOutline}))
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
	// The docs' ProfileForm: grid items-start gap-6 with gap-3 label fields.
	form := func(open *ui.Signal[bool]) {
		ui.Column().Style(style.Width(style.Fill), style.Gap(24), style.Align(style.Start)).Children(func() {
			field := func(label string, value *ui.Signal[string]) {
				ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
					// base-rhea Label is leading-none (14) and Input is rounded-2xl (18).
					lbl := components.Label(label, components.LabelProps{}).Style(style.FixedLineHeight(14))
					in := components.Input(value, components.InputProps{}).Style(style.Width(style.Fill), style.Radius(tk.Radius+8))
					components.LabelFor(lbl, in)
				})
			}
			field("Email", draftEmail)
			field("Username", draftUsername)
			rheaButtonStyle(components.Button("Save changes", components.ButtonProps{})).OnClick(func() {
				savedEmail.Set(draftEmail.Peek())
				savedUsername.Set(draftUsername.Peek())
				open.Set(false)
			})
		})
	}
	components.Dialog(dialogOpen, components.DialogProps{Title: title, Width: 425, Rhea: true}, func() {
		components.DialogHeader(title, description)
		form(dialogOpen)
	})
	components.Drawer(drawerOpen, components.DrawerProps{Title: title}, func() {
		components.DrawerHeader(title, description)
		ui.Column().Style(style.Padding(16)).Children(func() { form(drawerOpen) })
	})
}
