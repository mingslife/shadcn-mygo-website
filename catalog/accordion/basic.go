package accordion

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var basicPassword, basicPlan, basicPayment = true, false, false

func Basic(c *ui.Context) {
	items := []struct {
		title   string
		open    *bool
		content string
	}{
		{
			title:   "How do I reset my password?",
			open:    &basicPassword,
			content: "Click on 'Forgot Password' on the login page, enter your email address, and we'll send you a link to reset your password. The link will expire in 24 hours.",
		},
		{
			title:   "Can I change my subscription plan?",
			open:    &basicPlan,
			content: "Yes, you can upgrade or downgrade your plan at any time from your account settings. Changes will be reflected in your next billing cycle.",
		},
		{
			title:   "What payment methods do you accept?",
			open:    &basicPayment,
			content: "We accept all major credit cards, PayPal, and bank transfers. All payments are processed securely through our payment partners.",
		},
	}
	specs := make([]components.AccordionItem, len(items))
	for i, it := range items {
		specs[i] = components.AccordionItem{Title: it.title, Open: it.open}
	}
	ui.Row(c).Padding(4).Children(func() {
		// Basic is single-open: opening a section closes the others.
		components.AccordionSingle(c, specs, func(i int) {
			body(c, items[i].content)
		}).Width(512)
	})
}
