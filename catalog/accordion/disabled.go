package accordion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var disabledHistory = ui.NewSignal(false)
var disabledEmail = ui.NewSignal(false)

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// Disabled shows a single disabled section between two working ones. MyGo's
// accordion has no per-item Disabled flag, so the row is drawn at half opacity
// and left inert.
func Disabled() {
	tk := theme.TokensOf()
	section := func(border bool, build func()) {
		e := ui.Column().Style(s.NoShrink(true))
		if border {
			e.Style(s.BorderWidth(0, 0, 1, 0)).Style(s.BorderColor(tk.Border))
		}
		e.Children(build)
	}
	ui.Row().Style(s.Padding(4)).Children(func() {
		ui.Column().Style(s.NoShrink(true), s.Width(512)).Children(func() {
			section(true, func() {
				components.AccordionSingle([]components.AccordionItem{
					{Title: "Can I access my account history?", Open: disabledHistory},
				}, func(int) {
					body("Yes, you can view your complete account history including all transactions, plan changes, and support tickets in the Account History section of your dashboard.")
				})
			})
			section(true, func() {
				ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Width(s.Fill), s.Padding(10, 0, 10, 0), s.Opacity(0.5)).Children(func() {
					ui.Text("Premium feature information").Style(s.SingleLine(true), s.Grow(1), s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
					ui.Icon(chevron).Style(s.FontSize(16), s.TextColor(tk.MutedForeground))
				})
			})
			section(false, func() {
				components.AccordionSingle([]components.AccordionItem{
					{Title: "How do I update my email address?", Open: disabledEmail},
				}, func(int) {
					body("You can update your email address in your account settings. You'll receive a verification email at your new address to confirm the change.")
				})
			})
		})
	})
}
