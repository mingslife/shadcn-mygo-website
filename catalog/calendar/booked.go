package calendar

import (
	"github.com/egoist/mygo/ui"
	"time"

	"github.com/mingslife/shadcn-mygo/components"
)

var (
	bookedDate  = ui.NewSignal(time.Date(time.Now().Year(), time.January, 6, 0, 0, 0, 0, time.Local))
	bookedMonth = ui.NewSignal(bookedDate.Peek())
)

func booked(d time.Time) bool {
	return d.Year() == bookedDate.Peek().Year() && d.Month() == time.January && d.Day() >= 12 && d.Day() <= 26
}

// Booked strikes the unavailable days through instead of fading them.
func Booked() {
	cardShell(0, func() {
		components.Calendar(bookedDate, components.CalendarProps{
			Title: "Date", Month: bookedMonth, Padding: 8,
			Disabled: booked, Strike: booked,
		})
	})
}
