package bubble

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("bubble/demo", Demo)
	registry.Add("bubble/variants", Variants)
	registry.Add("bubble/alignment", Alignment)
	registry.Add("bubble/group", GroupDemo)
	registry.Add("bubble/link-button", LinkButton)
	registry.Add("bubble/reactions", Reactions)
	registry.Add("bubble/collapsible", Collapsible)
	registry.Add("bubble/tooltip", Tooltip)
	registry.Add("bubble/popover", Popover)
}
