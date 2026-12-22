package calendar

import (
	"github.com/egoist/mygo/ui"
	"time"

	"github.com/mingslife/shadcn-mygo/components"
)

var (
	weekDate  = ui.NewSignal(time.Date(time.Now().Year(), time.January, 12, 0, 0, 0, 0, time.Local))
	weekMonth = ui.NewSignal(weekDate.Peek())
)

// WeekNumbers adds the ISO week column before each row.
func WeekNumbers() {
	cardShell(0, func() {
		components.Calendar(weekDate, components.CalendarProps{
			Title: "Date", Month: weekMonth, ShowWeekNumber: true, Padding: 8,
		})
	})
}
