package sheet

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("sheet/demo", Demo)
	registry.Add("sheet/side", Side)
	registry.Add("sheet/no-close-button", NoCloseButton)
	registry.Add("sheet/rtl", RTL)
	registry.Add("sheet/left", Left)
}
