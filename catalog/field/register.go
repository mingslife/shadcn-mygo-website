package field

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("field/demo", Demo)
	registry.Add("field/invalid", Invalid)
	registry.Add("field/input", Input)
	registry.Add("field/textarea", Textarea)
	registry.Add("field/select", Select)
	registry.Add("field/slider", Slider)
	registry.Add("field/fieldset", Fieldset)
	registry.Add("field/checkbox", Checkbox)
	registry.Add("field/radio", Radio)
	registry.Add("field/switch", Switch)
	registry.Add("field/choice-card", ChoiceCard)
	registry.Add("field/group", Group)
	registry.Add("field/rtl", RTL)
	registry.Add("field/responsive", Responsive)
}
