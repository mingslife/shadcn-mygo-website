package input

import (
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
	demoKey               string
	basicText             string
	username              string
	groupName, groupEmail string
	disabledEmail         string
	invalidText           string
	picture               string
	inlineQuery           string
	firstName, lastName   string
	requiredText          string
	webhook               string
	groupURL              string
	bgQuery               string
	formName, formEmail   string
	formPhone, formAddr   string
	formCountry           = "us"
	formMessage           string
	groupMessage          string
	rtlKey                string
	rtlLanguage           = "Arabic (العربية)"
)

func previewWidth(c *ui.Context, maxWidth float32) float32 {
	w, _ := c.Size()
	return min(maxWidth, max(1, w-40))
}

// Demo is the docs' hero: an API key field with label and description.
func Demo(c *ui.Context) {
	components.Field(c, components.FieldProps{
		Label:       "API Key",
		Description: "Your API key is encrypted and stored securely.",
	}, func() ui.Element {
		return inputui.Input(c, &demoKey, inputui.Props{Placeholder: "sk-...", Password: true}).Width(previewWidth(c, 320))
	}).Width(previewWidth(c, 320))
}

func Basic(c *ui.Context) {
	inputui.Input(c, &basicText, inputui.Props{Placeholder: "Enter text"}).Width(previewWidth(c, 320))
}

func Field(c *ui.Context) {
	components.Field(c, components.FieldProps{
		Label:       "Username",
		Description: "Choose a unique username for your account.",
	}, func() ui.Element {
		return inputui.Input(c, &username, inputui.Props{Placeholder: "Enter your username"}).Width(previewWidth(c, 320))
	}).Width(previewWidth(c, 320))
}

func FieldGroup(c *ui.Context) {
	ui.Column(c).Width(previewWidth(c, 320)).Children(func() {
		components.FieldGroup(c, func() {
			components.Field(c, components.FieldProps{Label: "Name"}, func() ui.Element {
				return inputui.Input(c, &groupName, inputui.Props{Placeholder: "Jordan Lee"})
			})
			components.Field(c, components.FieldProps{
				Label:       "Email",
				Description: "We'll send updates to this address.",
			}, func() ui.Element {
				return inputui.Input(c, &groupEmail, inputui.Props{Placeholder: "name@example.com"})
			})
			ui.Row(c).Gap(8).Children(func() {
				components.Button(c, "Reset", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
					groupName, groupEmail, groupMessage = "", "", ""
				})
				components.Button(c, "Submit", components.ButtonProps{}).OnClick(func() {
					groupMessage = "Form submitted."
				})
			})
			if groupMessage != "" {
				components.FieldDescription(c, groupMessage, false)
			}
		})
	})
}

func Disabled(c *ui.Context) {
	components.Field(c, components.FieldProps{
		Label:       "Email",
		Description: "This field is currently disabled.",
		Disabled:    true,
	}, func() ui.Element {
		return inputui.Input(c, &disabledEmail, inputui.Props{Placeholder: "Email", Disabled: true}).Width(previewWidth(c, 320))
	}).Width(previewWidth(c, 320))
}

func Invalid(c *ui.Context) {
	components.Field(c, components.FieldProps{
		Label: "Invalid Input",
		Error: "This field contains validation errors.",
	}, func() ui.Element {
		return inputui.Input(c, &invalidText, inputui.Props{Placeholder: "Error", Invalid: true}).Width(previewWidth(c, 320))
	}).Width(previewWidth(c, 320))
}

func File(c *ui.Context) {
	components.Field(c, components.FieldProps{
		Label:       "Picture",
		Description: "Select a picture to upload.",
	}, func() ui.Element {
		return inputui.Input(c, &picture, inputui.Props{File: true}).Width(previewWidth(c, 320))
	}).Width(previewWidth(c, 320))
}

func Inline(c *ui.Context) {
	ui.Row(c).Width(previewWidth(c, 320)).Gap(8).Center().Children(func() {
		inputui.Input(c, &inlineQuery, inputui.Props{Placeholder: "Search..."}).Grow(1)
		components.Button(c, "Search", components.ButtonProps{})
	})
}

func Grid(c *ui.Context) {
	ui.Row(c).Width(previewWidth(c, 384)).Gap(16).Children(func() {
		ui.Column(c).Grow(1).Children(func() {
			components.Field(c, components.FieldProps{Label: "First Name"}, func() ui.Element {
				return inputui.Input(c, &firstName, inputui.Props{Placeholder: "Jordan"})
			})
		})
		ui.Column(c).Grow(1).Children(func() {
			components.Field(c, components.FieldProps{Label: "Last Name"}, func() ui.Element {
				return inputui.Input(c, &lastName, inputui.Props{Placeholder: "Lee"})
			})
		})
	})
}

func Required(c *ui.Context) {
	components.Field(c, components.FieldProps{
		Label:       "Required Field",
		Required:    true,
		Description: "This field must be filled out.",
	}, func() ui.Element {
		return inputui.Input(c, &requiredText, inputui.Props{Placeholder: "This field is required"}).Width(previewWidth(c, 320))
	}).Width(previewWidth(c, 320))
}

func Badge(c *ui.Context) {
	ui.Column(c).Width(previewWidth(c, 320)).Gap(6).Children(func() {
		var lbl ui.Element
		ui.Row(c).Center().Children(func() {
			lbl = components.FieldLabel(c, "Webhook URL", false)
			ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
				components.Badge(c, "Beta", components.BadgeProps{Variant: components.BadgeSecondary})
			})
		})
		ctrl := inputui.Input(c, &webhook, inputui.Props{Placeholder: "https://api.example.com/webhook"})
		label.For(lbl, ctrl)
	})
}

func InputGroupDemo(c *ui.Context) {
	components.Field(c, components.FieldProps{Label: "Website URL"}, func() ui.Element {
		var control ui.Element
		inputgroup.InputGroup(c, &groupURL, inputgroup.Props{
			Placeholder: "example.com",
			Start:       func() { inputgroup.Text(c, "https://") },
			End:         func() { inputgroup.Icon(c, infoIcon) },
			Control:     &control,
		}).Width(previewWidth(c, 320))
		return control
	}).Width(previewWidth(c, 320))
}

func ButtonGroup(c *ui.Context) {
	components.Field(c, components.FieldProps{Label: "Search"}, func() ui.Element {
		items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
		var control ui.Element
		components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
			control = inputui.Input(c, &bgQuery, inputui.Props{Placeholder: "Type to search..."}).Grow(1).MinWidth(0)
			components.ButtonGroupStyleItem(c, control, 0, components.ButtonGroupHorizontal, items)
			components.ButtonGroupStyleItem(c, components.Button(c, "Search", components.ButtonProps{Variant: components.ButtonOutline}), 1, components.ButtonGroupHorizontal, items)
		}).FillWidth()
		return control
	}).Width(previewWidth(c, 320))
}

func Form(c *ui.Context) {
	ui.Column(c).Width(previewWidth(c, 384)).Children(func() {
		components.FieldGroup(c, func() {
			components.Field(c, components.FieldProps{Label: "Name", Required: true}, func() ui.Element {
				return inputui.Input(c, &formName, inputui.Props{Placeholder: "Evil Rabbit"})
			})
			components.Field(c, components.FieldProps{
				Label:       "Email",
				Description: "We'll never share your email with anyone.",
			}, func() ui.Element {
				return inputui.Input(c, &formEmail, inputui.Props{Placeholder: "john@example.com"})
			})
			ui.Row(c).Gap(16).Children(func() {
				ui.Column(c).Grow(1).Children(func() {
					components.Field(c, components.FieldProps{Label: "Phone"}, func() ui.Element {
						return inputui.Input(c, &formPhone, inputui.Props{Placeholder: "+1 (555) 123-4567"})
					})
				})
				ui.Column(c).Grow(1).Children(func() {
					components.Field(c, components.FieldProps{Label: "Country"}, func() ui.Element {
						return components.Select(c, &formCountry, components.SelectProps{
							Options: []string{"us", "uk", "ca"},
							Labels:  []string{"United States", "United Kingdom", "Canada"},
						})
					})
				})
			})
			components.Field(c, components.FieldProps{Label: "Address"}, func() ui.Element {
				return inputui.Input(c, &formAddr, inputui.Props{Placeholder: "123 Main St"})
			})
			ui.Row(c).Gap(8).Children(func() {
				components.Button(c, "Cancel", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
					formName, formEmail, formPhone, formAddr, formMessage = "", "", "", "", ""
					formCountry = "us"
				})
				components.Button(c, "Submit", components.ButtonProps{}).OnClick(func() {
					if formName == "" {
						formMessage = "Please enter your name."
					} else {
						formMessage = "Form submitted."
					}
				})
			})
			if formMessage != "" {
				components.FieldDescription(c, formMessage, false)
			}
		})
	})
}

func RTL(c *ui.Context) {
	ui.Column(c).Fill().Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, &rtlLanguage, components.SelectProps{
					Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"},
					Width:   144, Title: "Language",
				})
			})
		label, description, dir := "مفتاح API", "مفتاح API الخاص بك مشفر ومخزن بأمان.", components.DirectionRightToLeft
		switch rtlLanguage {
		case "English":
			label, description, dir = "API Key", "Your API key is encrypted and stored securely.", components.DirectionLeftToRight
		case "Hebrew (עברית)":
			label, description = "מפתח API", "מפתח ה-API שלך מוצפן ונשמר בצורה מאובטחת."
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Children(func() {
				ui.Column(c).Width(previewWidth(c, 320)).Children(func() {
					components.Field(c, components.FieldProps{Label: label, Description: description}, func() ui.Element {
						return inputui.Input(c, &rtlKey, inputui.Props{Placeholder: "sk-...", Password: true}).FillWidth()
					})
				})
			})
		}).FillWidth().Grow(1)
	})
}
