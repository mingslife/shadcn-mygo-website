package radiogroup

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("radio-group/demo", Demo)
	registry.Add("radio-group/description", Description)
	registry.Add("radio-group/choice-card", ChoiceCard)
	registry.Add("radio-group/fieldset", Fieldset)
	registry.Add("radio-group/disabled", Disabled)
	registry.Add("radio-group/invalid", Invalid)
	registry.Add("radio-group/rtl", RTL)
}
