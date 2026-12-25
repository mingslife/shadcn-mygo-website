package calendar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	rangeFrom  = ui.NewSignal(time.Date(time.Now().Year(), time.January, 12, 0, 0, 0, 0, time.Local))
	rangeTo    = ui.NewSignal(rangeFrom.Peek().AddDate(0, 0, 30))
	rangeMonth = ui.NewSignal(rangeFrom.Peek())
)

// Range shows two months side by side choosing a from/to span.
func Range() {
	ui.Row().Style(s.Padding(8)).Children(func() {
		components.Calendar(nil, components.CalendarProps{
			Title: "Date range", Mode: components.CalendarRange, Bordered: true,
			Month: rangeMonth, NumberOfMonths: 2,
			RangeStart: rangeFrom, RangeEnd: rangeTo,
		})
	})
}
