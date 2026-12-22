package datepicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
)

func init() {
	// Leave room below the trigger for a calendar with six weeks.
	add := func(name string, view func(*ui.Context)) {
		registry.Add("date-picker/"+name, func(c *ui.Context) {
			ui.Column(c).Fill().AlignItems(ui.Center).PaddingTop(12).Children(func() { view(c) })
		})
	}
	add("demo", Demo)
	add("basic", Basic)
	add("range", Range)
	add("dob", DateOfBirth)
	add("input", Input)
	add("time", Time)
	add("natural-language", NaturalLanguage)
	add("rtl", RTL)
}
