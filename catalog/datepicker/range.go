package datepicker

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var calendarIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2v4M16 2v4"/><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M3 10h18"/></svg>`))

func Range() {
	root := ui.Column().Style(s.Width(240))
	fromInit := time.Date(time.Now().Year(), time.January, 20, 0, 0, 0, 0, time.Local)
	from := ui.NewSignal(fromInit)
	to := ui.NewSignal(fromInit.AddDate(0, 0, 20))
	month := ui.NewSignal(fromInit)
	open := ui.NewSignal(false)
	root.Children(func() {
		components.Field(components.FieldProps{Label: "Date Picker Range"}, func() ui.Element {
			const layout = "Jan 02, 2006"
			button := components.Button("", components.ButtonProps{
				Variant: components.ButtonOutline, Icon: calendarIcon,
			}).Style(s.Width(s.Fill)).Style(s.Justify(s.Start)).Style(s.FontWeight(400))
			button.Children(func() {
				ui.Dynamic(func() {
					label := from.Get().Format(layout)
					if t := to.Get(); !t.IsZero() {
						label += " - " + t.Format(layout)
					}
					ui.Text(label).Style(s.SingleLine(true))
				})
			})
			ui.Watch(open.Get, func(isOpen, _ bool) {
				if !isOpen {
					month.Set(from.Peek())
				}
			})
			components.Popover(button, open, components.PopoverProps{Padding: 8}, func() {
				months := 2
				if ui.Current().Size().Get().Width < 434 {
					months = 1
				}
				components.Calendar(nil, components.CalendarProps{
					Mode: components.CalendarRange, NumberOfMonths: months, Flush: true,
					Month: month, RangeStart: from, RangeEnd: to,
				})
			})
			return button
		})
	})
	_ = from
}
