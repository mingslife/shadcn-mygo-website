package datepicker

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var calendarIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2v4M16 2v4"/><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M3 10h18"/></svg>`))

type dateRange struct {
	from, to, month time.Time
	open            bool
}

func Range(c *ui.Context) {
	root := ui.Column(c).Width(240)
	r := ui.Local(root, "range", func() dateRange {
		from := time.Date(time.Now().Year(), time.January, 20, 0, 0, 0, 0, time.Local)
		return dateRange{from: from, to: from.AddDate(0, 0, 20)}
	})
	root.Children(func() {
		components.Field(c, components.FieldProps{Label: "Date Picker Range"}, func() ui.Element {
			const layout = "Jan 02, 2006"
			label := r.from.Format(layout)
			if !r.to.IsZero() {
				label += " - " + r.to.Format(layout)
			}
			button := components.Button(c, label, components.ButtonProps{
				Variant: components.ButtonOutline, Icon: calendarIcon,
			}).FillWidth().Justify(ui.Start).FontWeight(400)
			if !r.open {
				r.month = r.from
			}
			components.Popover(c, button, &r.open, components.PopoverProps{Padding: 8}, func() {
				months := 2
				if width, _ := c.Size(); width < 434 {
					months = 1
				}
				components.Calendar(c, nil, components.CalendarProps{
					Mode: components.CalendarRange, NumberOfMonths: months, Flush: true,
					Month: &r.month, RangeStart: &r.from, RangeEnd: &r.to,
				})
			})
			return button
		})
	})
}
