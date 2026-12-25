package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	inputui "github.com/mingslife/shadcn-mygo/components/input"
	"github.com/mingslife/shadcn-mygo/components/inputgroup"
	"github.com/mingslife/shadcn-mygo/components/label"
	"github.com/mingslife/shadcn-mygo/theme"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

var infoIcon = svg(`<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>`)

// per-demo state
var (
	demoKey       = ui.NewSignal("")
	basicText     = ui.NewSignal("")
	username      = ui.NewSignal("")
	groupName     = ui.NewSignal("")
	groupEmail    = ui.NewSignal("")
	disabledEmail = ui.NewSignal("")
	invalidText   = ui.NewSignal("")
	picture       = ui.NewSignal("")
	inlineQuery   = ui.NewSignal("")
	firstName     = ui.NewSignal("")
	lastName      = ui.NewSignal("")
	requiredText  = ui.NewSignal("")
	webhook       = ui.NewSignal("")
	groupURL      = ui.NewSignal("")
	bgQuery       = ui.NewSignal("")
	formName      = ui.NewSignal("")
	formEmail     = ui.NewSignal("")
	formPhone     = ui.NewSignal("")
	formAddr      = ui.NewSignal("")
	formCountry   = ui.NewSignal("us")
	formMessage   = ui.NewSignal("")
	groupMessage  = ui.NewSignal("")
	rtlKey        = ui.NewSignal("")
	rtlLanguage   = ui.NewSignal("Arabic (العربية)")
)

func previewWidth(maxWidth float32) float32 {
	w := ui.Current().Size().Get().Width
	return min(maxWidth, max(1, w-40))
}

// Demo is the docs' hero: an API key field with label and description.
func Demo() {
	components.Field(components.FieldProps{
		Label:       "API Key",
		Description: "Your API key is encrypted and stored securely.",
	}, func() ui.Element {
		return inputui.Input(demoKey, inputui.Props{Placeholder: "sk-...", Password: true}).Style(s.Width(previewWidth(320)))
	}).Style(s.Width(previewWidth(320)))
}

func Basic() {
	inputui.Input(basicText, inputui.Props{Placeholder: "Enter text"}).Style(s.Width(previewWidth(320)))
}

func Field() {
	components.Field(components.FieldProps{
		Label:       "Username",
		Description: "Choose a unique username for your account.",
	}, func() ui.Element {
		return inputui.Input(username, inputui.Props{Placeholder: "Enter your username"}).Style(s.Width(previewWidth(320)))
	}).Style(s.Width(previewWidth(320)))
}

func FieldGroup() {
	ui.Column().Style(s.Width(previewWidth(320))).Children(func() {
		components.FieldGroup(func() {
			components.Field(components.FieldProps{Label: "Name"}, func() ui.Element {
				return inputui.Input(groupName, inputui.Props{Placeholder: "Jordan Lee"})
			})
			components.Field(components.FieldProps{
				Label:       "Email",
				Description: "We'll send updates to this address.",
			}, func() ui.Element {
				return inputui.Input(groupEmail, inputui.Props{Placeholder: "name@example.com"})
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				components.Button("Reset", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
					groupName.Set("")
					groupEmail.Set("")
					groupMessage.Set("")
				})
				components.Button("Submit", components.ButtonProps{}).OnClick(func() {
					groupMessage.Set("Form submitted.")
				})
			})
			ui.Dynamic(func() {
				if msg := groupMessage.Get(); msg != "" {
					components.FieldDescription(msg, false)
				}
			})
		})
	})
}

func Disabled() {
	components.Field(components.FieldProps{
		Label:       "Email",
		Description: "This field is currently disabled.",
		Disabled:    true,
	}, func() ui.Element {
		return inputui.Input(disabledEmail, inputui.Props{Placeholder: "Email", Disabled: true}).Style(s.Width(previewWidth(320)))
	}).Style(s.Width(previewWidth(320)))
}

func Invalid() {
	ui.Column().Style(s.Width(previewWidth(320)), s.Gap(8)).Children(func() {
		lbl := components.FieldLabel("Invalid Input", false).Style(s.TextColor(theme.TokensOf().Destructive))
		ctrl := inputui.Input(invalidText, inputui.Props{Placeholder: "Error", Invalid: true}).Style(s.Width(s.Fill))
		desc := components.FieldDescription("This field contains validation errors.", false)
		label.For(lbl, ctrl)
		ctrl.DescribedBy(desc)
	})
}

func File() {
	components.Field(components.FieldProps{
		Label:       "Picture",
		Description: "Select a picture to upload.",
	}, func() ui.Element {
		return inputui.Input(picture, inputui.Props{File: true}).Style(s.Width(previewWidth(320)))
	}).Style(s.Width(previewWidth(320)))
}

func Inline() {
	ui.Row().Style(s.Width(previewWidth(320)), s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		inputui.Input(inlineQuery, inputui.Props{Placeholder: "Search..."}).Style(s.Grow(1))
		components.Button("Search", components.ButtonProps{})
	})
}

func Grid() {
	ui.Row().Style(s.Width(previewWidth(384)), s.Gap(20)).Children(func() {
		ui.Column().Style(s.Grow(1)).Children(func() {
			components.Field(components.FieldProps{Label: "First Name"}, func() ui.Element {
				return inputui.Input(firstName, inputui.Props{Placeholder: "Jordan"})
			})
		})
		ui.Column().Style(s.Grow(1)).Children(func() {
			components.Field(components.FieldProps{Label: "Last Name"}, func() ui.Element {
				return inputui.Input(lastName, inputui.Props{Placeholder: "Lee"})
			})
		})
	})
}

func Required() {
	components.Field(components.FieldProps{
		Label:       "Required Field",
		Required:    true,
		Description: "This field must be filled out.",
	}, func() ui.Element {
		return inputui.Input(requiredText, inputui.Props{Placeholder: "This field is required"}).Style(s.Width(previewWidth(320)))
	}).Style(s.Width(previewWidth(320)))
}

func Badge() {
	ui.Column().Style(s.Width(previewWidth(320)), s.Gap(6)).Children(func() {
		var lbl ui.Element
		ui.Row().Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			lbl = components.FieldLabel("Webhook URL", false)
			ui.Row().Style(s.Grow(1), s.Justify(s.End)).Children(func() {
				components.Badge("Beta", components.BadgeProps{Variant: components.BadgeSecondary})
			})
		})
		ctrl := inputui.Input(webhook, inputui.Props{Placeholder: "https://api.example.com/webhook"})
		label.For(lbl, ctrl)
	})
}

func InputGroupDemo() {
	components.Field(components.FieldProps{Label: "Website URL"}, func() ui.Element {
		var control ui.Element
		inputgroup.InputGroup(groupURL, inputgroup.Props{
			Placeholder: "example.com",
			Start:       func() { inputgroup.Text("https://") },
			End:         func() { inputgroup.Icon(infoIcon) },
			Control:     &control,
		}).Style(s.Width(previewWidth(320)))
		return control
	}).Style(s.Width(previewWidth(320)))
}

func ButtonGroup() {
	components.Field(components.FieldProps{Label: "Search"}, func() ui.Element {
		items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
		var control ui.Element
		components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
			control = inputui.Input(bgQuery, inputui.Props{Placeholder: "Type to search..."}).Style(s.Grow(1)).Style(s.MinWidth(0))
			components.ButtonGroupStyleItem(control, 0, components.ButtonGroupHorizontal, items)
			components.ButtonGroupStyleItem(components.Button("Search", components.ButtonProps{Variant: components.ButtonOutline}), 1, components.ButtonGroupHorizontal, items)
		}).Style(s.Width(s.Fill))
		return control
	}).Style(s.Width(previewWidth(320)))
}

func Form() {
	ui.Column().Style(s.Width(previewWidth(384))).Children(func() {
		components.FieldGroup(func() {
			components.Field(components.FieldProps{Label: "Name"}, func() ui.Element {
				return inputui.Input(formName, inputui.Props{Placeholder: "Evil Rabbit"})
			})
			components.Field(components.FieldProps{
				Label:       "Email",
				Description: "We'll never share your email with anyone.",
			}, func() ui.Element {
				return inputui.Input(formEmail, inputui.Props{Placeholder: "john@example.com"})
			})
			ui.Row().Style(s.Gap(16)).Children(func() {
				ui.Column().Style(s.Grow(1)).Children(func() {
					components.Field(components.FieldProps{Label: "Phone"}, func() ui.Element {
						return inputui.Input(formPhone, inputui.Props{Placeholder: "+1 (555) 123-4567"})
					})
				})
				ui.Column().Style(s.Grow(1)).Children(func() {
					components.Field(components.FieldProps{Label: "Country"}, func() ui.Element {
						return components.Select(formCountry, components.SelectProps{
							Options: []string{"us", "uk", "ca"},
							Labels:  []string{"United States", "United Kingdom", "Canada"},
						})
					})
				})
			})
			components.Field(components.FieldProps{Label: "Address"}, func() ui.Element {
				return inputui.Input(formAddr, inputui.Props{Placeholder: "123 Main St"})
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				components.Button("Cancel", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
					formName.Set("")
					formEmail.Set("")
					formPhone.Set("")
					formAddr.Set("")
					formMessage.Set("")
					formCountry.Set("us")
				})
				components.Button("Submit", components.ButtonProps{}).OnClick(func() {
					if formName.Peek() == "" {
						formMessage.Set("Please enter your name.")
					} else {
						formMessage.Set("Form submitted.")
					}
				})
			})
			ui.Dynamic(func() {
				if msg := formMessage.Get(); msg != "" {
					components.FieldDescription(msg, false)
				}
			})
		})
	})
}

func RTL() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(rtlLanguage, components.SelectProps{
					Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
					Width:   144, Title: "Language",
				})
			})
		ui.Dynamic(func() {
			label, description, dir := "مفتاح API", "مفتاح API الخاص بك مشفر ومخزن بأمان.", components.DirectionRightToLeft
			switch rtlLanguage.Get() {
			case "English":
				label, description, dir = "API Key", "Your API key is encrypted and stored securely.", components.DirectionLeftToRight
			case "Hebrew (עברית)":
				label, description = "מפתח API", "מפתח ה-API שלך מוצפן ונשמר בצורה מאובטחת."
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Column().Style(s.Width(previewWidth(320))).Children(func() {
						components.Field(components.FieldProps{Label: label, Description: description}, func() ui.Element {
							return inputui.Input(rtlKey, inputui.Props{Placeholder: "sk-...", Password: true}).Style(s.Width(s.Fill))
						})
					})
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
