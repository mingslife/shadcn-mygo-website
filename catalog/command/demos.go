package command

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var state = components.CommandState{Highlighted: -1, Chosen: -1}

var (
	calendarIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2v4"/><path d="M16 2v4"/><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M3 10h18"/></svg>`))
	smileIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M8 14s1.5 2 4 2 4-2 4-2"/><line x1="9" x2="9.01" y1="9" y2="9"/><line x1="15" x2="15.01" y1="9" y2="9"/></svg>`))
	userIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>`))
)

func Demo(c *ui.Context) {
	ui.Row(c).Padding(8).Children(func() {
		components.Command(c, &state, components.CommandProps{Placeholder: "Type a command or search...", Width: 380}, func() {
			components.CommandGroup(c, "Suggestions", func() {
				components.CommandItem(c, &state, 0, "Calendar", calendarIcon)
				components.CommandItem(c, &state, 1, "Search Emoji", smileIcon)
				components.CommandItem(c, &state, 2, "Calculator", nil)
			})
			components.CommandGroup(c, "Settings", func() {
				components.CommandItem(c, &state, 3, "Profile", userIcon)
				components.CommandItem(c, &state, 4, "Billing", nil)
			})
		})
	})
}
