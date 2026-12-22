package datepicker

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

type picker struct {
	date, month time.Time
	open        bool
	dropdowns   components.CalendarDropdownState
}

func Demo(c *ui.Context) {
	dateButton(c, "Pick a date", chevron, longDate, components.CalendarProps{}).Width(212)
}

func Basic(c *ui.Context) {
	components.Field(c, components.FieldProps{Label: "Date"}, func() ui.Element {
		return dateButton(c, "Pick a date", nil, longDate, components.CalendarProps{})
	}).Width(176)
}

func DateOfBirth(c *ui.Context) {
	components.Field(c, components.FieldProps{Label: "Date of birth"}, func() ui.Element {
		shortDate := func(d time.Time) string { return d.Format("2006/1/2") }
		return dateButton(c, "Select date", nil, shortDate, components.CalendarProps{
			Caption: components.CalendarDropdown, CellSize: 32,
		})
	}).Width(176)
}

func Time(c *ui.Context) {
	row := ui.Row(c).Width(320).MaxWidthPercent(100).Gap(16)
	clock := ui.Local(row, "time", func() time.Time {
		return time.Date(2000, 1, 1, 10, 30, 0, 0, time.Local)
	})
	row.Children(func() {
		components.Field(c, components.FieldProps{Label: "Date"}, func() ui.Element {
			return dateButton(c, "Select date", chevron, longDate, components.CalendarProps{
				Caption: components.CalendarDropdown, CellSize: 32,
			})
		}).Basis(176).Grow(1)
		components.Field(c, components.FieldProps{Label: "Time"}, func() ui.Element {
			// MyGo's segmented TimeInput edits hours and minutes only.
			return components.InputGroupTime(c, clock, components.InputGroupProps{})
		}).Width(128)
	})
}

func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		arabic := func(d time.Time) string {
			months := [...]string{"يناير", "فبراير", "مارس", "أبريل", "مايو", "يونيو", "يوليو", "أغسطس", "سبتمبر", "أكتوبر", "نوفمبر", "ديسمبر"}
			return fmt.Sprintf("%d %s %d", d.Day(), months[d.Month()-1], d.Year())
		}
		dateButton(c, "اختر تاريخًا", chevron, arabic, components.CalendarProps{Locale: "ar", CellSize: 36})
	}).Width(212)
}

func dateButton(c *ui.Context, placeholder string, icon *ui.SVG, format func(time.Time) string, props components.CalendarProps) ui.Element {
	button := ui.ButtonBase(c)
	p := ui.Local(button, "date", func() picker { return picker{} })
	label := placeholder
	if !p.date.IsZero() {
		label = format(p.date)
	}
	components.StyleButton(c, button, label, components.ButtonProps{
		Variant: components.ButtonOutline, Icon: icon, IconEnd: true,
	}).FillWidth().FontWeight(400).Justify(ui.Start)
	if icon != nil {
		button.Justify(ui.SpaceBetween)
		if p.date.IsZero() && props.Caption == components.CalendarLabel {
			button.TextColor(theme.TokensOf(c).MutedForeground)
		}
	}
	if !p.open {
		p.month = p.date
		p.dropdowns = components.CalendarDropdownState{}
	}
	components.Popover(c, button, &p.open, components.PopoverProps{Padding: 8}, func() {
		props.Month, props.Dropdowns, props.Flush = &p.month, &p.dropdowns, true
		props.OnSelect = func(time.Time) { p.open = false }
		components.Calendar(c, &p.date, props)
	})
	return button
}

// The long English date used by the button, e.g. January 21st, 2026.
func longDate(d time.Time) string {
	suffix := "th"
	if day := d.Day(); day < 11 || day > 13 {
		switch day % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return d.Format("January 2") + suffix + d.Format(", 2006")
}
