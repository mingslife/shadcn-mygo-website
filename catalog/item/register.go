package item

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("item/demo", Demo)
	registry.Add("item/variant", Variant)
	registry.Add("item/size", Size)
	registry.Add("item/icon", Icon)
	registry.Add("item/avatar", Avatar)
	registry.Add("item/image", Image)
	registry.Add("item/group", Group)
	registry.Add("item/header", Header)
	registry.Add("item/link", Link)
	registry.Add("item/dropdown", Dropdown)
	registry.Add("item/rtl", RTL)
}
