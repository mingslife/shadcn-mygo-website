package sidebar

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("sidebar/demo", Demo)
	registry.Add("sidebar/rtl", RTL)
}
