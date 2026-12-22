package dropdownmenu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	show(c, button(c, "Open"), 160, false,
		heading("My Account"), command("Profile", "⇧⌘P", nil), command("Billing", "⌘B", nil), command("Settings", "⌘S", nil),
		rule, action("Team", nil),
		sub("Invite users", nil, action("Email", nil), action("Message", nil), rule, action("More...", nil)),
		command("New Team", "⌘+T", nil), rule, action("GitHub", nil), action("Support", nil),
		entry{label: "API", props: components.DropdownMenuItemProps{Disabled: true}},
		rule, command("Log out", "⇧⌘Q", nil))
}

func Basic(c *ui.Context) {
	show(c, button(c, "Open"), 128, false,
		heading("My Account"), action("Profile", nil), action("Billing", nil), action("Settings", nil), rule,
		action("GitHub", nil), action("Support", nil), entry{label: "API", props: components.DropdownMenuItemProps{Disabled: true}})
}

func Submenu(c *ui.Context) {
	show(c, button(c, "Open"), 144, false,
		action("Team", nil), invitations("Invite users", "Email", "Message", "More options", "Calendly", "Slack", "Webhook", "Advanced..."),
		command("New Team", "⌘+T", nil))
}

func Shortcuts(c *ui.Context) {
	show(c, button(c, "Open"), 144, false,
		heading("My Account"), command("Profile", "⇧⌘P", nil), command("Billing", "⌘B", nil),
		command("Settings", "⌘S", nil), rule, command("Log out", "⇧⌘Q", nil))
}

func WithIcons(c *ui.Context) {
	show(c, button(c, "Open"), 128, false,
		action("Profile", user), action("Billing", card), action("Settings", settings), rule, danger("Log out", "", logout))
}

func Destructive(c *ui.Context) {
	show(c, button(c, "Actions"), 128, false,
		action("Edit", edit), action("Share", share), rule, danger("Delete", "", trash))
}

func invitations(invite, email, msg, deeper, calendar, chat, webhook, advanced string) entry {
	return sub(invite, nil, action(email, nil), action(msg, nil),
		sub(deeper, nil, action(calendar, nil), action(chat, nil), rule, action(webhook, nil)),
		rule, action(advanced, nil))
}
