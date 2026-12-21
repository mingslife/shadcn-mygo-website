package empty

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("empty/demo", Demo)
	registry.Add("empty/outline", Outline)
	registry.Add("empty/background", Background)
	registry.Add("empty/avatar", Avatar)
	registry.Add("empty/avatar-group", AvatarGroup)
	registry.Add("empty/input-group", InputGroup)
	registry.Add("empty/rtl", RTL)
}
