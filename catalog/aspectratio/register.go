package aspectratio

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("aspect-ratio/demo", Demo)
	registry.Add("aspect-ratio/square", Square)
	registry.Add("aspect-ratio/portrait", Portrait)
	registry.Add("aspect-ratio/rtl", RTL)
}
