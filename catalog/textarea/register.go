package textarea

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("textarea/demo", Demo)
	registry.Add("textarea/field", Field)
	registry.Add("textarea/disabled", Disabled)
	registry.Add("textarea/invalid", Invalid)
	registry.Add("textarea/button", Button)
	registry.Add("textarea/rtl", RTL)
}
