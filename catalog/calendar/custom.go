package calendar

import (
	"github.com/egoist/mygo/ui"
	"time"

	"github.com/mingslife/shadcn-mygo/components"
)

var (
	customFrom  = ui.NewSignal(time.Date(time.Now().Year(), time.December, 8, 0, 0, 0, 0, time.Local))
	customTo    = ui.NewSignal(customFrom.Peek().AddDate(0, 0, 10))
	customMonth = ui.NewSignal(customFrom.Peek())
	customDrop  = components.CalendarNewDropdownState()
)

func price(d time.Time) string {
	if d.Weekday() == time.Sunday || d.Weekday() == time.Saturday {
		return "$120"
	}
	return "$100"
}

// Custom enlarges the cells to fit a price line under each day.
func Custom() {
	cardShell(0, func() {
		components.Calendar(nil, components.CalendarProps{
			Title: "Date range", Mode: components.CalendarRange,
			Month: customMonth, RangeStart: customFrom, RangeEnd: customTo,
			Caption: components.CalendarDropdown, Dropdowns: customDrop,
			LongMonths: true, CellSize: 48, Padding: 8, DaySub: price,
		})
	})
}
