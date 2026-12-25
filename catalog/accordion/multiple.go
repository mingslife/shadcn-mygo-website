package accordion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var notifications = ui.NewSignal(true)
var privacy = ui.NewSignal(false)
var billing = ui.NewSignal(false)

func Multiple() {
	items := []struct {
		title   string
		open    *ui.Signal[bool]
		content string
	}{
		{
			title:   "Notification Settings",
			open:    notifications,
			content: "Manage how you receive notifications. You can enable email alerts for updates or push notifications for mobile devices.",
		},
		{
			title:   "Privacy & Security",
			open:    privacy,
			content: "Control your privacy settings and security preferences. Enable two-factor authentication, manage connected devices, review active sessions, and configure data sharing preferences. You can also download your data or delete your account.",
		},
		{
			title:   "Billing & Subscription",
			open:    billing,
			content: "View your current plan, payment history, and upcoming invoices. Update your payment method, change your subscription tier, or cancel your subscription.",
		},
	}
	specs := make([]components.AccordionItem, len(items))
	for i, it := range items {
		specs[i] = components.AccordionItem{Title: it.title, Open: it.open}
	}
	ui.Row().Style(s.Padding(4)).Children(func() {
		components.Accordion(specs, func(i int) {
			body(items[i].content)
		}).Style(s.Width(512))
	})
}
