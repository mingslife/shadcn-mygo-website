package switchui

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("switch/demo", Demo)
	registry.Add("switch/small", Small)
}
