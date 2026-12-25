package dropdownmenu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
)

func init() {
	// A menu opens below its trigger; the preview canvas cannot show it past
	// the frame, so keep the trigger near the top with room below (as the date
	// picker demos do) so each menu opens whole instead of being capped.
	add := func(name string, view func()) {
		registry.Add("dropdown-menu/"+name, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(12, 0, 0, 0)).Children(func() { view() })
		})
	}
	add("demo", Demo)
	add("basic", Basic)
	add("submenu", Submenu)
	add("shortcuts", Shortcuts)
	add("icons", WithIcons)
	add("checkboxes", Checkboxes)
	add("checkboxes-icons", CheckboxesIcons)
	add("radio-group", RadioGroup)
	add("radio-icons", RadioIcons)
	add("destructive", Destructive)
	add("avatar", Avatar)
	add("complex", Complex)
	// RTL draws its own language-selector chrome full-bleed.
	registry.Add("dropdown-menu/rtl", RTL)
}
