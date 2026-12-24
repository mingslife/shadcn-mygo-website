package attachment

import (
	_ "embed"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	fileCode = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 12.5 8 15l2 2.5"/><path d="m14 12.5 2 2.5-2 2.5"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7z"/></svg>`))
	clock    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>`))
	fileWarn = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M12 9v4"/><path d="M12 17h.01"/></svg>`))
	check    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	retry    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/></svg>`))
	copyIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>`))
	search   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M4.268 21a2 2 0 0 0 1.727 1H18a2 2 0 0 0 2-2V7l-5-5H6a2 2 0 0 0-2 2v3"/><path d="m9 18-1.5-1.5"/><circle cx="5" cy="14" r="3"/></svg>`))
	table    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3v18"/><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M3 9h18"/><path d="M3 15h18"/></svg>`))
)

// The docs' Unsplash thumbnails, embedded so the WASM demo needs no network.
//
//go:embed photos/workspace.jpg
var workspaceJPG []byte

//go:embed photos/desk.jpg
var deskJPG []byte

//go:embed photos/office.jpg
var officeJPG []byte

// groupScroll keeps the photo row's scroll place across frames.
var groupScroll = ui.NewScrollState()

type photo struct {
	name, meta string
	url        string
	img        ui.ImageSource
}

var photos = []photo{
	{
		name: "workspace.png", meta: "PNG · 820 KB",
		url: "https://images.unsplash.com/photo-1497366754035-f200968a6e72?w=900&auto=format&fit=crop&q=80",
	},
	{
		name: "desk-reference.jpg", meta: "JPG · 1.1 MB",
		url: "https://images.unsplash.com/photo-1497215728101-856f4ea42174?w=900&auto=format&fit=crop&q=80",
	},
	{
		name: "office-reference.jpg", meta: "JPG · 940 KB",
		url: "https://images.unsplash.com/photo-1497366811353-6870744d04b2?w=900&auto=format&fit=crop&q=80",
	},
}

func init() {
	for i, data := range [][]byte{workspaceJPG, deskJPG, officeJPG} {
		bmp, err := ui.DecodeBitmap(data)
		if err != nil {
			panic(err)
		}
		photos[i].img = bmp
	}
}

// Photos reuses the embedded Unsplash thumbnails in other catalog examples.
func Photos() [3]ui.ImageSource {
	return [3]ui.ImageSource{photos[0].img, photos[1].img, photos[2].img}
}

func photoCards(withActions bool) {
	components.AttachmentGroup(groupScroll, func() {
		for _, p := range photos {
			props := components.AttachmentProps{
				Title: p.name, Description: p.meta, Image: p.img, Vertical: true,
			}
			if withActions {
				props.Removable = true
				url := p.url
				props.OnClick = func() { ui.Current().OpenURL(url) }
			}
			// As the docs: the × press is reported but left to the caller,
			// so the demo keeps every card in place.
			components.Attachment(props)
		}
	})
}

// Demo is the docs hero: the photo row above an uploading and a settled card.
func Demo() {
	ui.Column().Style(s.Width(384), s.Gap(12)).Children(func() {
		photoCards(false)
		components.Attachment(components.AttachmentProps{
			Title: "sales-dashboard.pdf", Description: "Uploading · 64%",
			State: components.AttachmentUploading, Removable: true,
		})
		components.Attachment(components.AttachmentProps{
			Title: "message-renderer.tsx", Description: "TypeScript · 12 KB",
			Icon: fileCode, Removable: true,
		})
	})
}

func Image() {
	ui.Column().Style(s.Width(384)).Children(func() { photoCards(true) })
}

func States() {
	ui.Column().Style(s.Width(384), s.Gap(8)).Children(func() {
		components.Attachment(components.AttachmentProps{
			Title: "selected-file.pdf", Description: "Ready to upload",
			Icon: clock, State: components.AttachmentIdle, Removable: true,
		})
		components.Attachment(components.AttachmentProps{
			Title: "design-system.zip", Description: "Uploading · 64%",
			State: components.AttachmentUploading, Removable: true,
		})
		components.Attachment(components.AttachmentProps{
			Title: "market-research.pdf", Description: "Processing document",
			State: components.AttachmentProcessing, Removable: true,
		})
		components.Attachment(components.AttachmentProps{
			Title: "financial-model.xlsx", Description: "Upload failed. Try again.",
			Icon: fileWarn, State: components.AttachmentError, Removable: true,
			Actions: func() { components.AttachmentAction(retry, "Retry upload") },
		})
		components.Attachment(components.AttachmentProps{
			Title: "uploaded-report.pdf", Description: "Uploaded · 1.8 MB",
			Icon: check, Removable: true,
		})
	})
}

func Sizes() {
	ui.Column().Style(s.Width(384), s.Gap(12)).Children(func() {
		components.Attachment(components.AttachmentProps{
			Title: "Default attachment", Description: "PDF · 2.4 MB",
		})
		components.Attachment(components.AttachmentProps{
			Title: "Small attachment", Description: "PDF · 2.4 MB", Size: components.AttachmentSizeSM,
		})
		components.Attachment(components.AttachmentProps{
			Title: "Extra small attachment", Size: components.AttachmentSizeXS,
		})
	})
}

func GroupDemo() {
	ui.Column().Style(s.Width(384)).Children(func() {
		components.AttachmentGroup(groupScroll, func() {
			// The docs give each card w-64 (256).
			card := func(p components.AttachmentProps) {
				components.Attachment(p).Style(s.Width(256))
			}
			card(components.AttachmentProps{
				Title: "briefing-notes.pdf", Description: "PDF · 1.4 MB", Removable: true,
			})
			card(components.AttachmentProps{
				Title: "workspace.png", Description: "PNG · 820 KB", Image: photos[0].img, Removable: true,
			})
			card(components.AttachmentProps{
				Title: "customers.csv", Description: "CSV · 18 KB", Icon: table, Removable: true,
			})
			card(components.AttachmentProps{
				Title: "renderer.tsx", Description: "TSX · 12 KB", Icon: fileCode, Removable: true,
			})
		})
	})
}

var previewOpen = ui.NewSignal(false)

// Trigger makes the whole card open the preview dialog; the actions stay
// clickable above it.
func Trigger() {
	ui.Column().Style(s.Width(384)).Children(func() {
		e := components.Attachment(components.AttachmentProps{
			Title: "research-summary.pdf", Description: "Open preview dialog",
			Icon: search, Removable: true,
			Actions: func() { components.AttachmentAction(copyIcon, "Copy link") },
		})
		e.OnClick(func() { previewOpen.Set(true) })
		e.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEnter && k.Mods == 0 {
				previewOpen.Set(true)
				return true
			}
			return false
		})
		components.Dialog(previewOpen, components.DialogProps{Title: "research-summary.pdf", Width: 448}, func() {
			components.DialogHeader("research-summary.pdf",
				"The attachment trigger fills the card and opens the dialog, while the actions stay independently clickable above it.")
		})
	})
}
