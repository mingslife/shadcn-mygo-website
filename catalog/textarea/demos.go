package textarea

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

const messagePlaceholder = "Type your message here."

func previewWidth(c *ui.Context) float32 {
	w, _ := c.Size()
	return min(320, max(1, w-40))
}

func Demo(c *ui.Context) {
	root := ui.Column(c).Width(previewWidth(c))
	value := ui.Local(root, "value", func() string { return "" })
	root.Children(func() {
		components.Textarea(c, value, components.TextareaProps{Placeholder: messagePlaceholder}).FillWidth()
	})
}

func Field(c *ui.Context) {
	root := ui.Column(c).Width(previewWidth(c)).Gap(6)
	value := ui.Local(root, "value", func() string { return "" })
	root.Children(func() {
		label := components.FieldLabel(c, "Message", false)
		description := components.FieldDescription(c, "Enter your message below.", false)
		control := components.Textarea(c, value, components.TextareaProps{Placeholder: messagePlaceholder}).FillWidth()
		components.LabelFor(label, control)
		control.DescribedBy(description)
	})
}

func Disabled(c *ui.Context) {
	root := ui.Column(c).Width(previewWidth(c)).Gap(6)
	value := ui.Local(root, "value", func() string { return "" })
	root.Children(func() {
		label := components.FieldLabel(c, "Message", true)
		control := components.Textarea(c, value, components.TextareaProps{Placeholder: messagePlaceholder, Disabled: true}).FillWidth()
		components.LabelFor(label, control)
	})
}

func Invalid(c *ui.Context) {
	root := ui.Column(c).Width(previewWidth(c)).Gap(6)
	value := ui.Local(root, "value", func() string { return "" })
	root.Children(func() {
		label := components.FieldLabel(c, "Message", false).TextColor(theme.TokensOf(c).Destructive)
		control := components.Textarea(c, value, components.TextareaProps{Placeholder: messagePlaceholder, Invalid: true}).FillWidth()
		err := components.FieldDescription(c, "Please enter a valid message.", false)
		components.LabelFor(label, control)
		control.Invalid(true).ErrorMessage(err)
	})
}

func Button(c *ui.Context) {
	root := ui.Column(c).Width(previewWidth(c)).Gap(8)
	value := ui.Local(root, "value", func() string { return "" })
	root.Children(func() {
		components.Textarea(c, value, components.TextareaProps{Placeholder: messagePlaceholder}).FillWidth()
		components.Button(c, "Send message", components.ButtonProps{}).FillWidth()
	})
}

func RTL(c *ui.Context) {
	root := ui.Column(c).Fill()
	state := ui.Local(root, "state", func() struct {
		Language string
		Value    string
	} {
		return struct{ Language, Value string }{Language: "Arabic (العربية)"}
	})
	root.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, &state.Language, components.SelectProps{
					Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
					Width:   144, Title: "Language",
				})
			})
		label, placeholder, description := "التعليقات", "تعليقاتك تساعدنا على التحسين...", "شاركنا أفكارك حول خدمتنا."
		dir := components.DirectionRightToLeft
		switch state.Language {
		case "English":
			label, placeholder, description = "Feedback", "Your feedback helps us improve...", "Share your thoughts about our service."
			dir = components.DirectionLeftToRight
		case "Hebrew (עברית)":
			label, placeholder, description = "משוב", "המשוב שלך עוזר לנו להשתפר...", "שתף את מחשבותיך על השירות שלנו."
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Children(func() {
				components.Field(c, components.FieldProps{Label: label, Description: description}, func() ui.Element {
					return components.Textarea(c, &state.Value, components.TextareaProps{Placeholder: placeholder, MinRows: 4}).FillWidth()
				}).Width(previewWidth(c))
			})
		}).FillWidth().Grow(1)
	})
}
