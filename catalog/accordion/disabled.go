package accordion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	disabledHistory = ui.NewSignal(false)
	disabledPremium = ui.NewSignal(false)
	disabledEmail   = ui.NewSignal(false)
)

// Disabled shows a single disabled section between two working ones: the
// disabled item takes no input and dims, as shadcn's disabled AccordionItem.
func Disabled() {
	items := []struct {
		title    string
		open     *ui.Signal[bool]
		disabled bool
		content  string
	}{
		{
			title:   "Can I access my account history?",
			open:    disabledHistory,
			content: "Yes, you can view your complete account history including all transactions, plan changes, and support tickets in the Account History section of your dashboard.",
		},
		{
			title:    "Premium feature information",
			open:     disabledPremium,
			disabled: true,
			content:  "This section contains information about premium features. Upgrade your plan to access this content.",
		},
		{
			title:   "How do I update my email address?",
			open:    disabledEmail,
			content: "You can update your email address in your account settings. You'll receive a verification email at your new address to confirm the change.",
		},
	}
	specs := make([]components.AccordionItem, len(items))
	for i, it := range items {
		specs[i] = components.AccordionItem{Title: it.title, Open: it.open, Disabled: it.disabled}
	}
	ui.Row().Style(s.Padding(4)).Children(func() {
		components.AccordionSingle(specs, func(i int) {
			if items[i].content != "" {
				body(items[i].content)
			}
		}).Style(s.Width(512))
	})
}
