package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	demoDate  = time.Now()
	demoMonth = time.Date(demoDate.Year(), demoDate.Month(), 1, 0, 0, 0, 0, time.Local)
	demoDrop  components.CalendarDropdownState
)

// Demo is the hero calendar: a bordered month grid with month/year dropdowns
// and today selected.
func Demo(c *ui.Context) {
	ui.Row(c).Padding(8).Children(func() {
		components.Calendar(c, &demoDate, components.CalendarProps{
			Title: "Date", Bordered: true, Caption: components.CalendarDropdown,
			Month: &demoMonth, Dropdowns: &demoDrop,
		})
	})
}

// cardShell wraps a calendar the way the docs' Card does: rounded-xl ring on
// the card surface; pad 0 leaves the calendar flush, 12 is Card size sm.
func cardShell(c *ui.Context, pad float32, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Radius(tk.Radius+4).Clip().Shrink(0).
		Background(tk.Card).Border(1, tk.Foreground.Alpha(0.1))
	e.Children(func() {
		ui.Column(c).Padding(pad).Children(content)
	})
	return e
}

// cardWithFooter is cardShell plus a top-bordered footer row inside the same
// clipped surface, as Card with CardFooter.
func cardWithFooter(c *ui.Context, pad float32, footerMuted bool, content, footer func()) ui.Element {
	tk := theme.TokensOf(c)
	// CardFooter defaults to bg-muted/50; the time example overrides bg-card.
	footerBg := tk.Card
	if footerMuted {
		footerBg = theme.Over(tk.Background, tk.Muted.Alpha(0.5))
	}
	e := ui.Column(c).Radius(tk.Radius+4).Clip().Shrink(0).
		Background(tk.Card).Border(1, tk.Foreground.Alpha(0.1))
	e.Children(func() {
		ui.Column(c).Padding(pad).Children(content)
		ui.Row(c).Padding(12).Gap(8).Wrap().
			Background(footerBg).BorderWidth(1, 0, 0, 0).BorderColor(tk.Border).
			Children(footer)
	})
	return e
}