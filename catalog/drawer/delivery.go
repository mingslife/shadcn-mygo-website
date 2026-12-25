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
	trigger := rheaButtonStyle(components.Button("Open Drawer", components.ButtonProps{Variant: components.ButtonSecondary}))
	open := ui.NewSignal(false)
	choice := ui.NewSignal(deliveryTimes[0].label)
	trigger.OnClick(func() { open.Set(true) })
	p := responsiveDrawer("Pick a delivery time")
	components.Drawer(open, p, func() {
		components.DrawerHeader(p.Title, "We'll prepare your order as soon as possible.")
		// The docs' body: flex-1 scroll-fade overflow-y-auto p-4.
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
			rheaButtonStyle(components.Button("Confirm Delivery Time", components.ButtonProps{})).Style(style.Height(34)).OnClick(func() {
				open.Set(false)
				components.ToastShow("Delivery time confirmed", choice.Peek())
			})
			closeButton(open, "Cancel", components.ButtonOutline)
		})
	})
	components.ToastHost()
}

// deliveryOption is the docs' RadioGroup row: a FieldLabel wrapping a
// horizontal Field (p-4, gap-3, items-start) with the title (and Fastest badge)
// over a muted description, and the rhea radio at the trailing edge.
func deliveryOption(selected *ui.Signal[string], title, description string, fastest bool) {
	tk := theme.TokensOf()
	on := selected.Get() == title
	row := ui.Row().Style(
		style.Width(style.Fill), style.NoShrink(true),
		style.Padding(16), style.Gap(12), style.Align(style.Start),
		style.Cursor(style.CursorPointer),
	)
	row.OnClick(func() {
		selected.Set(title)
	})
	row.Children(func() {
		var label ui.Element
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(4)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
				label = ui.Text(title).Style(style.SingleLine(true), style.FontSize(14), style.FontWeight(500), style.LineHeight(1.375), style.TextColor(tk.Foreground))
				if fastest {
					components.Badge("Fastest", components.BadgeProps{Variant: components.BadgeSecondary})
				}
			})
			// FieldDescription: text-sm muted leading-normal.
			ui.Text(description).Style(style.FontSize(14), style.LineHeight(1.5), style.TextColor(tk.MutedForeground))
		})
		// rhea RadioGroupItem: 16 circle, bg-input/90; checked bg-primary with
		// an 8 (10 in dark) primary-foreground dot, mt-px.
		bg := theme.Adaptive(func(t *theme.Tokens) style.Color {
			if on {
				return t.Primary
			}
			return theme.Over(t.Background, t.Input.Alpha(0.9))
		})
		circle := ui.RadioBase(selected, title).Style(
			style.Width(16), style.Height(16), style.NoShrink(true), style.MarginTop(1),
			style.Radius(999), style.Align(style.Center), style.Justify(style.Center),
			style.Cursor(style.CursorPointer), style.Background(bg),
			style.FocusVisible(style.Shadow(style.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring.Alpha(0.3) })})),
		).FocusRing(false).LabelledBy(label)
		if on {
			dot := float32(8)
			if tk.Dark {
				dot = 10
			}
			circle.Children(func() {
				ui.Box().Style(style.Width(dot), style.Height(dot), style.Radius(999), style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.PrimaryForeground })))
			})
		}
	})
}
