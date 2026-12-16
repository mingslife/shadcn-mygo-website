package accordion

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var cardPlans, cardBilling, cardCancel = true, false, false

func Card(c *ui.Context) {
	items := []struct {
		title   string
		open    *bool
		content string
	}{
		{
			title:   "What subscription plans do you offer?",
			open:    &cardPlans,
			content: "We offer three subscription tiers: Starter ($9/month), Professional ($29/month), and Enterprise ($99/month). Each plan includes increasing storage limits, API access, priority support, and team collaboration features.",
		},
		{
			title:   "How does billing work?",
			open:    &cardBilling,
			content: "Billing occurs automatically at the start of each billing cycle. We accept all major credit cards, PayPal, and ACH transfers for enterprise customers. You'll receive an invoice via email after each payment.",
		},
		{
			title:   "How do I cancel my subscription?",
			open:    &cardCancel,
			content: "You can cancel your subscription anytime from your account settings. There are no cancellation fees or penalties. Your access will continue until the end of your current billing period.",
		},
	}
	specs := make([]components.AccordionItem, len(items))
	for i, it := range items {
		specs[i] = components.AccordionItem{Title: it.title, Open: it.open}
	}
	ui.Row(c).Padding(4).Children(func() {
		components.Card(c, func() {
			components.CardHeader(c, "Subscription & Billing",
				"Common questions about your account, plans, payments and cancellations.")
			components.CardContent(c, func() {
				// 384 card − 2 border − 2×16 content padding: a definite width so
				// the panels wrap inside the card instead of stretching it.
				components.AccordionSingle(c, specs, func(i int) {
					body(c, items[i].content)
				}).Width(350)
			})
		}).Width(384)
	})
}
