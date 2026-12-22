package datepicker

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T, name string, width, height int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("date-picker/" + name)
	if !ok {
		t.Fatalf("missing demo %s", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
	}, float32(width), float32(height))
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Advance(150 * time.Millisecond)
}

func TestSingleDay(t *testing.T) {
	for _, test := range []struct{ name, trigger string }{
		{"demo", "Pick a date"}, {"basic", "Pick a date"}, {"rtl", "اختر تاريخًا"},
	} {
		t.Run(test.name, func(t *testing.T) {
			tt := preview(t, test.name, 638, 440)
			click(t, tt, test.trigger)
			if test.name == "rtl" && !tt.HasText("أحد") {
				t.Fatal("missing Arabic weekday labels")
			}
			click(t, tt, "15")
			if tt.HasText(test.trigger) || tt.HasText("Next month") || !tt.HasText("15") {
				t.Fatalf("expected a selected date on the closed button: %q", tt.Texts())
			}
		})
	}
}

func TestRange(t *testing.T) {
	year := time.Now().Year()
	for _, width := range []int{638, 340} {
		tt := preview(t, "range", width, 470)
		click(t, tt, fmt.Sprintf("Jan 20, %d - Feb 09, %d", year, year))
		if tt.HasText("February") != (width == 638) {
			t.Fatalf("unexpected months for width %d: %q", width, tt.Texts())
		}
		click(t, tt, "12")
		click(t, tt, "Next month")
		click(t, tt, "18")
		if !tt.HasText(fmt.Sprintf("Jan 12, %d - Feb 18, %d", year, year)) {
			t.Fatalf("cross-month selection: %q", tt.Texts())
		}
	}
}

func TestDateOfBirth(t *testing.T) {
	tt := preview(t, "dob", 638, 460)
	click(t, tt, "Select date")
	now := time.Now()
	click(t, tt, now.Format("January"))
	click(t, tt, "Feb")
	click(t, tt, now.Format("2006"))
	click(t, tt, fmt.Sprint(now.Year()-98))
	click(t, tt, "7")
	if !tt.HasText(fmt.Sprintf("%d/2/7", now.Year()-98)) {
		t.Fatalf("month/year choice: %q", tt.Texts())
	}
}

func TestTime(t *testing.T) {
	tt := preview(t, "time", 638, 460)
	click(t, tt, "10")
	tt.Key(0, ui.KeyUp)
	click(t, tt, "30")
	tt.Key(0, ui.KeyUp)
	click(t, tt, "Select date")
	click(t, tt, "15")
	if !tt.HasText("11") || !tt.HasText("31") || tt.HasText("00") {
		t.Fatalf("expected hours and minutes only, preserved after picking a date: %q", tt.Texts())
	}
}

func TestDateInput(t *testing.T) {
	tt := preview(t, "input", 638, 440)
	click(t, tt, "Select date")
	click(t, tt, "15")
	tt.ClickAt(ui.Point{X: 260, Y: 72})
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "June 15, 2025" {
		t.Fatalf("day did not update the field: %q", tt.Clipboard())
	}
	tt.Type("2024-02-29")
	tt.Key(0, ui.KeyDown)
	tt.Advance(150 * time.Millisecond)
	if !tt.HasText("February 2024") {
		t.Fatalf("typed date did not set the displayed month: %q", tt.Texts())
	}
}

func TestSchedule(t *testing.T) {
	now := time.Date(2026, 12, 31, 17, 30, 0, 0, time.Local)
	for text, want := range map[string]string{
		"Tomorrow": "2027-01-01", "next week": "2027-01-07",
		"In 2 days": "2027-01-02", "in 2 weeks": "2027-01-14",
		"June 01, 2025": "2025-06-01",
	} {
		if got := parseSchedule(text, now).Format("2006-01-02"); got != want {
			t.Errorf("%q = %q, want %q", text, got, want)
		}
	}
	if !parseSchedule("2025-02-29", now).IsZero() {
		t.Fatal("accepted an invalid date")
	}
	tt := preview(t, "natural-language", 638, 460)
	tt.ClickAt(ui.Point{X: 200, Y: 72})
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("tomorrow")
	tt.Frame()
	if !tt.HasText(time.Now().AddDate(0, 0, 1).Format(dateLayout)) {
		t.Fatalf("schedule did not update: %q", tt.Texts())
	}
}
