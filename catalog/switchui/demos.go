package switchui

import (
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

func Demo(c *ui.Context) {
	row := ui.Row(c).Gap(8).AlignItems(ui.Center)
	on := ui.Local(row, "on", func() bool { return false })
	row.Children(func() {
		track := components.Switch(c, on, components.SwitchProps{Title: "Airplane Mode"})
		components.LabelFor(components.Label(c, "Airplane Mode", components.LabelProps{}), track)
	})
}

// Small is retained for existing links to the old single-size example.
func Small(c *ui.Context) {
	row := ui.Row(c).Gap(8).AlignItems(ui.Center)
	on := ui.Local(row, "on", func() bool { return false })
	row.Children(func() {
		track := components.Switch(c, on, components.SwitchProps{Size: components.SwitchSmall, Title: "Notifications"})
		components.LabelFor(components.Label(c, "Notifications", components.LabelProps{}), track)
	})
}

// previewWidth respects both the official max-width and the catalog padding.
func previewWidth(c *ui.Context, maxWidth float32) float32 {
	w, _ := c.Size()
	return min(maxWidth, max(1, w-40))
}

func Description(c *ui.Context) {
	root := ui.Column(c).Width(previewWidth(c, 384))
	on := ui.Local(root, "on", func() bool { return false })
	root.Children(func() { described(c, on, shareLabel, shareDescription, false) })
}

func Invalid(c *ui.Context) {
	root := ui.Column(c).Width(previewWidth(c, 384))
	on := ui.Local(root, "on", func() bool { return false })
	root.Children(func() {
		described(c, on, "Accept terms and conditions", "You must accept the terms and conditions to continue.", true)
	})
}

func described(c *ui.Context, on *bool, title, description string, invalid bool) {
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
		var label, desc ui.Element
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			label = components.FieldLabel(c, title, false)
			if invalid {
				label.TextColor(theme.TokensOf(c).Destructive)
			}
			desc = descriptionText(c, description)
		})
		control := components.Switch(c, on, components.SwitchProps{Title: title, Invalid: invalid}).Shrink(0)
		control.DescribedBy(desc)
		components.LabelFor(label, control)
	})
}

func ChoiceCard(c *ui.Context) {
	group := ui.Column(c).Width(previewWidth(c, 384)).Gap(20)
	share := ui.Local(group, "share", func() bool { return false })
	notifications := ui.Local(group, "notifications", func() bool { return true })
	group.Children(func() {
		choiceCard(c, share, shareLabel, shareDescription)
		choiceCard(c, notifications, notifyLabel, notifyDescription)
	})
}

func choiceCard(c *ui.Context, on *bool, title, description string) {
	tk := theme.TokensOf(c)
	border, background := tk.Border, tk.Background
	if *on {
		opacity, edge := float32(0.05), float32(0.3)
		if tk.Dark {
			opacity, edge = 0.1, 0.2
		}
		border = theme.Over(tk.Background, tk.Primary.Alpha(edge))
		background = theme.Over(tk.Background, tk.Primary.Alpha(opacity))
	}
	card := ui.Row(c).FillWidth().Gap(8).Padding(10).AlignItems(ui.Start).
		Radius(tk.Radius).Border(1, border).Background(background).Cursor(ui.CursorPointer).Label(title)
	var control, desc ui.Element
	card.Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			components.FieldTitle(c, title)
			desc = descriptionText(c, description)
		})
		control = components.Switch(c, on, components.SwitchProps{Title: title}).Shrink(0)
	})
	control.DescribedBy(desc)
	if control.FocusVisible() {
		// In a choice card, the field label carries the focus ring instead
		// of showing a second ring around the switch.
		control.Border(1, ui.Transparent).Shadow(0, 0, 0, 0, ui.Transparent)
		card.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	} else if card.Hovered() {
		card.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
	}
	// Binding the card, rather than a click handler, avoids double toggles when
	// the switch itself is clicked and preserves label-to-control activation.
	components.LabelFor(card, control)
}

func descriptionText(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(14).LineHeight(1.5).TextColor(theme.TokensOf(c).MutedForeground)
}

func Disabled(c *ui.Context) {
	row := ui.Row(c).Gap(8).AlignItems(ui.Center)
	on := ui.Local(row, "on", func() bool { return false })
	row.Children(func() {
		control := components.Switch(c, on, components.SwitchProps{Title: "Disabled", Disabled: true})
		components.LabelFor(components.Label(c, "Disabled", components.LabelProps{Disabled: true}), control)
	})
}

func Sizes(c *ui.Context) {
	group := ui.Column(c).Width(previewWidth(c, 160)).Gap(16)
	small := ui.Local(group, "small", func() bool { return false })
	normal := ui.Local(group, "default", func() bool { return false })
	group.Children(func() {
		sizeRow(c, small, "Small", components.SwitchSmall)
		sizeRow(c, normal, "Default", components.SwitchDefault)
	})
}

func sizeRow(c *ui.Context, on *bool, title string, size components.SwitchSize) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		control := components.Switch(c, on, components.SwitchProps{Size: size, Title: title})
		components.LabelFor(components.FieldLabel(c, title, false), control)
	})
}

func RTL(c *ui.Context) {
	root := ui.Column(c).Fill()
	on := ui.Local(root, "on", func() bool { return false })
	language := ui.Local(root, "language", func() string { return "Arabic (العربية)" })
	root.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, language, components.SelectProps{
					Options: []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}, Width: 144, Title: "Language",
				})
			})
		dir := components.DirectionRightToLeft
		title, description := "المشاركة عبر الأجهزة", "يتم مشاركة التركيز عبر الأجهزة، ويتم إيقاف تشغيله عند مغادرة التطبيق."
		switch *language {
		case "English":
			dir, title, description = components.DirectionLeftToRight, shareLabel, shareDescription
		case "Hebrew (עברית)":
			title, description = "שיתוף בין מכשירים", "המיקוד משותף בין מכשירים, וכבה כשאתה עוזב את האפליקציה."
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Children(func() {
				ui.Column(c).Width(previewWidth(c, 384)).Children(func() {
					described(c, on, title, description, false)
				})
			})
		}).FillWidth().Grow(1)
	})
}
