package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var basicMonth = time.Now()

// Basic is the plain bordered month grid with nothing selected.
func Basic(c *ui.Context) {
	ui.Row(c).Padding(8).Children(func() {
		components.Calendar(c, nil, components.CalendarProps{
			Title: "Date", Bordered: true, Month: &basicMonth,
		})
	})
}