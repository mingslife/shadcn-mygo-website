package accordion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var cardPlans = ui.NewSignal(true)
var cardBilling = ui.NewSignal(false)
var cardCancel = ui.NewSignal(false)

func Card() {
	items := []struct {
		title   string
		open    *ui.Signal[bool]
		content string
	}{
		{
			title:   "What subscription plans do you offer?",
			open:    cardPlans,
			content: "We offer three subscription tiers: Starter ($9/month), Professional ($29/month), and Enterprise ($99/month). Each plan includes increasing storage limits, API access, priority support, and team collaboration features.",
		},
		{
			title:   "How does billing work?",
			open:    cardBilling,
			content: "Billing occurs automatically at the start of each billing cycle. We accept all major credit cards, PayPal, and ACH transfers for enterprise customers. You'll receive an invoice via email after each payment.",
		},
		{
			title:   "How do I cancel my subscription?",
			open:    cardCancel,
			content: "You can cancel your subscription anytime from your account settings. There are no cancellation fees or penalties. Your access will continue until the end of your current billing period.",
		},
	}
	specs := make([]components.AccordionItem, len(items))
	for i, it := range items {
		specs[i] = components.AccordionItem{Title: it.title, Open: it.open}
	}
	ui.Row().Style(s.Padding(4)).Children(func() {
		components.Card(func() {
			components.CardHeader("Subscription & Billing",
				"Common questions about your account, plans, payments and cancellations.")
			components.CardContent(func() {
				// 384 card − 2 border − 2×16 content padding: a definite width so
				// the panels wrap inside the card instead of stretching it.
				components.AccordionSingle(specs, func(i int) {
					body(items[i].content)
				}).Style(s.Width(350))
			})
		}).Style(s.Width(384))
	})
}
