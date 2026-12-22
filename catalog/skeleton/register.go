package skeleton

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("skeleton/demo", Demo)
	registry.Add("skeleton/avatar", Avatar)
	registry.Add("skeleton/card", Card)
	registry.Add("skeleton/text", Text)
	registry.Add("skeleton/form", Form)
	registry.Add("skeleton/table", Table)
	registry.Add("skeleton/rtl", RTL)
}
