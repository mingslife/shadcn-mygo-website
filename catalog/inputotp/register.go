package inputotp

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	// Keep the original catalog names working for existing preview links.
	registry.Add("inputotp/demo", Demo)
	registry.Add("inputotp/invalid", Invalid)
	registry.Add("input-otp/demo", Demo)
	registry.Add("input-otp/pattern", Pattern)
	registry.Add("input-otp/separator", Separator)
	registry.Add("input-otp/disabled", Disabled)
	registry.Add("input-otp/controlled", Controlled)
	registry.Add("input-otp/invalid", Invalid)
	registry.Add("input-otp/four-digits", FourDigits)
	registry.Add("input-otp/alphanumeric", Alphanumeric)
	registry.Add("input-otp/form", Form)
	registry.Add("input-otp/rtl", RTL)
}
