package spinner

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// loader is lucide's LoaderIcon, the docs' custom replacement glyph.
var loader = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2v4"/><path d="m16.2 7.8 2.9-2.9"/><path d="M18 12h4"/><path d="m16.2 16.2 2.9 2.9"/><path d="M12 18v4"/><path d="m4.9 19.1 2.9-2.9"/><path d="M2 12h4"/><path d="m4.9 4.9 2.9 2.9"/></svg>`))

var arrowUp = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 7-7 7 7"/><path d="M12 19V5"/></svg>`))

var message, comment = ui.NewSignal(""), ui.NewSignal("")

// paymentItem is the docs' hero row: a spinner beside the processing title
// and the amount at the trailing edge.
func paymentItem(title, amount string) {
	tk := theme.TokensOf()
	components.Item(components.ItemProps{Variant: components.ItemMuted}, func() {
		components.ItemMedia(func() {
			components.Spinner().Style(style.TextColor(tk.Foreground))
		})
		components.ItemContent(func() {
			components.ItemTitle(title)
		})
		ui.Text(amount).Style(style.SingleLine(true), style.FontSize(14), style.NoShrink(true))
	}).Style(style.Radius(16))
}

// Demo is the docs hero: a muted item processing a payment.
func Demo() {
	ui.Column().Style(style.Width(320), style.MaxWidth(style.Percent(100)), style.Gap(16)).Children(func() {
		paymentItem("Processing payment...", "$100.00")
	})
}

// Custom replaces the arc with lucide's LoaderIcon.
func Custom() {
	tk := theme.TokensOf()
	components.SpinnerWith(loader).Style(style.TextColor(tk.Foreground))
}

// Size shows the spinner at 12, 16, 24 and 32 pixels.
func Size() {
	tk := theme.TokensOf()
	ui.Row().Style(style.Gap(24), style.Align(style.Center)).Children(func() {
		for _, s := range []float32{12, 16, 24, 32} {
			components.Spinner().Style(style.FontSize(s)).Style(style.TextColor(tk.Foreground))
		}
	})
}

// Button loads three disabled button variants.
func Button() {
	ui.Column().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
		components.Button("Loading...", components.ButtonProps{
			Size: components.ButtonSizeSM, Spinner: true, Disabled: true,
		})
		components.Button("Please wait", components.ButtonProps{
			Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Spinner: true, Disabled: true,
		})
		components.Button("Processing", components.ButtonProps{
			Variant: components.ButtonSecondary, Size: components.ButtonSizeSM, Spinner: true, Disabled: true,
		})
	})
}

// Badge syncs three badge variants.
func Badge() {
	ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
		components.Badge("Syncing", components.BadgeProps{Spinner: true})
		components.Badge("Updating", components.BadgeProps{Variant: components.BadgeSecondary, Spinner: true})
		components.Badge("Processing", components.BadgeProps{Variant: components.BadgeOutline, Spinner: true})
	})
}

// InputGroup validates a message input and a textarea.
func InputGroup() {
	ui.Column().Style(style.Width(448), style.MaxWidth(style.Percent(100)), style.Gap(16)).Children(func() {
		components.InputGroup(message, components.InputGroupProps{
			Placeholder: "Send a message...", Disabled: true,
			End: func() { components.Spinner() },
		})
		components.InputGroup(comment, components.InputGroupProps{
			Placeholder: "Send a message...", Disabled: true, Textarea: true, MinHeight: 64,
			BlockEnd: func() {
				components.Spinner()
				components.InputGroupText("Validating...")
				ui.Box().Style(style.Grow(1), style.Height(1))
				components.Button("", components.ButtonProps{
					Size: components.ButtonSizeIconSM, Icon: arrowUp, Title: "Send",
				}).Style(style.Width(28), style.Height(24)).Style(style.Radius(theme.TokensOf().Radius - 3))
			},
		})
	})
}

// Empty processes a request in an empty state with a cancel action.
func Empty() {
	components.EmptyRoot(func() {
		components.EmptyHeader(func() {
			components.EmptyMedia(components.EmptyMediaIcon, func() {
				components.Spinner()
			})
			components.EmptyTitle("Processing your request")
			components.EmptyDescription("Please wait while we process your request. Do not refresh the page.")
		})
		components.EmptyContent(func() {
			components.Button("Cancel", components.ButtonProps{
				Variant: components.ButtonOutline, Size: components.ButtonSizeSM,
			})
		})
	}).Style(style.Width(style.Fill))
}

// RTL switches the payment item between English, Arabic, and Hebrew.
func RTL() {
	choices := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	selected := ui.NewSignal(choices[1])
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.Row().Direction(ui.LeftToRight).Style(style.Width(style.Fill), style.Height(64), style.NoShrink(true),
			style.Padding(0, 16, 0, 16), style.Align(style.Center), style.Justify(style.SpaceBetween),
			style.BorderColor(theme.TokensOf().Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			components.Select(selected, components.SelectProps{Options: choices, Width: 144, Title: "Language"}).
				Style(style.Height(28), style.Radius(theme.TokensOf().Radius-2))
			info := ui.NewSignal(false)
			icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>`))
			trigger := components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM, Icon: icon, Title: "Toggle"})
			components.Popover(trigger, info, components.PopoverProps{Align: style.End, Width: 224, Padding: 10}, func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(10), style.FontSize(12)).Children(func() {
					for i, note := range []string{
						"I used AI to translate the text for demonstration purposes. It's not perfect and may contain errors.",
						"لقد استخدمت الذكاء الاصطناعي لترجمة النص للأغراض التجريبية فقط. قد لا تكون الترجمة دقيقة وقد تحتوي على أخطاء.",
						"השתמשתי בבינה מלאכותית כדי לתרגם את הטקסט למטרות הדגמה. זה לא מושלם ויכול להכיל שגיאות.",
					} {
						if i > 0 {
							ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Margin(0, -10, 0, -10), style.Background(theme.TokensOf().Border))
						}
						ui.Text(note).Style(style.FixedLineHeight(16))
					}
				})
			})
		})
		ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.Padding(20), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			ui.Dynamic(func() {
				title, amount, dir := "Processing payment...", "$100.00", components.DirectionLeftToRight
				switch selected.Get() {
				case choices[1]:
					title, amount, dir = "جاري معالجة الدفع...", "١٠٠.٠٠ دولار", components.DirectionRightToLeft
				case choices[2]:
					title, dir = "מעבד תשלום...", components.DirectionRightToLeft
				}
				components.DirectionProvider(dir, func() {
					ui.Column().Style(style.Width(320), style.MaxWidth(style.Percent(100)), style.Gap(16)).Children(func() {
						paymentItem(title, amount)
					})
				}).Style(style.Width(style.Fill), style.Align(style.Center))
			})
		})
	})
}
