package switchui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

const (
	shareLabel        = "Share across devices"
	shareDescription  = "Focus is shared across devices, and turns off when you leave the app."
	notifyLabel       = "Enable notifications"
	notifyDescription = "Receive notifications when focus mode is enabled or disabled."
)

func Demo() {
	row := ui.Row().Style(s.Gap(8), s.Align(s.Center))
	on := ui.NewSignal(false)
	row.Children(func() {
		track := components.Switch(on, components.SwitchProps{Title: "Airplane Mode"})
		components.LabelFor(components.Label("Airplane Mode", components.LabelProps{}), track)
	})
}

// Small is retained for existing links to the old single-size example.
func Small() {
	row := ui.Row().Style(s.Gap(8), s.Align(s.Center))
	on := ui.NewSignal(false)
	row.Children(func() {
		track := components.Switch(on, components.SwitchProps{Size: components.SwitchSmall, Title: "Notifications"})
		components.LabelFor(components.Label("Notifications", components.LabelProps{}), track)
	})
}

// previewWidth respects both the official max-width and the catalog padding.
func previewWidth(maxWidth float32) float32 {
	w := ui.Current().Size().Get().Width
	return min(maxWidth, max(1, w-40))
}

func Description() {
	root := ui.Column().Style(s.Width(previewWidth(384)))
	on := ui.NewSignal(false)
	root.Children(func() { described(on, shareLabel, shareDescription, false) })
}

func Invalid() {
	root := ui.Column().Style(s.Width(previewWidth(384)))
	on := ui.NewSignal(false)
	root.Children(func() {
		described(on, "Accept terms and conditions", "You must accept the terms and conditions to continue.", true)
	})
}

func described(on *ui.Signal[bool], title, description string, invalid bool) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
		var label, desc ui.Element
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			label = components.FieldLabel(title, false)
			if invalid {
				label.Style(s.TextColor(theme.TokensOf().Destructive))
			}
			desc = descriptionText(description)
		})
		control := components.Switch(on, components.SwitchProps{Title: title, Invalid: invalid}).Style(s.Shrink(0))
		control.DescribedBy(desc)
		components.LabelFor(label, control)
	})
}

func ChoiceCard() {
	group := ui.Column().Style(s.Width(previewWidth(384)), s.Gap(20))
	share := ui.NewSignal(false)
	notifications := ui.NewSignal(true)
	group.Children(func() {
		choiceCard(share, shareLabel, shareDescription)
		choiceCard(notifications, notifyLabel, notifyDescription)
	})
}

func choiceCard(on *ui.Signal[bool], title, description string) {
	tk := theme.TokensOf()
	card := ui.Row().Style(
		s.Width(s.Fill), s.Gap(8), s.Padding(10), s.Align(s.Start), s.Radius(tk.Radius),
		s.BorderWidth(1), s.Cursor(s.CursorPointer),
		s.BorderColor(func() s.Color {
			if on.Get() {
				return theme.Adaptive(func(t *theme.Tokens) s.Color {
					edge := float32(0.3)
					if t.Dark {
						edge = 0.2
					}
					return theme.Over(t.Background, t.Primary.Alpha(edge))
				})
			}
			return tk.Border
		}),
		s.Background(func() s.Color {
			if on.Get() {
				return theme.Adaptive(func(t *theme.Tokens) s.Color {
					opacity := float32(0.05)
					if t.Dark {
						opacity = 0.1
					}
					return theme.Over(t.Background, t.Primary.Alpha(opacity))
				})
			}
			return tk.Background
		}),
		s.FocusWithin(
			s.BorderColor(tk.Ring),
			s.Shadow(s.BoxShadow{Spread: 3, Color: tk.Ring.Alpha(0.5)}),
		),
		s.Hover(s.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))),
	).Label(title)
	var control, desc ui.Element
	card.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			components.FieldTitle(title)
			desc = descriptionText(description)
		})
		control = components.Switch(on, components.SwitchProps{Title: title}).Style(
			s.Shrink(0),
			// In a choice card, the field label carries the focus ring instead
			// of showing a second ring around the switch.
			s.FocusVisible(
				s.BorderColor(s.Transparent),
				s.Shadow(s.BoxShadow{Color: s.Transparent}),
			),
		)
	})
	control.DescribedBy(desc)
	// Binding the card, rather than a click handler, avoids double toggles when
	// the switch itself is clicked and preserves label-to-control activation.
	components.LabelFor(card, control)
}

func descriptionText(text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(14), s.LineHeight(1.5), s.TextColor(theme.TokensOf().MutedForeground))
}

func Disabled() {
	row := ui.Row().Style(s.Gap(8), s.Align(s.Center))
	on := ui.NewSignal(false)
	row.Children(func() {
		control := components.Switch(on, components.SwitchProps{Title: "Disabled", Disabled: true})
		components.LabelFor(components.Label("Disabled", components.LabelProps{Disabled: true}), control)
	})
}

func Sizes() {
	group := ui.Column().Style(s.Width(previewWidth(160)), s.Gap(16))
	small := ui.NewSignal(false)
	normal := ui.NewSignal(false)
	group.Children(func() {
		sizeRow(small, "Small", components.SwitchSmall)
		sizeRow(normal, "Default", components.SwitchDefault)
	})
}

func sizeRow(on *ui.Signal[bool], title string, size components.SwitchSize) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		control := components.Switch(on, components.SwitchProps{Size: size, Title: title})
		components.LabelFor(components.FieldLabel(title, false), control)
	})
}

func RTL() {
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	on := ui.NewSignal(false)
	language := ui.NewSignal("Arabic (العربية)")
	root.Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(language, components.SelectProps{
					Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}, Width: 144, Title: "Language",
				})
			})
		ui.Dynamic(func() {
			dir := components.DirectionRightToLeft
			title, description := "المشاركة عبر الأجهزة", "يتم مشاركة التركيز عبر الأجهزة، ويتم إيقاف تشغيله عند مغادرة التطبيق."
			switch language.Get() {
			case "English":
				dir, title, description = components.DirectionLeftToRight, shareLabel, shareDescription
			case "Hebrew (עברית)":
				title, description = "שיתוף בין מכשירים", "המיקוד משותף בין מכשירים, וכבה כשאתה עוזב את האפליקציה."
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Column().Style(s.Width(previewWidth(384))).Children(func() {
						described(on, title, description, false)
					})
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
