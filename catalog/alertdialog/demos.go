package alertdialog

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	demoOpen        = ui.NewSignal(false)
	basicOpen       = ui.NewSignal(false)
	smallOpen       = ui.NewSignal(false)
	mediaOpen       = ui.NewSignal(false)
	smallMediaOpen  = ui.NewSignal(false)
	destructiveOpen = ui.NewSignal(false)
	rtlOpen         = ui.NewSignal(false)
	rtlSmOpen       = ui.NewSignal(false)
)

var circleFadingPlus = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2a10 10 0 0 1 7.38 16.75"/><path d="M12 8v8"/><path d="M8 12h8"/><path d="M2.5 8.875a10 10 0 0 0-.5 3"/><path d="M2.83 16a10 10 0 0 0 2.43 3.4"/><path d="M4.636 5.235a10 10 0 0 1 .891-.857"/><path d="M8.644 21.42a10 10 0 0 0 7.631-.38"/></svg>`))

var bluetooth = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 7 10 10-5 5V2l5 5L7 17"/></svg>`))

var trash = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/><line x1="10" x2="10" y1="11" y2="17"/><line x1="14" x2="14" y1="11" y2="17"/></svg>`))

// trigger draws the outline button that opens open.
func trigger(label string, open *ui.Signal[bool], variant components.ButtonVariant) {
	components.Button(label, components.ButtonProps{Variant: variant}).OnClick(func() {
		open.Set(true)
	})
}

// confirm builds the Cancel/Continue pair; both close the dialog.
func confirm(open *ui.Signal[bool], cancel, action string, actionVariant components.ButtonVariant) {
	components.Button(cancel, components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
		open.Set(false)
	})
	components.Button(action, components.ButtonProps{Variant: actionVariant}).OnClick(func() {
		open.Set(false)
	})
}

func Demo() {
	trigger("Show Dialog", demoOpen, components.ButtonOutline)
	components.AlertDialog(demoOpen,
		"Are you absolutely sure?",
		"This action cannot be undone. This will permanently delete your account from our servers.",
		func() { confirm(demoOpen, "Cancel", "Continue", components.ButtonDefault) })
}

func Basic() {
	trigger("Show Dialog", basicOpen, components.ButtonOutline)
	components.AlertDialog(basicOpen,
		"Are you absolutely sure?",
		"This action cannot be undone. This will permanently delete your account and remove your data from our servers.",
		func() { confirm(basicOpen, "Cancel", "Continue", components.ButtonDefault) })
}

// Small centers the header; Grow(1) splits the footer into two equal buttons.
func Small() {
	trigger("Show Dialog", smallOpen, components.ButtonOutline)
	components.AlertDialogWith(smallOpen,
		"Allow accessory to connect?",
		"Do you want to allow the USB accessory to connect to this device?",
		func() {
			components.Button("Don't allow", components.ButtonProps{Variant: components.ButtonOutline}).Style(s.Grow(1)).OnClick(func() {
				smallOpen.Set(false)
			})
			components.Button("Allow", components.ButtonProps{}).Style(s.Grow(1)).OnClick(func() {
				smallOpen.Set(false)
			})
		}, components.AlertDialogProps{Small: true})
}

func Media() {
	trigger("Share Project", mediaOpen, components.ButtonOutline)
	components.AlertDialogWith(mediaOpen,
		"Share this project?",
		"Anyone with the link will be able to view and edit this project.",
		func() { confirm(mediaOpen, "Cancel", "Share", components.ButtonDefault) },
		components.AlertDialogProps{Media: circleFadingPlus})
}

func SmallMedia() {
	trigger("Show Dialog", smallMediaOpen, components.ButtonOutline)
	components.AlertDialogWith(smallMediaOpen,
		"Allow accessory to connect?",
		"Do you want to allow the USB accessory to connect to this device?",
		func() {
			components.Button("Don't allow", components.ButtonProps{Variant: components.ButtonOutline}).Style(s.Grow(1)).OnClick(func() {
				smallMediaOpen.Set(false)
			})
			components.Button("Allow", components.ButtonProps{}).Style(s.Grow(1)).OnClick(func() {
				smallMediaOpen.Set(false)
			})
		}, components.AlertDialogProps{Small: true, Media: bluetooth})
}

// destructiveDescription is the docs' description with its Settings link:
// muted like the paragraph, underlined at rest and foreground on hover.
func destructiveDescription() {
	muted := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })
	foreground := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
	ui.Text("This will permanently delete this chat conversation. View ")
	ui.Link("Settings", "").Style(
		s.TextColor(muted), s.Underline(true), s.UnderlineOffset(3),
		s.Hover(s.TextColor(foreground)),
	)
	ui.Text(" delete any memories saved during this chat.")
}

func Destructive() {
	trigger("Delete Chat", destructiveOpen, components.ButtonDestructive)
	components.AlertDialogWith(destructiveOpen,
		"Delete chat?",
		"This will permanently delete this chat conversation. View Settings delete any memories saved during this chat.",
		func() {
			components.Button("Cancel", components.ButtonProps{Variant: components.ButtonOutline}).Style(s.Grow(1)).OnClick(func() {
				destructiveOpen.Set(false)
			})
			components.Button("Delete", components.ButtonProps{Variant: components.ButtonDestructive}).Style(s.Grow(1)).OnClick(func() {
				destructiveOpen.Set(false)
			})
		}, components.AlertDialogProps{Small: true, Media: trash, MediaDestructive: true, DescriptionContent: destructiveDescription})
}

func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			trigger("إظهار الحوار", rtlOpen, components.ButtonOutline)
			trigger("إظهار الحوار (صغير)", rtlSmOpen, components.ButtonOutline)
		})
		components.AlertDialog(rtlOpen,
			"هل أنت متأكد تمامًا؟",
			"لا يمكن التراجع عن هذا الإجراء. سيؤدي هذا إلى حذف حسابك نهائيًا من خوادمنا.",
			func() { confirm(rtlOpen, "إلغاء", "متابعة", components.ButtonDefault) })
		components.AlertDialogWith(rtlSmOpen,
			"السماح للملحق بالاتصال؟",
			"هل تريد السماح لملحق USB بالاتصال بهذا الجهاز؟",
			func() {
				components.Button("عدم السماح", components.ButtonProps{Variant: components.ButtonOutline}).Style(s.Grow(1)).OnClick(func() {
					rtlSmOpen.Set(false)
				})
				components.Button("السماح", components.ButtonProps{}).Style(s.Grow(1)).OnClick(func() {
					rtlSmOpen.Set(false)
				})
			}, components.AlertDialogProps{Small: true, Media: bluetooth})
	})
}
