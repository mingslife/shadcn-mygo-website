package accordion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var basicPassword = ui.NewSignal(true)
var basicPlan = ui.NewSignal(false)
var basicPayment = ui.NewSignal(false)

func Basic() {
	items := []struct {
		title   string
		open    *ui.Signal[bool]
		content string
	}{
		{
			title:   "How do I reset my password?",
			open:    basicPassword,
			content: "Click on 'Forgot Password' on the login page, enter your email address, and we'll send you a link to reset your password. The link will expire in 24 hours.",
		},
		{
			title:   "Can I change my subscription plan?",
			open:    basicPlan,
			content: "Yes, you can upgrade or downgrade your plan at any time from your account settings. Changes will be reflected in your next billing cycle.",
		},
		{
			title:   "What payment methods do you accept?",
			open:    basicPayment,
			content: "We accept all major credit cards, PayPal, and bank transfers. All payments are processed securely through our payment partners.",
		},
	}
	specs := make([]components.AccordionItem, len(items))
	for i, it := range items {
		specs[i] = components.AccordionItem{Title: it.title, Open: it.open}
	}
	ui.Row().Style(s.Padding(4)).Children(func() {
		// Basic is single-open: opening a section closes the others.
		components.AccordionSingle(specs, func(i int) {
			body(items[i].content)
		}).Style(s.Width(512))
	})
}
