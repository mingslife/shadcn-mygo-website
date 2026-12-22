package calendar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	presetDate  = ui.NewSignal(time.Date(time.Now().Year(), time.February, 12, 0, 0, 0, 0, time.Local))
	presetMonth = ui.NewSignal(time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.Local))
)

// Presets pairs a fixed-week calendar with shortcut buttons in the card
// footer: Today, Tomorrow, In 3 days, In a week, In 2 weeks.
func Presets() {
	cardWithFooter(12, true, func() {
		components.Calendar(presetDate, components.CalendarProps{
			Title: "Date", Month: presetMonth, FixedWeeks: true, CellSize: 38, Flush: true,
		})
	}, func() {
		ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
			for _, row := range [][]struct {
				label string
				days  int
			}{
				{{"Today", 0}, {"Tomorrow", 1}, {"In 3 days", 3}},
				{{"In a week", 7}, {"In 2 weeks", 14}},
			} {
				ui.Row().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
					for _, p := range row {
						p := p
						b := components.Button(p.label, components.ButtonProps{
							Variant: components.ButtonOutline, Size: components.ButtonSizeSM,
						})
						b.Style(s.Grow(1))
						b.OnClick(func() {
							d := time.Now().AddDate(0, 0, p.days)
							presetDate.Set(d)
							presetMonth.Set(time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.Local))
						})
					}
				})
			}
		})
	})
}
