package buttongroup

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("button-group/demo", Demo)
	registry.Add("button-group/orientation", Orientation)
	registry.Add("button-group/size", Size)
	registry.Add("button-group/nested", Nested)
	registry.Add("button-group/separator", Separator)
	registry.Add("button-group/split", Split)
	registry.Add("button/text", Text)
}
