package aielements

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

const messageReply = "Install Dialog, then open it from the gear button in `site-header.tsx`.\n\n```bash\nnpx shadcn@latest add dialog\n```\n\nWrap the button in a `DialogTrigger` and put the settings form in `DialogContent`. Focus moves into the dialog when it opens, and **Esc** closes it."

// MessagePattern is one user turn and one agent reply, each with its footer
// actions: copy, edit, feedback and retry.
func MessagePattern() {
	c := ui.Current()
	userCopied := ui.NewSignal(false)
	copied := ui.NewSignal(false)
	feedback := ui.NewSignal("")
	userText := "How do I add a settings dialog? It should open from the gear icon in the header."
	ui.Column().Style(s.Width(previewWidth(448)), s.Gap(32), s.PaddingY(24)).Children(func() {
		components.Message(components.MessageEnd, nil, func() {
			components.MessageContent(components.MessageEnd, func() {
				components.Bubble(components.BubbleProps{Align: components.BubbleEnd, Variant: components.BubbleMuted}, userText)
				components.MessageFooterWith(func() {
					ui.Dynamic(func() {
						if userCopied.Get() {
							actionButton("Copied", checkIcon, nil)
							return
						}
						actionButton("Copy", copyIcon, func() {
							c.WriteClipboard(userText)
							userCopied.Set(true)
							c.After(2*time.Second, func() { userCopied.Set(false) })
						})
					})
					actionButton("Edit", pencilIcon, nil)
				})
			}).Style(s.Gap(8))
		})
		components.Message(components.MessageStart, nil, func() {
			components.MessageContent(components.MessageStart, func() {
				markdown(messageReply)
				components.MessageFooterWith(func() {
					ui.Dynamic(func() {
						if copied.Get() {
							actionButton("Copied", checkIcon, nil)
							return
						}
						actionButton("Copy", copyIcon, func() {
							c.WriteClipboard(messageReply)
							copied.Set(true)
							c.After(2*time.Second, func() { copied.Set(false) })
						})
					})
					ui.Dynamic(func() {
						active := feedback.Get() == "like"
						icon := thumbUp
						if active {
							icon = thumbUpFilled
						}
						actionButton("Good response", icon, func() {
							if active {
								feedback.Set("")
							} else {
								feedback.Set("like")
							}
						})
					})
					ui.Dynamic(func() {
						active := feedback.Get() == "dislike"
						icon := thumbDown
						if active {
							icon = thumbDownFilled
						}
						actionButton("Bad response", icon, func() {
							if active {
								feedback.Set("")
							} else {
								feedback.Set("dislike")
							}
						})
					})
					actionButton("Retry", refreshIcon, nil)
				}).Style(s.PaddingX(0))
			}).Style(s.Gap(8))
		})
	})
}
