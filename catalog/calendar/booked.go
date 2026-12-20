package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	bookedDate  = time.Date(time.Now().Year(), time.January, 6, 0, 0, 0, 0, time.Local)
	bookedMonth = bookedDate
)

func booked(d time.Time) bool {
	return d.Year() == bookedDate.Year() && d.Month() == time.January && d.Day() >= 12 && d.Day() <= 26
}

// Booked strikes the unavailable days through instead of fading them.
func Booked(c *ui.Context) {
	cardShell(c, 0, func() {
		components.Calendar(c, &bookedDate, components.CalendarProps{
			Title: "Date", Month: &bookedMonth, Padding: 8,
			Disabled: booked, Strike: booked,
		})
	})
}