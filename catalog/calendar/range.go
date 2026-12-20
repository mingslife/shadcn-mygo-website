package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	rangeFrom  = time.Date(time.Now().Year(), time.January, 12, 0, 0, 0, 0, time.Local)
	rangeTo    = rangeFrom.AddDate(0, 0, 30)
	rangeMonth = rangeFrom
)

// Range shows two months side by side choosing a from/to span.
func Range(c *ui.Context) {
	ui.Row(c).Padding(8).Children(func() {
		components.Calendar(c, nil, components.CalendarProps{
			Title: "Date range", Mode: components.CalendarRange, Bordered: true,
			Month: &rangeMonth, NumberOfMonths: 2,
			RangeStart: &rangeFrom, RangeEnd: &rangeTo,
		})
	})
}