package dropdownmenu

import "github.com/egoist/mygo/ui"

func Checkboxes() {
	b := button("Open")
	s := appearance{status: ui.NewSignal(true), activity: ui.NewSignal(false), panel: ui.NewSignal(false)}
	show(b, 160, false, heading("Appearance"),
		toggle("Status Bar", s.status, nil, false),
		toggle("Activity Bar", s.activity, nil, true),
		toggle("Panel", s.panel, nil, false))
}

type appearance struct{ status, activity, panel *ui.Signal[bool] }

type notifications struct{ email, sms, push *ui.Signal[bool] }

func CheckboxesIcons() {
	b := button("Notifications")
	s := notifications{email: ui.NewSignal(true), sms: ui.NewSignal(false), push: ui.NewSignal(true)}
	show(b, 192, false, heading("Notification Preferences"),
		toggle("Email notifications", s.email, mail, false),
		toggle("SMS notifications", s.sms, message, false),
		toggle("Push notifications", s.push, bell, false))
}

func RadioGroup() {
	b := button("Open")
	s := ui.NewSignal("bottom")
	show(b, 128, false, heading("Panel Position"),
		radio("Top", "top", s, nil),
		radio("Bottom", "bottom", s, nil),
		radio("Right", "right", s, nil))
}

func RadioIcons() {
	b := button("Payment Method")
	s := ui.NewSignal("card")
	show(b, 224, false, heading("Select Payment Method"),
		radio("Credit Card", "card", s, card),
		radio("PayPal", "paypal", s, wallet),
		radio("Bank Transfer", "bank", s, bank))
}
