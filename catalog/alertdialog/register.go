package alertdialog

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("alert-dialog/demo", Demo)
	registry.Add("alert-dialog/basic", Basic)
	registry.Add("alert-dialog/small", Small)
	registry.Add("alert-dialog/media", Media)
	registry.Add("alert-dialog/small-media", SmallMedia)
	registry.Add("alert-dialog/destructive", Destructive)
	registry.Add("alert-dialog/rtl", RTL)
}
