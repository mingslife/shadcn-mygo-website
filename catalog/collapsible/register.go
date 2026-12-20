package collapsible

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("collapsible/demo", Demo)
	registry.Add("collapsible/basic", Basic)
	registry.Add("collapsible/settings", Settings)
	registry.Add("collapsible/file-tree", FileTree)
	registry.Add("collapsible/rtl", RTL)
}
