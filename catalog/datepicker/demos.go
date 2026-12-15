package datepicker

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	open bool
	date time.Time
)

func Demo(c *ui.Context) {
	// The calendar opens below the trigger, so the trigger sits near the top of
	// the preview rather than at its centre: a centred one pushes the calendar
	// past the bottom edge.
	ui.Column(c).Fill().AlignItems(ui.Center).PaddingTop(24).Children(func() {
		components.DatePicker(c, &date, &open, components.DatePickerProps{Placeholder: "Pick a date", Title: "Date"})
	})
}
