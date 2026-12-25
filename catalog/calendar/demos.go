package calendar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	demoDate  = ui.NewSignal(time.Now())
	demoMonth = ui.NewSignal(time.Date(demoDate.Peek().Year(), demoDate.Peek().Month(), 1, 0, 0, 0, 0, time.Local))
	demoDrop  = components.CalendarNewDropdownState()
)

// Demo is the hero calendar: a bordered month grid with month/year dropdowns
// and today selected.
func Demo() {
	ui.Row().Style(s.Padding(8)).Children(func() {
		components.Calendar(demoDate, components.CalendarProps{
			Title: "Date", Bordered: true, Caption: components.CalendarDropdown,
			Month: demoMonth, Dropdowns: demoDrop,
		})
	})
}

// cardShell wraps a calendar the way the docs' Card does: rounded-xl ring on
// the card surface; pad 0 leaves the calendar flush, 12 is Card size sm.
func cardShell(pad float32, content func()) ui.Element {
	tk := theme.TokensOf()
	e := ui.Column().Style(s.Radius(tk.Radius+4), s.Overflow(s.Clip), s.NoShrink(true), s.Background(tk.Card), s.BorderWidth(1), s.BorderColor(tk.Foreground.Alpha(0.1)))
	e.Children(func() {
		ui.Column().Style(s.Padding(pad)).Children(content)
	})
	return e
}

// cardWithFooter is cardShell plus a top-bordered footer row inside the same
// clipped surface, as Card with CardFooter.
func cardWithFooter(pad float32, footerMuted bool, content, footer func()) ui.Element {
	tk := theme.TokensOf()
	// CardFooter defaults to bg-muted/50; the time example overrides bg-card.
	footerBg := tk.Card
	if footerMuted {
		footerBg = theme.Over(tk.Background, tk.Muted.Alpha(0.5))
	}
	e := ui.Column().Style(s.Radius(tk.Radius+4), s.Overflow(s.Clip), s.NoShrink(true), s.Background(tk.Card), s.BorderWidth(1), s.BorderColor(tk.Foreground.Alpha(0.1)))
	e.Children(func() {
		ui.Column().Style(s.Padding(pad)).Children(content)
		ui.Row().Style(s.Padding(12), s.Gap(8), s.Wrap(true), s.Background(footerBg), s.BorderColor(tk.Border), s.BorderWidth(1, 0, 0, 0)).
			Children(footer)
	})
	return e
}
