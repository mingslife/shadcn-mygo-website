package button

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("button/demo", Demo)
	registry.Add("button/default", Default)
	registry.Add("button/outline", Outline)
	registry.Add("button/secondary", Secondary)
	registry.Add("button/ghost", Ghost)
	registry.Add("button/destructive", Destructive)
	registry.Add("button/link", Link)
	registry.Add("button/size", Size)
	registry.Add("button/icon", Icon)
	registry.Add("button/with-icon", WithIcon)
	registry.Add("button/rounded", Rounded)
	registry.Add("button/disabled", Disabled)
	registry.Add("button/spinner", Spinner)
	registry.Add("button/render", Render)
	registry.Add("button/rtl", RTL)
}
