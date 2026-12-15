package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var date = time.Date(2026, time.December, 14, 0, 0, 0, 0, time.Local)

func Demo(c *ui.Context) {
	ui.Row(c).Padding(8).Children(func() {
		components.Calendar(c, &date, components.CalendarProps{Title: "Date"})
	})
}
