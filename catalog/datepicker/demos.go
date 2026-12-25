package datepicker

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

func Demo() {
	dateButton("Pick a date", chevron, longDate, components.CalendarProps{}).Style(s.Width(212))
}

func Basic() {
	components.Field(components.FieldProps{Label: "Date"}, func() ui.Element {
		return dateButton("Pick a date", nil, longDate, components.CalendarProps{})
	}).Style(s.Width(176))
}

func DateOfBirth() {
	components.Field(components.FieldProps{Label: "Date of birth"}, func() ui.Element {
		// toLocaleDateString() in the docs' en-US form: month/day/year.
		shortDate := func(d time.Time) string { return d.Format("1/2/2006") }
		return dateButton("Select date", nil, shortDate, components.CalendarProps{
			Caption: components.CalendarDropdown,
		})
	}).Style(s.Width(176))
}

func Time() {
	// As the docs' FieldGroup max-w-xs flex-row gap-5: the date field takes the
	// leftover (210) and the time field is 90 wide. The docs' time input steps
	// seconds, which MyGo's TimeInput doesn't offer, so the seconds are dropped.
	row := ui.Row().Style(s.Width(320), s.MaxWidth(s.Percent(100)), s.Gap(20))
	clock := ui.NewSignal(time.Date(2023, 1, 1, 10, 30, 0, 0, time.Local))
	row.Children(func() {
		components.Field(components.FieldProps{Label: "Date"}, func() ui.Element {
			return dateButton("Select date", chevron, longDate, components.CalendarProps{
				Caption: components.CalendarDropdown,
			})
		}).Style(s.Basis(0)).Style(s.Grow(1))
		components.Field(components.FieldProps{Label: "Time"}, func() ui.Element {
			return timeInput(clock)
		}).Style(s.Width(90))
	})
}

// timeInput draws ui.TimeInput as the docs' Input: h-8 px-2.5 rounded-lg,
// border-input, dark bg-input/30, and the focus ring.
func timeInput(clock *ui.Signal[time.Time]) ui.Element {
	tk := theme.TokensOf()
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return s.Transparent
	})
	ring := func(alpha float32) s.Color {
		return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(alpha) })
	}
	return ui.TimeInput(clock).Style(
		s.Width(s.Fill),
		s.Height(32),
		s.Padding(0, 10, 0, 10),
		s.Radius(tk.Radius),
		s.FontSize(14),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })),
		s.FocusWithin(
			s.BorderColor(ring(1)),
			s.Shadow(s.BoxShadow{Spread: 3, Color: ring(0.5)}),
		),
	)
}

func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		arabic := func(d time.Time) string {
			months := [...]string{"يناير", "فبراير", "مارس", "أبريل", "مايو", "يونيو", "يوليو", "أغسطس", "سبتمبر", "أكتوبر", "نوفمبر", "ديسمبر"}
			return fmt.Sprintf("%d %s %d", d.Day(), months[d.Month()-1], d.Year())
		}
		dateButton("اختر تاريخًا", chevron, arabic, components.CalendarProps{Locale: "ar"})
	}).Style(s.Width(212))
}

func dateButton(placeholder string, icon *ui.SVG, format func(time.Time) string, props components.CalendarProps) ui.Element {
	button := ui.ButtonBase()
	date := ui.NewSignal(time.Time{})
	month := ui.NewSignal(time.Time{})
	open := ui.NewSignal(false)
	dropdowns := components.CalendarNewDropdownState()
	components.StyleButton(button, "", components.ButtonProps{
		Variant: components.ButtonOutline,
	}).Style(s.Width(s.Fill)).Style(s.FontWeight(400)).Style(s.Justify(s.Start))
	if icon != nil {
		// Inline-end chevron: px-2 on the icon side, as has-data-[icon=inline-end]:pr-2.
		button.Style(s.Justify(s.SpaceBetween), s.PaddingEnd(8))
	}
	button.Children(func() {
		ui.Dynamic(func() {
			d := date.Get()
			label := placeholder
			muted := icon != nil && d.IsZero() && props.Caption == components.CalendarLabel
			if !d.IsZero() {
				label = format(d)
			}
			text := ui.Text(label).Style(s.SingleLine(true))
			if muted {
				text.Style(s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
			}
		})
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(16), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color {
				if date.Peek().IsZero() && props.Caption == components.CalendarLabel {
					return t.MutedForeground
				}
				return t.Foreground
			})))
		}
	})
	ui.Watch(open.Get, func(isOpen, _ bool) {
		if !isOpen {
			month.Set(date.Peek())
			dropdowns.MonthOpen.Set(false)
			dropdowns.YearOpen.Set(false)
		}
	})
	components.Popover(button, open, components.PopoverProps{Padding: 8}, func() {
		cp := props
		cp.Month, cp.Dropdowns, cp.Flush = month, dropdowns, true
		cp.OnSelect = func(time.Time) { open.Set(false) }
		components.Calendar(date, cp)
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
