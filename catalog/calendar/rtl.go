package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
)

var (
	rtlDate  = time.Now()
	rtlMonth = time.Date(rtlDate.Year(), rtlDate.Month(), 1, 0, 0, 0, 0, time.Local)
	rtlDrop  components.CalendarDropdownState
)

// RTL lays the Arabic calendar right to left, dropdowns included.
func RTL(c *ui.Context) {
	direction.Provider(c, direction.RightToLeft, func() {
		ui.Row(c).Padding(8).Children(func() {
			components.Calendar(c, &rtlDate, components.CalendarProps{
				Title: "Date", Bordered: true, Caption: components.CalendarDropdown,
				Month: &rtlMonth, Dropdowns: &rtlDrop, Locale: "ar", CellSize: 36,
			})
		})
	})
}