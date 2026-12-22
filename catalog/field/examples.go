package field

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var username, password, feedback, department string
var street, city, zip string
var low, high = 200.0, 800.0
var desktop [4]bool
var syncFolders = true
var plan = "monthly"
var environment = "kubernetes"
var twoFactor bool
var responses = true
var pushTasks, emailTasks bool
var profileName, profileResult string

func Input(c *ui.Context) {
	ui.Column(c).Width(previewWidth(c, 320)).Gap(16).Children(func() {
		textField(c, "Username", "Choose a unique username for your account.", "Max Leiter", &username, false)
		components.Field(c, components.FieldProps{Label: "Password", Description: "Must be at least 8 characters long."}, func() ui.Element {
			return components.Input(c, &password, components.InputProps{Placeholder: "••••••••"}).Password()
		})
	})
}

func Textarea(c *ui.Context) {
	components.Field(c, components.FieldProps{Label: "Feedback", Description: "Share your thoughts about our service."}, func() ui.Element {
		return components.Textarea(c, &feedback, components.TextareaProps{Placeholder: "Your feedback helps us improve...", MinRows: 4})
	}).Width(previewWidth(c, 320))
}

func Select(c *ui.Context) {
	components.Field(c, components.FieldProps{Label: "Department", Description: "Select your department or area of work."}, func() ui.Element {
		return components.Select(c, &department, components.SelectProps{
			Options:     []string{"Engineering", "Design", "Marketing", "Sales", "Customer Support", "Human Resources", "Finance", "Operations"},
			Placeholder: "Choose department", Title: "Department",
		}).FillWidth().MinWidth(0)
	}).Width(previewWidth(c, 320))
}

func Slider(c *ui.Context) {
	ui.Column(c).Width(previewWidth(c, 320)).Gap(8).Children(func() {
		components.Label(c, "Price Range", components.LabelProps{})
		helper(c, fmt.Sprintf("Set your budget range ($%.0f - $%.0f).", low, high))
		// RangeSlider supplies two keyboard-accessible thumbs and snaps to
		// steps; replace only its default drawing with the shadcn look.
		tk := theme.TokensOf(c)
		knobWidth := c.Theme().Space(5)
		rtl := components.DirectionRTL(c)
		rangeSlider := ui.RangeSlider(c, &low, &high, 0, 1000, 10).
			FillWidth().Height(20).Label("Price Range").Cursor(ui.CursorPointer)
		focused := rangeSlider.FocusWithin()
		rangeSlider.Draw(func(p *ui.Painter, r ui.Rect) {
			start, end := float32(low/1000), float32(high/1000)
			if rtl {
				start, end = 1-end, 1-start
			}
			x0 := r.X + knobWidth/2 + max(0, r.W-knobWidth)*start
			x1 := r.X + knobWidth/2 + max(0, r.W-knobWidth)*end
			y := r.Y + r.H/2
			p.Fill(ui.Rect{X: r.X, Y: y - 2, W: r.W, H: 4}, tk.Muted, 2)
			p.Fill(ui.Rect{X: x0, Y: y - 2, W: x1 - x0, H: 4}, tk.Primary, 2)
			for _, x := range []float32{x0, x1} {
				thumb := ui.Rect{X: x - 8, Y: y - 8, W: 16, H: 16}
				if focused {
					p.FocusRing(ui.Rect{X: thumb.X - 1, Y: thumb.Y - 1, W: 18, H: 18}, [4]float32{999, 999, 999, 999})
				}
				p.Fill(thumb, tk.Background, 8)
				p.Stroke(thumb, tk.Primary, 8, 1.5)
			}
		})
	})
}

func Fieldset(c *ui.Context) {
	width := previewWidth(c, 384)
	fieldSet(c, "Address Information", "We need your address to deliver your order.", false, func() {
		textField(c, "Street Address", "", "123 Main St", &street, false)
		if width < 260 {
			textField(c, "City", "", "New York", &city, false)
			textField(c, "Postal Code", "", "90502", &zip, false)
		} else {
			ui.Row(c).Gap(16).FillWidth().Children(func() {
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(func() { textField(c, "City", "", "New York", &city, false) })
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(func() { textField(c, "Postal Code", "", "90502", &zip, false) })
			})
		}
	}).Width(width)
}

func Checkbox(c *ui.Context) {
	ui.Column(c).Width(previewWidth(c, 320)).Gap(20).Children(func() {
		fieldSet(c, "Show these items on the desktop", "Select the items you want to show on the desktop.", true, func() {
			ui.Column(c).Gap(12).FillWidth().Children(func() {
				for i, label := range []string{"Hard disks", "External disks", "CDs, DVDs, and iPods", "Connected servers"} {
					components.CheckboxWith(c, &desktop[i], components.CheckboxLabelProps{Label: label, Normal: true}, components.CheckboxProps{Title: label})
				}
			})
		})
		components.Separator(c, components.SeparatorHorizontal)
		components.CheckboxWith(c, &syncFolders, components.CheckboxLabelProps{
			Label:       "Sync Desktop & Documents folders",
			Description: "Your Desktop & Documents folders are being synced with iCloud Drive. You can access them from other devices.",
		}, components.CheckboxProps{Title: "Sync Desktop & Documents folders"})
	})
}

func Radio(c *ui.Context) {
	fieldSet(c, "Subscription Plan", "Yearly and lifetime plans offer significant savings.", true, func() {
		components.RadioGroup(c, func() {
			components.RadioGroupItemWithLabelWeight(c, &plan, "monthly", "Monthly ($9.99/month)", components.RadioGroupProps{}, 400)
			components.RadioGroupItemWithLabelWeight(c, &plan, "yearly", "Yearly ($99.99/year)", components.RadioGroupProps{}, 400)
			components.RadioGroupItemWithLabelWeight(c, &plan, "lifetime", "Lifetime ($299.99)", components.RadioGroupProps{}, 400)
		}).Label("Subscription Plan")
	}).Width(previewWidth(c, 320))
}

func Switch(c *ui.Context) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		label := components.Label(c, "Multi-factor authentication", components.LabelProps{})
		control := components.Switch(c, &twoFactor, components.SwitchProps{Title: "Multi-factor authentication"})
		components.LabelFor(label, control)
	})
}

func ChoiceCard(c *ui.Context) {
	fieldSet(c, "Compute Environment", "Select the compute environment for your cluster.", true, func() {
		components.RadioGroup(c, func() {
			for _, item := range []struct{ value, label, description string }{
				{"kubernetes", "Kubernetes", "Run GPU workloads on a K8s cluster."},
				{"vm", "Virtual Machine", "Access a cluster to run GPU workloads."},
			} {
				item := item
				tk := theme.TokensOf(c)
				selected := environment == item.value
				background, border := tk.Background, tk.Border
				if selected {
					tint, edge := float32(0.05), float32(0.3)
					if tk.Dark {
						tint, edge = 0.1, 0.2
					}
					background = theme.Over(tk.Background, tk.Primary.Alpha(tint))
					border = theme.Over(tk.Background, tk.Primary.Alpha(edge))
				}
				card := ui.Row(c).Width(previewWidth(c, 320)).Padding(10).Gap(8).
					AlignItems(ui.Start).Radius(tk.Radius).Border(1, border).Background(background).
					Cursor(ui.CursorPointer)
				var control, title, description ui.Element
				card.Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						title = ui.Text(c, item.label).FontSize(14).FontWeight(500).
							LineHeight(1.375).TextColor(tk.Foreground)
						description = ui.Text(c, item.description).FontSize(14).FontWeight(400).
							LineHeight(1.5).TextColor(tk.MutedForeground)
					})
					control = components.RadioGroupControl(c, &environment, item.value, components.RadioGroupProps{}).MarginTop(1)
				})
				control.LabelledBy(title).DescribedBy(description)
				if !selected && card.Hovered() {
					card.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
				}
				if control.FocusVisible() {
					card.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
				}
				card.OnClick(func() { environment = item.value })
			}
		}).Label("Compute Environment")
	}).Width(previewWidth(c, 320))
}

func Group(c *ui.Context) {
	ui.Column(c).Width(previewWidth(c, 320)).Gap(20).Children(func() {
		fieldSet(c, "Responses", "Get notified when ChatGPT responds to requests that take time, like research or image generation.", true, func() {
			components.CheckboxWith(c, &responses, components.CheckboxLabelProps{Label: "Push notifications", Normal: true}, components.CheckboxProps{Title: "Push notifications", Disabled: true})
		})
		components.Separator(c, components.SeparatorHorizontal)
		fieldSet(c, "Tasks", "Get notified when tasks you've created have updates. Manage tasks", true, func() {
			components.CheckboxWith(c, &pushTasks, components.CheckboxLabelProps{Label: "Push notifications", Normal: true}, components.CheckboxProps{Title: "Push task notifications"})
			components.CheckboxWith(c, &emailTasks, components.CheckboxLabelProps{Label: "Email notifications", Normal: true}, components.CheckboxProps{Title: "Email task notifications"})
		})
	})
}

func Responsive(c *ui.Context) {
	width := previewWidth(c, 512)
	fieldSet(c, "Profile", "Fill in your profile information.", false, func() {
		if width < 400 {
			textField(c, "Name", "Provide your full name for identification", "Evil Rabbit", &profileName, true)
		} else {
			ui.Row(c).Gap(16).FillWidth().AlignItems(ui.Center).Children(func() {
				var label ui.Element
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
					label = components.Label(c, "Name", components.LabelProps{})
					helper(c, "Provide your full name for identification")
				})
				input := components.Input(c, &profileName, components.InputProps{Placeholder: "Evil Rabbit"}).Grow(1).Basis(0).MinWidth(0)
				components.LabelFor(label, input)
			})
		}
		ui.Row(c).Gap(8).Wrap().Children(func() {
			components.Button(c, "Submit", components.ButtonProps{}).OnClick(func() {
				if profileName == "" {
					profileResult = "Please enter your name."
				} else {
					profileResult = "Profile submitted."
				}
			})
			components.Button(c, "Cancel", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
				profileName, profileResult = "", ""
			})
		})
		if profileResult != "" {
			helper(c, profileResult)
		}
	}).Width(width)
}
