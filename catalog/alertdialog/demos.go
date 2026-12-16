package alertdialog

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	demoOpen, basicOpen, smallOpen      bool
	mediaOpen, smallMediaOpen           bool
	destructiveOpen, rtlOpen, rtlSmOpen bool
)

var circleFadingPlus = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2a10 10 0 0 1 7.38 16.75"/><path d="M12 8v8"/><path d="M8 12h8"/><path d="M2.5 8.875a10 10 0 0 0-.5 3"/><path d="M2.83 16a10 10 0 0 0 2.43 3.4"/><path d="M4.636 5.235a10 10 0 0 1 .891-.857"/><path d="M8.644 21.42a10 10 0 0 0 7.631-.38"/></svg>`))

var bluetooth = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 7 10 10-5 5V2l5 5L7 17"/></svg>`))

var trash = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/><line x1="10" x2="10" y1="11" y2="17"/><line x1="14" x2="14" y1="11" y2="17"/></svg>`))

// trigger draws the outline button that opens *open.
func trigger(c *ui.Context, label string, open *bool, variant components.ButtonVariant) {
	if components.Button(c, label, components.ButtonProps{Variant: variant}).Clicked() {
		*open = true
	}
}

// confirm builds the Cancel/Continue pair; both close the dialog.
func confirm(c *ui.Context, open *bool, cancel, action string, actionVariant components.ButtonVariant) {
	if components.Button(c, cancel, components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
		*open = false
	}
	if components.Button(c, action, components.ButtonProps{Variant: actionVariant}).Clicked() {
		*open = false
	}
}

func Demo(c *ui.Context) {
	trigger(c, "Show Dialog", &demoOpen, components.ButtonOutline)
	components.AlertDialog(c, &demoOpen,
		"Are you absolutely sure?",
		"This action cannot be undone. This will permanently delete your account from our servers.",
		func() { confirm(c, &demoOpen, "Cancel", "Continue", components.ButtonDefault) })
}

func Basic(c *ui.Context) {
	trigger(c, "Show Dialog", &basicOpen, components.ButtonOutline)
	components.AlertDialog(c, &basicOpen,
		"Are you absolutely sure?",
		"This action cannot be undone. This will permanently delete your account and remove your data from our servers.",
		func() { confirm(c, &basicOpen, "Cancel", "Continue", components.ButtonDefault) })
}

// Small centers the header; Grow(1) splits the footer into two equal buttons.
func Small(c *ui.Context) {
	trigger(c, "Show Dialog", &smallOpen, components.ButtonOutline)
	components.AlertDialogWith(c, &smallOpen,
		"Allow accessory to connect?",
		"Do you want to allow the USB accessory to connect to this device?",
		func() {
			if components.Button(c, "Don't allow", components.ButtonProps{Variant: components.ButtonOutline}).Grow(1).Clicked() {
				smallOpen = false
			}
			if components.Button(c, "Allow", components.ButtonProps{}).Grow(1).Clicked() {
				smallOpen = false
			}
		}, components.AlertDialogProps{Small: true})
}

func Media(c *ui.Context) {
	trigger(c, "Share Project", &mediaOpen, components.ButtonOutline)
	components.AlertDialogWith(c, &mediaOpen,
		"Share this project?",
		"Anyone with the link will be able to view and edit this project.",
		func() { confirm(c, &mediaOpen, "Cancel", "Share", components.ButtonDefault) },
		components.AlertDialogProps{Media: circleFadingPlus})
}

func SmallMedia(c *ui.Context) {
	trigger(c, "Show Dialog", &smallMediaOpen, components.ButtonOutline)
	components.AlertDialogWith(c, &smallMediaOpen,
		"Allow accessory to connect?",
		"Do you want to allow the USB accessory to connect to this device?",
		func() {
			if components.Button(c, "Don't allow", components.ButtonProps{Variant: components.ButtonOutline}).Grow(1).Clicked() {
				smallMediaOpen = false
			}
			if components.Button(c, "Allow", components.ButtonProps{}).Grow(1).Clicked() {
				smallMediaOpen = false
			}
		}, components.AlertDialogProps{Small: true, Media: bluetooth})
}

func Destructive(c *ui.Context) {
	trigger(c, "Delete Chat", &destructiveOpen, components.ButtonDestructive)
	components.AlertDialogWith(c, &destructiveOpen,
		"Delete chat?",
		"This will permanently delete this chat conversation. View Settings to delete any memories saved during this chat.",
		func() {
			if components.Button(c, "Cancel", components.ButtonProps{Variant: components.ButtonOutline}).Grow(1).Clicked() {
				destructiveOpen = false
			}
			if components.Button(c, "Delete", components.ButtonProps{Variant: components.ButtonDestructive}).Grow(1).Clicked() {
				destructiveOpen = false
			}
		}, components.AlertDialogProps{Small: true, Media: trash, MediaDestructive: true})
}

func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		ui.Row(c).Gap(16).Children(func() {
			trigger(c, "إظهار الحوار", &rtlOpen, components.ButtonOutline)
			trigger(c, "إظهار الحوار (صغير)", &rtlSmOpen, components.ButtonOutline)
		})
		components.AlertDialog(c, &rtlOpen,
			"هل أنت متأكد تمامًا؟",
			"لا يمكن التراجع عن هذا الإجراء. سيؤدي هذا إلى حذف حسابك نهائيًا من خوادمنا.",
			func() { confirm(c, &rtlOpen, "إلغاء", "متابعة", components.ButtonDefault) })
		components.AlertDialogWith(c, &rtlSmOpen,
			"السماح للملحق بالاتصال؟",
			"هل تريد السماح لملحق USB بالاتصال بهذا الجهاز؟",
			func() {
				if components.Button(c, "عدم السماح", components.ButtonProps{Variant: components.ButtonOutline}).Grow(1).Clicked() {
					rtlSmOpen = false
				}
				if components.Button(c, "السماح", components.ButtonProps{}).Grow(1).Clicked() {
					rtlSmOpen = false
				}
			}, components.AlertDialogProps{Small: true, Media: bluetooth})
	})
}
