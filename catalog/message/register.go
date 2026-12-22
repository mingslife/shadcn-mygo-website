package message

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("message/demo", Demo)
	registry.Add("message/avatar", Avatar)
	registry.Add("message/group", Group)
	registry.Add("message/header-footer", HeaderFooter)
	registry.Add("message/actions", Actions)
	registry.Add("message/attachment", AttachmentDemo)
}
