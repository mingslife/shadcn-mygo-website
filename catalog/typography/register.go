package typography

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("typography/demo", Demo)
	registry.Add("typography/headings", Headings)
	registry.Add("typography/text", Text)
	registry.Add("typography/lead", Lead)
	registry.Add("typography/inline-code", InlineCode)
	registry.Add("typography/blockquote", Blockquote)
	registry.Add("typography/selectable", Selectable)
}
