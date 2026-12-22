package dialog

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("dialog/demo", Demo)
	registry.Add("dialog/close-button", CloseButton)
	registry.Add("dialog/no-close-button", NoCloseButton)
	registry.Add("dialog/sticky-footer", StickyFooter)
	registry.Add("dialog/scrollable-content", ScrollableContent)
	registry.Add("dialog/rtl", RTL)
}
