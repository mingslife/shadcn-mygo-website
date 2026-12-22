package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	presetDate  = time.Date(time.Now().Year(), time.February, 12, 0, 0, 0, 0, time.Local)
	presetMonth = time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.Local)
)

// Presets pairs a fixed-week calendar with shortcut buttons in the card
// footer: Today, Tomorrow, In 3 days, In a week, In 2 weeks.
func Presets(c *ui.Context) {
	cardWithFooter(c, 12, true, func() {
		components.Calendar(c, &presetDate, components.CalendarProps{
			Title: "Date", Month: &presetMonth, FixedWeeks: true, CellSize: 38, Flush: true,
		})
	}, func() {
		ui.Column(c).Gap(8).FillWidth().Children(func() {
			for _, row := range [][]struct {
				label string
				days  int
			}{
				{{"Today", 0}, {"Tomorrow", 1}, {"In 3 days", 3}},
				{{"In a week", 7}, {"In 2 weeks", 14}},
			} {
				ui.Row(c).Gap(8).FillWidth().Children(func() {
					for _, p := range row {
						p := p
						b := components.Button(c, p.label, components.ButtonProps{
							Variant: components.ButtonOutline, Size: components.ButtonSizeSM,
						})
						b.Grow(1)
						if b.Clicked() {
							d := time.Now().AddDate(0, 0, p.days)
							presetDate = d
							presetMonth = time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.Local)
						}
					}
				})
			}
		})
	})
}