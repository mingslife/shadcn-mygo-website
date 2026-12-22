package drawer

import (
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

func Demo(c *ui.Context) {
	trigger := components.Button(c, "Open Drawer", components.ButtonProps{Variant: components.ButtonSecondary}).Radius(999)
	type state struct {
		open bool
		time string
	}
	s := ui.Local(trigger, "delivery", func() state { return state{time: deliveryTimes[0].label} })
	if trigger.Clicked() {
		s.open = true
	}
	p := responsiveDrawer(c, "Pick a delivery time")
	components.Drawer(c, &s.open, p, func() {
		components.DrawerHeader(c, p.Title, "We'll prepare your order as soon as possible.")
		ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Padding(16).Scrollbars(false).Children(func() {
			components.RadioGroup(c, func() {
				for i, time := range deliveryTimes {
					deliveryOption(c, &s.time, time.label, time.description, i == 0)
				}
			}).FillWidth().AlignItems(ui.Stretch)
		})
		components.DrawerFooter(c, func() {
			if components.Button(c, "Confirm Delivery Time", components.ButtonProps{}).Radius(999).Clicked() {
				s.open = false
				components.ToastShow(c, "Delivery time confirmed", s.time)
			}
			closeButton(c, &s.open, "Cancel", components.ButtonOutline)
		})
	})
	components.ToastHost(c)
}

func deliveryOption(c *ui.Context, selected *string, title, description string, fastest bool) {
	tk := theme.TokensOf(c)
	row := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(8).Padding(10).
		Radius(tk.Radius).Border(1, tk.Border).Cursor(ui.CursorPointer)
	if row.Clicked() {
		*selected = title
	}
	on := *selected == title
	if on {
		row.Border(1, tk.Primary).Background(tk.Muted.Alpha(.4))
	}
	row.Children(func() {
		var label ui.Element
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
				label = ui.Text(c, title).FontSize(14).FontWeight(500)
				if fastest {
					components.Badge(c, "Fastest", components.BadgeProps{Variant: components.BadgeSecondary})
				}
			})
			ui.Text(c, description).FontSize(13).TextColor(tk.MutedForeground)
		})
		circle := ui.RadioBase(c, selected, title).Size(16, 16).Shrink(0).Center().
			LabelledBy(label).Radius(999).Border(1, tk.Input).Cursor(ui.CursorPointer)
		if on {
			circle.Border(1, tk.Primary).Children(func() {
				ui.Box(c).Size(8, 8).Radius(999).Background(tk.Primary)
			})
		}
	})
}
