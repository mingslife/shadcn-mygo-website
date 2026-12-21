package datepicker

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

const dateLayout = "January 02, 2006"

type dateInput struct {
	value       string
	date, month time.Time
	open        bool
	dropdowns   components.CalendarDropdownState
}

func Input(c *ui.Context) {
	root := ui.Column(c).Width(192)
	s := ui.Local(root, "subscription", func() dateInput {
		date := time.Date(2025, time.June, 1, 0, 0, 0, 0, time.Local)
		return dateInput{value: date.Format(dateLayout), date: date, month: date}
	})
	root.Children(func() {
		components.Field(c, components.FieldProps{Label: "Subscription Date"}, func() ui.Element {
			return s.field(c, "June 01, 2025", components.CalendarProps{}, parseDate)
		})
	})
}

func NaturalLanguage(c *ui.Context) {
	root := ui.Column(c).Width(320).MaxWidthPercent(100).Gap(6)
	s := ui.Local(root, "schedule", func() dateInput {
		date := parseSchedule("In 2 days", time.Now())
		return dateInput{value: "In 2 days", date: date, month: date}
	})
	root.Children(func() {
		components.Field(c, components.FieldProps{Label: "Schedule Date"}, func() ui.Element {
			return s.field(c, "Tomorrow or next week", components.CalendarProps{
				Caption: components.CalendarDropdown, CellSize: 32,
			}, parseSchedule)
		})
		if !s.date.IsZero() {
			ui.Text(c, "Your post will be published on "+s.date.Format(dateLayout)+".").
				FontSize(14).TextColor(theme.TokensOf(c).MutedForeground).PaddingX(4)
		}
	})
}

func (s *dateInput) field(c *ui.Context, placeholder string, props components.CalendarProps, parse func(string, time.Time) time.Time) ui.Element {
	before := s.value
	var trigger ui.Element
	group := components.InputGroup(c, &s.value, components.InputGroupProps{
		Placeholder: placeholder,
		End: func() {
			trigger = components.Button(c, "", components.ButtonProps{
				Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS,
				Icon: calendarIcon, Title: "Select date",
			})
		},
	})
	if before != s.value {
		s.date = parse(s.value, time.Now())
		if !s.date.IsZero() {
			s.month = s.date
		}
	}
	if group.Shortcut(0, ui.KeyDown) {
		s.open = true
	}
	if !s.open {
		s.dropdowns = components.CalendarDropdownState{}
	}
	components.Popover(c, trigger, &s.open, components.PopoverProps{Align: ui.End, Padding: 8}, func() {
		props.Month, props.Dropdowns, props.Flush = &s.month, &s.dropdowns, true
		props.OnSelect = func(day time.Time) {
			s.value = day.Format(dateLayout)
			s.open = false
			c.Invalidate()
		}
		components.Calendar(c, &s.date, props)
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
