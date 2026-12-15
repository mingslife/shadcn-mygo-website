package attachment

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var image = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2" ry="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21"/></svg>`))

var removed = map[string]bool{}

// Demo is a row of file cards in their states.
func Demo(c *ui.Context) {
	ui.Column(c).Width(560).Children(func() {
		components.AttachmentGroup(c, func() {
			if !removed["report"] {
				if _, x := components.Attachment(c, components.AttachmentProps{
					Title: "report.pdf", Description: "2.4 MB · PDF", Removable: true,
				}); x {
					removed["report"] = true
				}
			}
			components.Attachment(c, components.AttachmentProps{
				Title: "photo.png", Description: "Uploading…", Icon: image,
				State: components.AttachmentUploading,
			})
			components.Attachment(c, components.AttachmentProps{
				Title: "data.csv", Description: "Upload failed", State: components.AttachmentError,
			})
		})
	})
}

// Small draws the compact cards.
func Small(c *ui.Context) {
	components.AttachmentGroup(c, func() {
		components.Attachment(c, components.AttachmentProps{Title: "notes.txt", Description: "1 KB", Small: true})
		components.Attachment(c, components.AttachmentProps{Title: "logo.svg", Description: "8 KB", Icon: image, Small: true})
	})
}
