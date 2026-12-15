package inputotp

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("inputotp/demo", Demo)
	registry.Add("inputotp/invalid", Invalid)
}
