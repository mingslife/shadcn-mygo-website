package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	timeDate  = time.Date(time.Now().Year(), time.Now().Month(), 12, 0, 0, 0, 0, time.Local)
	timeMonth = timeDate
	startTime = time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 10, 30, 0, 0, time.Local)
	endTime   = time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 12, 30, 0, 0, time.Local)
	clock     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>`))
)

// Time pairs the calendar with start/end time fields in the card footer.
func Time(c *ui.Context) {
	cardWithFooter(c, 12, false, func() {
		components.Calendar(c, &timeDate, components.CalendarProps{
			Title: "Date", Month: &timeMonth, Flush: true,
		})
	}, func() {
		// The fields span exactly the calendar's width, as the official card:
		// a free-width input would stretch the card past the grid.
		ui.Column(c).Gap(12).Width(7 * 28).Children(func() {
			components.Field(c, components.FieldProps{Label: "Start Time"}, func() ui.Element {
				return components.InputGroupTime(c, &startTime, components.InputGroupProps{
					Start: func() { components.InputGroupIcon(c, clock) },
				})
			})
			components.Field(c, components.FieldProps{Label: "End Time"}, func() ui.Element {
				return components.InputGroupTime(c, &endTime, components.InputGroupProps{
					Start: func() { components.InputGroupIcon(c, clock) },
				})
			})
		})
	})
}