package calendar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/components/direction"
)

var (
	rtlDate  = ui.NewSignal(time.Now())
	rtlMonth = ui.NewSignal(time.Date(rtlDate.Peek().Year(), rtlDate.Peek().Month(), 1, 0, 0, 0, 0, time.Local))
	rtlDrop  = components.CalendarNewDropdownState()
)

// RTL lays the Arabic calendar right to left, dropdowns included.
func RTL() {
	direction.Provider(direction.RightToLeft, func() {
		ui.Row().Style(s.Padding(8)).Children(func() {
			components.Calendar(rtlDate, components.CalendarProps{
				Title: "Date", Bordered: true, Caption: components.CalendarDropdown,
				Month: rtlMonth, Dropdowns: rtlDrop, Locale: "ar", CellSize: 36,
			})
		})
	})
}
