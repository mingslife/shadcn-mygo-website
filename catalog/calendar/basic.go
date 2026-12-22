package calendar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var basicMonth = ui.NewSignal(time.Now())

// Basic is the plain bordered month grid with nothing selected.
func Basic() {
	ui.Row().Style(s.Padding(8)).Children(func() {
		components.Calendar(nil, components.CalendarProps{
			Title: "Date", Bordered: true, Month: basicMonth,
		})
	})
}
