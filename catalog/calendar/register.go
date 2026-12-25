package calendar

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("calendar/demo", Demo)
	registry.Add("calendar/basic", Basic)
	registry.Add("calendar/range", Range)
	registry.Add("calendar/caption", Caption)
	registry.Add("calendar/presets", Presets)
	registry.Add("calendar/time", Time)
	registry.Add("calendar/booked", Booked)
	registry.Add("calendar/custom", Custom)
	registry.Add("calendar/week-numbers", WeekNumbers)
	registry.Add("calendar/rtl", RTL)
	registry.Add("calendar/hijri", Hijri)
}
