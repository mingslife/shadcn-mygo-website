package alert

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("alert/demo", Demo)
	registry.Add("alert/basic", Basic)
	registry.Add("alert/destructive", Destructive)
	registry.Add("alert/action", Action)
	registry.Add("alert/colors", Colors)
	registry.Add("alert/rtl", RTL)
}
