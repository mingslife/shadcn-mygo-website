package buttongroup

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("button-group/demo", Demo)
	registry.Add("button-group/orientation", Orientation)
	registry.Add("button-group/size", Size)
	registry.Add("button-group/nested", Nested)
	registry.Add("button-group/separator", Separator)
	registry.Add("button-group/split", Split)
	registry.Add("button-group/input", Input)
	registry.Add("button-group/input-group", InputGroup)
	registry.Add("button-group/dropdown", Dropdown)
	registry.Add("button-group/select", SelectDemo)
	registry.Add("button-group/popover", PopoverDemo)
	registry.Add("button-group/rtl", RTL)
	registry.Add("button/text", Text)
}
