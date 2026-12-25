package textarea

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

const messagePlaceholder = "Type your message here."

func previewWidth() float32 {
	w := ui.Current().Size().Get().Width
	return min(320, max(1, w-40))
}

func Demo() {
	root := ui.Column().Style(s.Width(previewWidth()))
	value := ui.NewSignal("")
	root.Children(func() {
		components.Textarea(value, components.TextareaProps{Placeholder: messagePlaceholder}).Style(s.Width(s.Fill))
	})
}

func Field() {
	root := ui.Column().Style(s.Width(previewWidth()), s.Gap(6))
	value := ui.NewSignal("")
	root.Children(func() {
		label := components.FieldLabel("Message", false)
		description := components.FieldDescription("Enter your message below.", false)
		control := components.Textarea(value, components.TextareaProps{Placeholder: messagePlaceholder}).Style(s.Width(s.Fill))
		components.LabelFor(label, control)
		control.DescribedBy(description)
	})
}

func Disabled() {
	root := ui.Column().Style(s.Width(previewWidth()), s.Gap(6))
	value := ui.NewSignal("")
	root.Children(func() {
		label := components.FieldLabel("Message", true)
		control := components.Textarea(value, components.TextareaProps{Placeholder: messagePlaceholder, Disabled: true}).Style(s.Width(s.Fill))
		components.LabelFor(label, control)
	})
}

func Invalid() {
	root := ui.Column().Style(s.Width(previewWidth()), s.Gap(6))
	value := ui.NewSignal("")
	root.Children(func() {
		label := components.FieldLabel("Message", false).Style(s.TextColor(theme.TokensOf().Destructive))
		control := components.Textarea(value, components.TextareaProps{Placeholder: messagePlaceholder, Invalid: true}).Style(s.Width(s.Fill))
		err := components.FieldDescription("Please enter a valid message.", false)
		components.LabelFor(label, control)
		control.ErrorMessage(err)
	})
}

func Button() {
	root := ui.Column().Style(s.Width(previewWidth()), s.Gap(8))
	value := ui.NewSignal("")
	root.Children(func() {
		components.Textarea(value, components.TextareaProps{Placeholder: messagePlaceholder}).Style(s.Width(s.Fill))
		components.Button("Send message", components.ButtonProps{}).Style(s.Width(s.Fill))
	})
}

func RTL() {
	language := ui.NewSignal("Arabic (العربية)")
	value := ui.NewSignal("")
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(language, components.SelectProps{
					Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
					Width:   144, Title: "Language",
				})
			})
		ui.Dynamic(func() {
			label, placeholder, description := "التعليقات", "تعليقاتك تساعدنا على التحسين...", "شاركنا أفكارك حول خدمتنا."
			dir := components.DirectionRightToLeft
			switch language.Get() {
			case "English":
				label, placeholder, description = "Feedback", "Your feedback helps us improve...", "Share your thoughts about our service."
				dir = components.DirectionLeftToRight
			case "Hebrew (עברית)":
				label, placeholder, description = "משוב", "המשוב שלך עוזר לנו להשתפר...", "שתף את מחשבותיך על השירות שלנו."
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					components.Field(components.FieldProps{Label: label, Description: description}, func() ui.Element {
						return components.Textarea(value, components.TextareaProps{Placeholder: placeholder, MinRows: 4}).Style(s.Width(s.Fill))
					}).Style(s.Width(previewWidth()))
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
