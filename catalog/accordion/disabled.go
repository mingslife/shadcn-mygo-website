package accordion

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var disabledHistory, disabledEmail = false, false

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// Disabled shows a single disabled section between two working ones. MyGo's
// accordion has no per-item Disabled flag, so the row is drawn at half opacity
// and left inert.
func Disabled(c *ui.Context) {
	tk := theme.TokensOf(c)
	section := func(border bool, build func()) {
		e := ui.Column(c).Shrink(0)
		if border {
			e.BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
		}
		e.Children(build)
	}
	ui.Row(c).Padding(4).Children(func() {
		ui.Column(c).Shrink(0).Width(512).Children(func() {
			section(true, func() {
				components.AccordionSingle(c, []components.AccordionItem{
					{Title: "Can I access my account history?", Open: &disabledHistory},
				}, func(int) {
					body(c, "Yes, you can view your complete account history including all transactions, plan changes, and support tickets in the Account History section of your dashboard.")
				})
			})
			section(true, func() {
				ui.Row(c).Center().Gap(8).FillWidth().PaddingY(10).Opacity(0.5).Children(func() {
					ui.Text(c, "Premium feature information").SingleLine().Grow(1).FontSize(14).
						FontWeight(500).TextColor(tk.Foreground)
					ui.Icon(c, chevron).FontSize(16).TextColor(tk.MutedForeground)
				})
			})
			section(false, func() {
				components.AccordionSingle(c, []components.AccordionItem{
					{Title: "How do I update my email address?", Open: &disabledEmail},
				}, func(int) {
					body(c, "You can update your email address in your account settings. You'll receive a verification email at your new address to confirm the change.")
				})
			})
		})
	})
}
