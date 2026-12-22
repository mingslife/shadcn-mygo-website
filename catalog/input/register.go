package input

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("input/demo", Demo)
	registry.Add("input/basic", Basic)
	registry.Add("input/field", Field)
	registry.Add("input/fieldgroup", FieldGroup)
	registry.Add("input/disabled", Disabled)
	registry.Add("input/invalid", Invalid)
	registry.Add("input/file", File)
	registry.Add("input/inline", Inline)
	registry.Add("input/grid", Grid)
	registry.Add("input/required", Required)
	registry.Add("input/badge", Badge)
	registry.Add("input/input-group", InputGroupDemo)
	registry.Add("input/button-group", ButtonGroup)
	registry.Add("input/form", Form)
	registry.Add("input/rtl", RTL)
}
