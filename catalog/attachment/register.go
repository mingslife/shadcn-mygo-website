package attachment

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("attachment/demo", Demo)
	registry.Add("attachment/image", Image)
	registry.Add("attachment/states", States)
	registry.Add("attachment/sizes", Sizes)
	registry.Add("attachment/group", GroupDemo)
	registry.Add("attachment/trigger", Trigger)
}
