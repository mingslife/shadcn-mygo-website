package field

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	username      = ui.NewSignal("")
	password      = ui.NewSignal("")
	feedback      = ui.NewSignal("")
	department    = ui.NewSignal("")
	street        = ui.NewSignal("")
	city          = ui.NewSignal("")
	zip           = ui.NewSignal("")
	low           = ui.NewSignal(200.0)
	high          = ui.NewSignal(800.0)
	desktop       = [4]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)}
	syncFolders   = ui.NewSignal(true)
	plan          = ui.NewSignal("monthly")
	environment   = ui.NewSignal("kubernetes")
	twoFactor     = ui.NewSignal(false)
	responses     = ui.NewSignal(true)
	pushTasks     = ui.NewSignal(false)
	emailTasks    = ui.NewSignal(false)
	profileName   = ui.NewSignal("")
	profileResult = ui.NewSignal("")
)

func Input() {
	ui.Column().Style(s.Width(previewWidth(320)), s.Gap(20)).Children(func() {
		textField("Username", "Choose a unique username for your account.", "Max Leiter", username, false)
		components.FieldRoot(components.FieldVertical, func() {
			label := components.FieldLabel("Password", false)
			description := components.FieldDescription("Must be at least 8 characters long.", false).Style(s.MarginTop(-4))
			input := components.Input(password, components.InputProps{Placeholder: "••••••••", Password: true}).Style(s.Width(s.Fill))
			components.LabelFor(label, input)
			input.DescribedBy(description)
		})
	})
}

func Textarea() {
	components.Field(components.FieldProps{Label: "Feedback", Description: "Share your thoughts about our service."}, func() ui.Element {
		return components.Textarea(feedback, components.TextareaProps{Placeholder: "Your feedback helps us improve...", MinRows: 4})
	}).Style(s.Width(previewWidth(320)))
}

func Select() {
	components.Field(components.FieldProps{Label: "Department", Description: "Select your department or area of work."}, func() ui.Element {
		return components.Select(department, components.SelectProps{
			Options:     []string{"Engineering", "Design", "Marketing", "Sales", "Customer Support", "Human Resources", "Finance", "Operations"},
			Placeholder: "Choose department", Title: "Department",
		}).Style(s.Width(s.Fill)).Style(s.MinWidth(0))
	}).Style(s.Width(previewWidth(320)))
}

func Slider() {
	ui.Column().Style(s.Width(previewWidth(320)), s.Gap(8)).Children(func() {
		components.Label("Price Range", components.LabelProps{})
		ui.Dynamic(func() {
			helper(fmt.Sprintf("Set your budget range ($%.0f - $%.0f).", low.Get(), high.Get()))
		})
		// RangeSlider supplies two keyboard-accessible thumbs and snaps to
		// steps; replace only its default drawing with the shadcn look.
		tk := theme.TokensOf()
		knobWidth := ui.Current().Theme().Space(5)
		rtl := components.DirectionRTL()
		rangeSlider := ui.RangeSlider(low, high, 0, 1000, 10).
			Style(s.Width(s.Fill), s.Height(20), s.Cursor(s.CursorPointer)).Label("Price Range")
		focused := ui.NewSignal(false)
		ui.Watch(func() bool { return rangeSlider.FocusWithin() }, func(on, _ bool) {
			focused.Set(on)
			rangeSlider.Repaint()
		})
		rangeSlider.Draw(func(p *ui.Painter, r ui.Rect) {
			start, end := float32(low.Peek()/1000), float32(high.Peek()/1000)
			if rtl {
				start, end = 1-end, 1-start
			}
			x0 := r.X + knobWidth/2 + max(0, r.W-knobWidth)*start
			x1 := r.X + knobWidth/2 + max(0, r.W-knobWidth)*end
			y := r.Y + r.H/2
			track := ui.Rect{X: r.X, Y: y - 2, W: r.W, H: 4}
			p.Fill(track, tk.Muted, 2)
			if x1 > x0 {
				p.Fill(ui.Rect{X: x0, Y: track.Y, W: x1 - x0, H: track.H}, tk.Primary, 2)
			}
			for _, x := range []float32{x0, x1} {
				thumb := ui.Rect{X: x - 8, Y: y - 8, W: 16, H: 16}
				if focused.Get() {
					p.FocusRing(ui.Rect{X: thumb.X - 1, Y: thumb.Y - 1, W: 18, H: 18}, 999)
				}
				p.Fill(thumb, s.RGB(255, 255, 255), 8)
				p.Border(thumb, tk.Primary, 1.5, 8)
			}
		})
	})
}

func Fieldset() {
	width := previewWidth(384)
	fieldSet("Address Information", "We need your address to deliver your order.", false, func() {
		textField("Street Address", "", "123 Main St", street, false)
		if width < 260 {
			textField("City", "", "New York", city, false)
			textField("Postal Code", "", "90502", zip, false)
		} else {
			ui.Row().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() { textField("City", "", "New York", city, false) })
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() { textField("Postal Code", "", "90502", zip, false) })
			})
		}
	}).Style(s.Width(width))
}

func Checkbox() {
	ui.Column().Style(s.Width(previewWidth(320)), s.Gap(20)).Children(func() {
		fieldSet("Show these items on the desktop", "Select the items you want to show on the desktop.", true, func() {
			ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
				for i, label := range []string{"Hard disks", "External disks", "CDs, DVDs, and iPods", "Connected servers"} {
					components.CheckboxWith(desktop[i], components.CheckboxLabelProps{Label: label, Normal: true}, components.CheckboxProps{Title: label})
				}
			})
		})
		components.Separator(components.SeparatorHorizontal)
		components.CheckboxWith(syncFolders, components.CheckboxLabelProps{
			Label:       "Sync Desktop & Documents folders",
			Description: "Your Desktop & Documents folders are being synced with iCloud Drive. You can access them from other devices.",
		}, components.CheckboxProps{Title: "Sync Desktop & Documents folders"})
	})
}

func Radio() {
	fieldSet("Subscription Plan", "Yearly and lifetime plans offer significant savings.", true, func() {
		components.RadioGroup(func() {
			components.RadioGroupItemWithLabelWeight(plan, "monthly", "Monthly ($9.99/month)", components.RadioGroupProps{}, 400)
			components.RadioGroupItemWithLabelWeight(plan, "yearly", "Yearly ($99.99/year)", components.RadioGroupProps{}, 400)
			components.RadioGroupItemWithLabelWeight(plan, "lifetime", "Lifetime ($299.99)", components.RadioGroupProps{}, 400)
		}).Label("Subscription Plan")
	}).Style(s.Width(previewWidth(320)))
}

func Switch() {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		label := components.Label("Multi-factor authentication", components.LabelProps{})
		control := components.Switch(twoFactor, components.SwitchProps{Title: "Multi-factor authentication"})
		components.LabelFor(label, control)
	})
}

func ChoiceCard() {
	fieldSet("Compute Environment", "Select the compute environment for your cluster.", true, func() {
		ui.Dynamic(func() {
			components.RadioGroup(func() {
				for _, item := range []struct{ value, label, description string }{
					{"kubernetes", "Kubernetes", "Run GPU workloads on a K8s cluster."},
					{"vm", "Virtual Machine", "Access a cluster to run GPU workloads."},
				} {
					item := item
					tk := theme.TokensOf()
					selected := environment.Get() == item.value
					background := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })
					border := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })
					if selected {
						background = theme.Adaptive(func(t *theme.Tokens) s.Color {
							tint := float32(0.05)
							if t.Dark {
								tint = 0.1
							}
							return theme.Over(t.Background, t.Primary.Alpha(tint))
						})
						border = theme.Adaptive(func(t *theme.Tokens) s.Color {
							edge := float32(0.3)
							if t.Dark {
								edge = 0.2
							}
							return theme.Over(t.Background, t.Primary.Alpha(edge))
						})
					}
					card := ui.Row().Style(
						s.Width(previewWidth(320)), s.Padding(10), s.Gap(8), s.Align(s.Start), s.Radius(tk.Radius),
						s.BorderWidth(1), s.BorderColor(border), s.Background(background), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))),
						s.FocusWithin(s.BorderWidth(1), s.BorderColor(tk.Ring), s.Shadow(s.BoxShadow{Spread: 3, Color: tk.Ring.Alpha(0.5)})),
					)
					var title, description ui.Element
					card.Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
							title = ui.Text(item.label).Style(s.FontSize(14), s.FontWeight(500), s.LineHeight(1.375), s.TextColor(tk.Foreground))
							description = ui.Text(item.description).Style(s.FontSize(14), s.FontWeight(400), s.LineHeight(1.5), s.TextColor(tk.MutedForeground))
						})
						control := components.RadioGroupControl(environment, item.value, components.RadioGroupProps{}).Style(s.MarginTop(1))
						control.LabelledBy(title).DescribedBy(description)
					})
					card.OnClick(func() { environment.Set(item.value) })
				}
			}).Label("Compute Environment")
		})
	}).Style(s.Width(previewWidth(320)))
}

func Group() {
	ui.Column().Style(s.Width(previewWidth(320)), s.Gap(20)).Children(func() {
		fieldSet("Responses", "Get notified when ChatGPT responds to requests that take time, like research or image generation.", true, func() {
			components.CheckboxWith(responses, components.CheckboxLabelProps{Label: "Push notifications", Normal: true}, components.CheckboxProps{Title: "Push notifications", Disabled: true})
		})
		components.Separator(components.SeparatorHorizontal)
		tasks := ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Role(ui.RoleGroup).Label("Tasks")
		tasks.Children(func() {
			ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
				components.FieldTitle("Tasks").Style(s.FixedLineHeight(20))
				description := ui.RichText(func() {
					ui.Text("Get notified when tasks you've created have updates. ")
					ui.ButtonBase().Role(ui.RoleLink).Style(s.Cursor(s.CursorPointer)).OnClick(func() {}).Children(func() {
						ui.Text("Manage tasks").Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground), s.Underline(true), s.UnderlineOffset(4))
					})
				}).Style(s.FontSize(14), s.LineHeight(1.5), s.TextColor(theme.TokensOf().MutedForeground))
				tasks.DescribedBy(description)
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				components.CheckboxWith(pushTasks, components.CheckboxLabelProps{Label: "Push notifications", Normal: true}, components.CheckboxProps{Title: "Push task notifications"})
				components.CheckboxWith(emailTasks, components.CheckboxLabelProps{Label: "Email notifications", Normal: true}, components.CheckboxProps{Title: "Email task notifications"})
			})
		})
	})
}

func Responsive() {
	width := previewWidth(512)
	fieldSet("Profile", "Fill in your profile information.", false, func() {
		orientation := components.FieldResponsive(width, 448)
		components.FieldRoot(orientation, func() {
			var label, description ui.Element
			components.FieldContent(func() {
				label = components.FieldLabel("Name", false)
				description = components.FieldDescription("Provide your full name for identification", false)
			})
			input := components.Input(profileName, components.InputProps{Placeholder: "Evil Rabbit"}).Style(s.MinWidth(0))
			if width < 448 {
				input.Style(s.Width(s.Fill))
			} else {
				input.Style(s.Width(200))
			}
			components.LabelFor(label, input)
			input.DescribedBy(description)
		})
		buttons := func() {
			submit := components.Button("Submit", components.ButtonProps{}).OnClick(func() {
				if profileName.Peek() == "" {
					profileResult.Set("Please enter your name.")
				} else {
					profileResult.Set("Profile submitted.")
				}
			})
			cancel := components.Button("Cancel", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
				profileName.Set("")
				profileResult.Set("")
			})
			if width < 448 {
				submit.Style(s.Width(s.Fill))
				cancel.Style(s.Width(s.Fill))
			}
		}
		if width < 448 {
			ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
				buttons()
			})
		} else {
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(buttons)
		}
		ui.Dynamic(func() {
			if msg := profileResult.Get(); msg != "" {
				helper(msg)
			}
		})
	}).Style(s.Width(width))
}
