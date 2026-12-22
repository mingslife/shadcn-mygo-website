package command

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("command/demo", Demo)
	registry.Add("command/basic", Basic)
	registry.Add("command/shortcuts", Shortcuts)
	registry.Add("command/groups", Groups)
	registry.Add("command/scrollable", Scrollable)
	registry.Add("command/rtl", RTL)
}
