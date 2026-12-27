package aielements

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	group "github.com/mingslife/shadcn-mygo/components/inputgroup"
)

// ModelSelectorDemo pairs the model and effort menus with a prompt field.
func ModelSelectorDemo() {
	text := ui.NewSignal("")
	model := ui.NewSignal("gpt-5")
	effort := ui.NewSignal("medium")
	modelOpen := ui.NewSignal(false)
	effortOpen := ui.NewSignal(false)
	send := func() {
		if strings.TrimSpace(text.Peek()) == "" {
			return
		}
		text.Set("")
	}
	ui.Column().Style(s.Width(previewWidth(512)), s.PaddingY(24)).Children(func() {
		composerGroup(group.Props{
			Textarea: true,
			BlockEnd: func() {
				components.Button("", components.ButtonProps{
					Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM, Icon: plusIcon, Title: "Attach",
				}).Style(s.Radius(999))
				ui.Box().Style(s.Grow(1), s.Height(1))
				modelMenu(model, modelOpen)
				effortMenu(effort, effortOpen)
				ui.Dynamic(func() {
					can := strings.TrimSpace(text.Get()) != ""
					components.Button("", components.ButtonProps{
						Size: components.ButtonSizeIconSM, Icon: arrowUpIcon, Title: "Send", Disabled: !can,
					}).Style(s.Radius(999)).OnClick(send)
				})
			},
		}, func() ui.Element {
			return composerTextarea(text, "Ask the agent to change your code...", "Prompt", 64, 12, send)
		})
	})
}
