package calendar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	captionMonth = ui.NewSignal(time.Now())
	captionDrop  = components.CalendarNewDropdownState()
)

// Caption swaps the month label for month and year dropdowns.
func Caption() {
	ui.Row().Style(s.Padding(8)).Children(func() {
		components.Calendar(nil, components.CalendarProps{
			Title: "Date", Bordered: true, Caption: components.CalendarDropdown,
			Month: captionMonth, Dropdowns: captionDrop,
		})
	})
}
