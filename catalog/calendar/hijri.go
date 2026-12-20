package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	hijriDate  = time.Date(2025, time.June, 12, 0, 0, 0, 0, time.Local)
	hijriMonth = hijriDate
)

// Hijri shows the Persian (Jalali) calendar: Khordad 1404, Persian numerals,
// Saturday-first weeks, right to left.
func Hijri(c *ui.Context) {
	ui.Row(c).Padding(8).Children(func() {
		components.Calendar(c, &hijriDate, components.CalendarProps{
			Title: "Date", Bordered: true, Month: &hijriMonth, Locale: "fa",
				CellSize: 32, Padding: 12,
		})
	})
}