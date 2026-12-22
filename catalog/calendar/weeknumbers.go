package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	weekDate  = time.Date(time.Now().Year(), time.January, 12, 0, 0, 0, 0, time.Local)
	weekMonth = weekDate
)

// WeekNumbers adds the ISO week column before each row.
func WeekNumbers(c *ui.Context) {
	cardShell(c, 0, func() {
		components.Calendar(c, &weekDate, components.CalendarProps{
			Title: "Date", Month: &weekMonth, ShowWeekNumber: true, Padding: 8,
		})
	})
}