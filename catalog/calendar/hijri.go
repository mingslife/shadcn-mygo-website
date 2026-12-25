package calendar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	hijriDate  = ui.NewSignal(time.Date(2025, time.June, 12, 0, 0, 0, 0, time.Local))
	hijriMonth = ui.NewSignal(hijriDate.Peek())
)

// Hijri shows the Persian (Jalali) calendar: Khordad 1404, Persian numerals,
// Saturday-first weeks, right to left.
func Hijri() {
	ui.Row().Style(s.Padding(8)).Children(func() {
		components.Calendar(hijriDate, components.CalendarProps{
			Title: "Date", Bordered: true, Month: hijriMonth, Locale: "fa",
			CellSize: 32, Padding: 12,
		})
	})
}
