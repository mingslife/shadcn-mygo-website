package accordion

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var notifications, privacy, billing = true, false, false

func Multiple(c *ui.Context) {
	items := []struct {
		title   string
		open    *bool
		content string
	}{
		{
			title:   "Notification Settings",
			open:    &notifications,
			content: "Manage how you receive notifications. You can enable email alerts for updates or push notifications for mobile devices.",
		},
		{
			title:   "Privacy & Security",
			open:    &privacy,
			content: "Control your privacy settings and security preferences. Enable two-factor authentication, manage connected devices, review active sessions, and configure data sharing preferences. You can also download your data or delete your account.",
		},
		{
			title:   "Billing & Subscription",
			open:    &billing,
			content: "View your current plan, payment history, and upcoming invoices. Update your payment method, change your subscription tier, or cancel your subscription.",
		},
	}
	specs := make([]components.AccordionItem, len(items))
	for i, it := range items {
		specs[i] = components.AccordionItem{Title: it.title, Open: it.open}
	}
	ui.Row(c).Padding(4).Children(func() {
		components.Accordion(c, specs, func(i int) {
			body(c, items[i].content)
		}).Width(512)
	})
}
