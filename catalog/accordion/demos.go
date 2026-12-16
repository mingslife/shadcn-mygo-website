package accordion

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The shipping section starts open, as the docs demo does.
var shipping, returns, support = true, false, false

// body is the panel's text: text-sm in the foreground color, as shadcn's
// accordion content, which is no more muted than its trigger.
func body(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(14).TextColor(theme.TokensOf(c).Foreground)
}

func Demo(c *ui.Context) {
	ui.Row(c).Padding(4).Children(func() {
		// Single-open, as the docs demo: no `multiple` prop on shadcn's Accordion.
		components.AccordionSingle(c, []components.AccordionItem{
			{Title: "What are your shipping options?", Open: &shipping},
			{Title: "What is your return policy?", Open: &returns},
			{Title: "How can I contact customer support?", Open: &support},
		}, func(i int) {
			switch i {
			case 0:
				body(c, "We offer standard (5-7 days), express (2-3 days), and overnight shipping. Free shipping on international orders.")
			case 1:
				body(c, "Returns accepted within 30 days. Items must be unused and in original packaging. Refunds processed within 5-7 business days.")
			case 2:
				body(c, "Reach us via email, live chat, or phone. We respond within 24 hours during business days.")
			}
		}).Width(512)
	})
}
