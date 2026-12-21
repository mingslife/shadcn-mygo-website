package dropdownmenu

import "github.com/egoist/mygo/ui"

func Checkboxes(c *ui.Context) {
	b := button(c, "Open")
	s := ui.Local(b, "appearance", func() appearance { return appearance{status: true} })
	show(c, b, 160, false, heading("Appearance"),
		toggle("Status Bar", &s.status, nil, false),
		toggle("Activity Bar", &s.activity, nil, true),
		toggle("Panel", &s.panel, nil, false))
}

type appearance struct{ status, activity, panel bool }

type notifications struct{ email, sms, push bool }

func CheckboxesIcons(c *ui.Context) {
	b := button(c, "Notifications")
	s := ui.Local(b, "notifications", func() notifications { return notifications{email: true, push: true} })
	show(c, b, 192, false, heading("Notification Preferences"),
		toggle("Email notifications", &s.email, mail, false),
		toggle("SMS notifications", &s.sms, message, false),
		toggle("Push notifications", &s.push, bell, false))
}

func RadioGroup(c *ui.Context) {
	b := button(c, "Open")
	s := ui.Local(b, "position", func() string { return "bottom" })
	show(c, b, 128, false, heading("Panel Position"),
		radio("Top", "top", s, nil),
		radio("Bottom", "bottom", s, nil),
		radio("Right", "right", s, nil))
}

func RadioIcons(c *ui.Context) {
	b := button(c, "Payment Method")
	s := ui.Local(b, "payment", func() string { return "card" })
	show(c, b, 224, false, heading("Select Payment Method"),
		radio("Credit Card", "card", s, card),
		radio("PayPal", "paypal", s, wallet),
		radio("Bank Transfer", "bank", s, bank))
}
