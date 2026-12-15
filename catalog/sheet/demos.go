package sheet

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	rightOpen, leftOpen bool
	name, username      = "Pedro Duarte", "@peduarte"
)

func Demo(c *ui.Context) {
	if components.Button(c, "Open", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
		rightOpen = true
	}
	components.Sheet(c, &rightOpen, components.SheetProps{Side: components.SheetRight, Title: "Edit profile"}, func() {
		components.SheetHeader(c, "Edit profile", "Make changes to your profile here. Click save when you're done.")
		ui.Column(c).FillWidth().Gap(24).Children(func() {
			components.Field(c, components.FieldProps{Label: "Name"}, func() ui.Element {
				return components.Input(c, &name, components.InputProps{})
			})
			components.Field(c, components.FieldProps{Label: "Username"}, func() ui.Element {
				return components.Input(c, &username, components.InputProps{})
			})
		}).Grow(1)
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			if components.Button(c, "Save changes", components.ButtonProps{}).Clicked() {
				rightOpen = false
			}
			if components.Button(c, "Close", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
				rightOpen = false
			}
		})
	})
}

func Left(c *ui.Context) {
	if components.Button(c, "Open LeftSheet", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
		leftOpen = true
	}
	components.Sheet(c, &leftOpen, components.SheetProps{Side: components.SheetLeft, Title: "Settings"}, func() {
		components.SheetHeader(c, "Settings", "Panel from the left edge.")
	})
}
