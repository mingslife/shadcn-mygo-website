package attachment

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Image() {
	urls := [...]string{
		"https://images.unsplash.com/photo-1497366754035-f200968a6e72?w=900&auto=format&fit=crop&q=80",
		"https://images.unsplash.com/photo-1497215728101-856f4ea42174?w=900&auto=format&fit=crop&q=80",
		"https://images.unsplash.com/photo-1497366811353-6870744d04b2?w=900&auto=format&fit=crop&q=80",
	}
	ui.Column().Style(s.Width(384)).Children(func() {
		components.AttachmentGroup(groupScroll, func() {
			for i, p := range photos {
				url := urls[i]
				components.Attachment(components.AttachmentProps{
					Title: p.name, Description: p.meta, Image: p.img, Vertical: true,
					Removable: true, OnClick: func() { ui.Current().OpenURL(url) },
				})
			}
		})
	})
}
