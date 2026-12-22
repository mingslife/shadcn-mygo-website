package drawer

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var deliveryTimes = []struct{ label, description string }{
	{"Standard delivery", "25–35 min · Driver assigned now"},
	{"5:00 PM – 5:15 PM", "Prep starts at 4:45 PM"},
	{"5:30 PM – 5:45 PM", "Good if you're heading home"},
	{"6:00 PM – 6:15 PM", "Most popular · High demand"},
	{"6:30 PM – 6:45 PM", "Last slot before kitchen closes"},
}

func Demo() {
	trigger := components.Button("Open Drawer", components.ButtonProps{Variant: components.ButtonSecondary}).Style(style.Radius(999))
	open := ui.NewSignal(false)
	choice := ui.NewSignal(deliveryTimes[0].label)
	trigger.OnClick(func() { open.Set(true) })
	p := responsiveDrawer("Pick a delivery time")
	components.Drawer(open, p, func() {
		components.DrawerHeader(p.Title, "We'll prepare your order as soon as possible.")
		ui.ScrollView().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(16)).Scrollbars(false).Children(func() {
			ui.Dynamic(func() {
				components.RadioGroup(func() {
					for i, time := range deliveryTimes {
						deliveryOption(choice, time.label, time.description, i == 0)
					}
				}).Style(style.Width(style.Fill)).Style(style.Align(style.Stretch))
			})
		})
		components.DrawerFooter(func() {
			components.Button("Confirm Delivery Time", components.ButtonProps{}).Style(style.Radius(999)).OnClick(func() {
				open.Set(false)
				components.ToastShow("Delivery time confirmed", choice.Peek())
			})
			closeButton(open, "Cancel", components.ButtonOutline)
		})
	})
	components.ToastHost()
}

func deliveryOption(selected *ui.Signal[string], title, description string, fastest bool) {
	tk := theme.TokensOf()
	on := selected.Get() == title
	row := ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(8), style.Padding(10), style.Radius(tk.Radius), style.BorderWidth(1), style.BorderColor(tk.Border), style.Cursor(style.CursorPointer))
	if on {
		row.Style(style.BorderWidth(1), style.BorderColor(tk.Primary)).Style(style.Background(tk.Muted.Alpha(.4)))
	}
	row.OnClick(func() {
		selected.Set(title)
	})
	row.Children(func() {
		var label ui.Element
		ui.Column().Style(style.Grow(1), style.Gap(4)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
				label = ui.Text(title).Style(style.FontSize(14), style.FontWeight(500))
				if fastest {
					components.Badge("Fastest", components.BadgeProps{Variant: components.BadgeSecondary})
				}
			})
			ui.Text(description).Style(style.FontSize(13), style.TextColor(tk.MutedForeground))
		})
		circle := ui.RadioBase(selected, title).Style(style.Width(16), style.Height(16), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.BorderWidth(1), style.BorderColor(tk.Input), style.Cursor(style.CursorPointer)).LabelledBy(label)
		if on {
			circle.Style(style.BorderWidth(1), style.BorderColor(tk.Primary)).Children(func() {
				ui.Box().Style(style.Width(8), style.Height(8), style.Radius(999), style.Background(tk.Primary))
			})
		}
	})
}
