package accordion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var bordersBilling = ui.NewSignal(true)
var bordersSecurity = ui.NewSignal(false)
var bordersIntegration = ui.NewSignal(false)

func Borders() {
	tk := theme.TokensOf()
	items := []struct {
		title   string
		open    *ui.Signal[bool]
		content string
	}{
		{
			title:   "How does billing work?",
			open:    bordersBilling,
			content: "We offer monthly and annual subscription plans. Billing is charged at the beginning of each cycle, and you can cancel anytime. All plans include automatic backups, 24/7 support, and unlimited team members.",
		},
		{
			title:   "Is my data secure?",
			open:    bordersSecurity,
			content: "Yes. We use end-to-end encryption, SOC 2 Type II compliance, and regular third-party security audits. All data is encrypted at rest and in transit using industry-standard protocols.",
		},
		{
			title:   "What integrations do you support?",
			open:    bordersIntegration,
			content: "We integrate with 500+ popular tools including Slack, Zapier, Salesforce, HubSpot, and more. You can also build custom integrations using our REST API and webhooks.",
		},
	}
	specs := make([]components.AccordionItem, len(items))
	for i, it := range items {
		specs[i] = components.AccordionItem{Title: it.title, Open: it.open}
	}
	ui.Row().Style(s.Padding(4)).Children(func() {
		ui.Column().Style(s.NoShrink(true), s.Width(512), s.Padding(0, 16, 0, 16), s.Radius(tk.Radius+4), s.BorderWidth(1), s.BorderColor(tk.Border)).Children(func() {
			components.AccordionSingle(specs, func(i int) {
				body(items[i].content)
			})
		})
	})
}
