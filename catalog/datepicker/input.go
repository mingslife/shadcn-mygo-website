package datepicker

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

const dateLayout = "January 02, 2006"

type dateInput struct {
	value     *ui.Signal[string]
	date      *ui.Signal[time.Time]
	month     *ui.Signal[time.Time]
	open      *ui.Signal[bool]
	dropdowns *components.CalendarDropdownState
}

func newDateInput(value string, date time.Time) *dateInput {
	return &dateInput{
		value:     ui.NewSignal(value),
		date:      ui.NewSignal(date),
		month:     ui.NewSignal(date),
		open:      ui.NewSignal(false),
		dropdowns: components.CalendarNewDropdownState(),
	}
}

func Input() {
	root := ui.Column().Style(style.Width(192))
	date := time.Date(2025, time.June, 1, 0, 0, 0, 0, time.Local)
	s := newDateInput(date.Format(dateLayout), date)
	root.Children(func() {
		components.Field(components.FieldProps{Label: "Subscription Date"}, func() ui.Element {
			return s.field("June 01, 2025", components.CalendarProps{}, parseDate)
		})
	})
}

func NaturalLanguage() {
	root := ui.Column().Style(style.Width(320), style.MaxWidth(style.Percent(100)), style.Gap(6))
	date := parseSchedule("In 2 days", time.Now())
	s := newDateInput("In 2 days", date)
	root.Children(func() {
		components.Field(components.FieldProps{Label: "Schedule Date"}, func() ui.Element {
			return s.field("Tomorrow or next week", components.CalendarProps{
				Caption: components.CalendarDropdown,
			}, parseSchedule, 8)
		})
		ui.Dynamic(func() {
			if d := s.date.Get(); !d.IsZero() {
				// The docs' muted sentence with the date in medium weight.
				ui.RichText(func() {
					ui.Text("Your post will be published on ")
					ui.Text(d.Format(dateLayout)).Style(style.FontWeight(500))
					ui.Text(".")
				}).Style(style.FontSize(14), style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })), style.Padding(0, 4, 0, 4))
			}
		})
	})
}

func (s *dateInput) field(placeholder string, props components.CalendarProps, parse func(string, time.Time) time.Time, sideOffset ...float32) ui.Element {
	offset := float32(10)
	if len(sideOffset) > 0 {
		offset = sideOffset[0]
	}
	var trigger ui.Element
	group := components.InputGroup(s.value, components.InputGroupProps{
		Placeholder: placeholder,
		End: func() {
			trigger = components.Button("", components.ButtonProps{
				Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS,
				Icon: calendarIcon, Title: "Select date",
			})
		},
	})
	ui.Watch(s.value.Get, func(value, _ string) {
		if d := parse(value, time.Now()); !d.IsZero() {
			s.date.Set(d)
			s.month.Set(d)
		}
	})
	group.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyDown && k.Mods == 0 {
			s.open.Set(true)
			return true
		}
		return false
	})
	ui.Watch(s.open.Get, func(isOpen, _ bool) {
		if !isOpen {
			s.month.Set(s.date.Peek())
			s.dropdowns.MonthOpen.Set(false)
			s.dropdowns.YearOpen.Set(false)
		}
	})
	// align=end with sideOffset 10, as the docs' date-picker-input; the natural
	// language example opens 8 below (it uses the same field builder), see
	// NaturalLanguage.
	components.Popover(trigger, s.open, components.PopoverProps{Align: style.End, SideOffset: offset, Padding: 8}, func() {
		cp := props
		cp.Month, cp.Dropdowns, cp.Flush = s.month, s.dropdowns, true
		cp.OnSelect = func(day time.Time) {
			s.value.Set(day.Format(dateLayout))
			s.open.Set(false)
		}
		components.Calendar(s.date, cp)
	})
	return group
}

func parseDate(value string, now time.Time) time.Time {
	for _, layout := range []string{"January 2, 2006", "Jan 2, 2006", "2006-01-02", "1/2/2006"} {
		if date, err := time.ParseInLocation(layout, strings.TrimSpace(value), now.Location()); err == nil {
			return date
		}
	}
	return time.Time{}
}

// Interpret relative days in local calendar time, even across a DST change.
func parseSchedule(value string, now time.Time) time.Time {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	text := strings.ToLower(strings.TrimSpace(value))
	switch text {
	case "today":
		return today
	case "tomorrow":
		return today.AddDate(0, 0, 1)
	case "next week":
		return today.AddDate(0, 0, 7)
	}
	words := strings.Fields(text)
	if len(words) == 3 && words[0] == "in" {
		n, err := strconv.Atoi(words[1])
		if err != nil || n < 0 || n > 10000 {
			return time.Time{}
		}
		switch words[2] {
		case "day", "days":
			return today.AddDate(0, 0, n)
		case "week", "weeks":
			return today.AddDate(0, 0, 7*n)
		}
	}
	return parseDate(value, now)
}
