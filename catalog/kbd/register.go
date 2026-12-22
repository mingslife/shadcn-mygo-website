package kbd

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("kbd/demo", Demo)
	registry.Add("kbd/group", Group)
	registry.Add("kbd/button", Button)
	registry.Add("kbd/tooltip", Tooltip)
	registry.Add("kbd/input-group", InputGroup)
	registry.Add("kbd/rtl", RTL)
}
