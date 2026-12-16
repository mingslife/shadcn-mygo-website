package accordion

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var bordersBilling, bordersSecurity, bordersIntegration = true, false, false

func Borders(c *ui.Context) {
	tk := theme.TokensOf(c)
	items := []struct {
		title   string
		open    *bool
		content string
	}{
		{
			title:   "How does billing work?",
			open:    &bordersBilling,
			content: "We offer monthly and annual subscription plans. Billing is charged at the beginning of each cycle, and you can cancel anytime. All plans include automatic backups, 24/7 support, and unlimited team members.",
		},
		{
			title:   "Is my data secure?",
			open:    &bordersSecurity,
			content: "Yes. We use end-to-end encryption, SOC 2 Type II compliance, and regular third-party security audits. All data is encrypted at rest and in transit using industry-standard protocols.",
		},
		{
			title:   "What integrations do you support?",
			open:    &bordersIntegration,
			content: "We integrate with 500+ popular tools including Slack, Zapier, Salesforce, HubSpot, and more. You can also build custom integrations using our REST API and webhooks.",
		},
	}
	specs := make([]components.AccordionItem, len(items))
	for i, it := range items {
		specs[i] = components.AccordionItem{Title: it.title, Open: it.open}
	}
	ui.Row(c).Padding(4).Children(func() {
		ui.Column(c).Shrink(0).Width(512).PaddingX(16).Radius(tk.Radius+4).
			Border(1, tk.Border).Children(func() {
			components.AccordionSingle(c, specs, func(i int) {
				body(c, items[i].content)
			})
		})
	})
}
