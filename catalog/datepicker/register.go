package datepicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
)

func init() {
	// Leave room below the trigger for a calendar with six weeks.
	add := func(name string, view func()) {
		registry.Add("date-picker/"+name, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(12, 0, 0, 0)).Children(func() { view() })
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
