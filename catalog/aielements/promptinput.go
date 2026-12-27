package aielements

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	group "github.com/mingslife/shadcn-mygo/components/inputgroup"
)

var sampleFiles = []string{"design-system.png", "api-notes.md", "sales-dashboard.pdf"}

// PromptInputDemo composes attachments, the model and effort menus, and the
// send button inside one field.
func PromptInputDemo() {
	text := ui.NewSignal("")
	model := ui.NewSignal("gpt-5")
	effort := ui.NewSignal("medium")
	modelOpen := ui.NewSignal(false)
	effortOpen := ui.NewSignal(false)
	files := ui.NewSignalFunc([]string(nil), nil)
	added := 0
	removeFile := func(name string) {
		cur := files.Peek()
		next := make([]string, 0, len(cur))
		for _, f := range cur {
			if f != name {
				next = append(next, f)
			}
		}
		files.Set(next)
	}
	attach := func() {
		cur := files.Peek()
		if len(cur) >= 2 {
			return
		}
		name := sampleFiles[added%len(sampleFiles)]
		added++
		files.Set(append(append([]string(nil), cur...), name))
	}
	send := func() {
		if strings.TrimSpace(text.Peek()) == "" {
			return
		}
		text.Set("")
		files.Set(nil)
	}
	ui.Column().Style(s.Width(previewWidth(512)), s.PaddingY(24)).Children(func() {
		ui.Dynamic(func() {
			list := files.Get()
			props := group.Props{Textarea: true}
			if len(list) > 0 {
				props.BlockStart = func() {
					for _, name := range list {
						name := name
						components.Attachment(components.AttachmentProps{
							Title: name, Icon: fileTextIcon, Size: components.AttachmentSizeSM,
							Removable: true, OnRemove: func() { removeFile(name) },
						})
					}
				}
			}
			props.BlockEnd = func() {
				components.Button("", components.ButtonProps{
					Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM, Icon: plusIcon, Title: "Attach files",
				}).Style(s.Radius(999)).OnClick(attach)
				ui.Box().Style(s.Grow(1), s.Height(1))
				modelMenu(model, modelOpen)
				effortMenu(effort, effortOpen)
				ui.Dynamic(func() {
					can := strings.TrimSpace(text.Get()) != ""
					components.Button("", components.ButtonProps{
						Size: components.ButtonSizeIconSM, Icon: arrowUpIcon, Title: "Send", Disabled: !can,
					}).Style(s.Radius(999)).OnClick(send)
				})
			}
			composerGroup(props, func() ui.Element {
				return composerTextarea(text, "Ask the agent to change your code...", "Prompt", 64, 12, send)
			})
		})
	})
}
