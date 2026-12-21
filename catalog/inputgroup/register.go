package inputgroup

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("input-group/demo", Demo)
	registry.Add("input-group/inline-start", InlineStart)
	registry.Add("input-group/inline-end", InlineEnd)
	registry.Add("input-group/block-start", BlockStart)
	registry.Add("input-group/block-end", BlockEnd)
	registry.Add("input-group/icon", Icon)
	registry.Add("input-group/text", Text)
	registry.Add("input-group/button", Button)
	registry.Add("input-group/kbd", Kbd)
	registry.Add("input-group/dropdown", Dropdown)
	registry.Add("input-group/spinner", Spinner)
	registry.Add("input-group/textarea", Textarea)
	registry.Add("input-group/custom", Custom)
	registry.Add("input-group/rtl", RTL)
}
