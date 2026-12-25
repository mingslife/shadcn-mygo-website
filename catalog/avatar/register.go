package avatar

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("avatar/demo", Demo)
	registry.Add("avatar/basic", Basic)
	registry.Add("avatar/badge", Badge)
	registry.Add("avatar/badge-icon", BadgeIcon)
	registry.Add("avatar/group", Group)
	registry.Add("avatar/group-count", GroupCount)
	registry.Add("avatar/group-count-icon", GroupCountIcon)
	registry.Add("avatar/sizes", Sizes)
	registry.Add("avatar/dropdown", Dropdown)
	registry.Add("avatar/rtl", RTL)
}
