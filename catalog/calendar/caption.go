package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	captionMonth = time.Now()
	captionDrop  components.CalendarDropdownState
)

// Caption swaps the month label for month and year dropdowns.
func Caption(c *ui.Context) {
	ui.Row(c).Padding(8).Children(func() {
		components.Calendar(c, nil, components.CalendarProps{
			Title: "Date", Bordered: true, Caption: components.CalendarDropdown,
			Month: &captionMonth, Dropdowns: &captionDrop,
		})
	})
}