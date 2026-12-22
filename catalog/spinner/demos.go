package spinner

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// loader is lucide's LoaderIcon, the docs' custom replacement glyph.
var loader = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2v4"/><path d="m16.2 7.8 2.9-2.9"/><path d="M18 12h4"/><path d="m16.2 16.2 2.9 2.9"/><path d="M12 18v4"/><path d="m4.9 19.1 2.9-2.9"/><path d="M2 12h4"/><path d="m4.9 4.9 2.9 2.9"/></svg>`))

var arrowUp = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 7-7 7 7"/><path d="M12 19V5"/></svg>`))

var message, comment string

// paymentItem is the docs' hero row: a spinner beside the processing title
// and the amount at the trailing edge.
func paymentItem(c *ui.Context, title, amount string) {
	tk := theme.TokensOf(c)
	components.Item(c, components.ItemProps{Variant: components.ItemMuted}, func() {
		components.ItemMedia(c, func() {
			components.Spinner(c).TextColor(tk.Foreground)
		})
		components.ItemContent(c, func() {
			components.ItemTitle(c, title)
		})
		ui.Text(c, amount).SingleLine().FontSize(14).Shrink(0)
	}).Radius(16)
}

// Demo is the docs hero: a muted item processing a payment.
func Demo(c *ui.Context) {
	ui.Column(c).Width(320).Gap(16).Children(func() {
		paymentItem(c, "Processing payment...", "$100.00")
	})
}

// Custom replaces the arc with lucide's LoaderIcon.
func Custom(c *ui.Context) {
	tk := theme.TokensOf(c)
	components.SpinnerWith(c, loader).TextColor(tk.Foreground)
}

// Size shows the spinner at 12, 16, 24 and 32 pixels.
func Size(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Row(c).Gap(24).AlignItems(ui.Center).Children(func() {
		for _, s := range []float32{12, 16, 24, 32} {
			components.Spinner(c).FontSize(s).TextColor(tk.Foreground)
		}
	})
}

// Button loads three disabled button variants.
func Button(c *ui.Context) {
	ui.Column(c).Gap(16).AlignItems(ui.Center).Children(func() {
		components.Button(c, "Loading...", components.ButtonProps{
			Size: components.ButtonSizeSM, Spinner: true, Disabled: true,
		})
		components.Button(c, "Please wait", components.ButtonProps{
			Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Spinner: true, Disabled: true,
		})
		components.Button(c, "Processing", components.ButtonProps{
			Variant: components.ButtonSecondary, Size: components.ButtonSizeSM, Spinner: true, Disabled: true,
		})
	})
}

// Badge syncs three badge variants.
func Badge(c *ui.Context) {
	ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
		components.Badge(c, "Syncing", components.BadgeProps{Spinner: true})
		components.Badge(c, "Updating", components.BadgeProps{Variant: components.BadgeSecondary, Spinner: true})
		components.Badge(c, "Processing", components.BadgeProps{Variant: components.BadgeOutline, Spinner: true})
	})
}

// InputGroup validates a message input and a textarea.
func InputGroup(c *ui.Context) {
	ui.Column(c).Width(448).Gap(16).Children(func() {
		components.InputGroup(c, &message, components.InputGroupProps{
			Placeholder: "Send a message...", Disabled: true,
			End: func() { components.Spinner(c) },
		})
		components.InputGroup(c, &comment, components.InputGroupProps{
			Placeholder: "Send a message...", Disabled: true, Textarea: true, MinHeight: 64,
			BlockEnd: func() {
				components.Spinner(c)
				components.InputGroupText(c, "Validating...")
				ui.Box(c).Grow(1).Height(1)
				components.Button(c, "", components.ButtonProps{
					Size: components.ButtonSizeIconSM, Icon: arrowUp, Title: "Send",
				}).Size(28, 24).Radius(theme.TokensOf(c).Radius - 3)
			},
		})
	})
}

// Empty processes a request in an empty state with a cancel action.
func Empty(c *ui.Context) {
	tk := theme.TokensOf(c)
	components.EmptyRoot(c, func() {
		components.EmptyHeader(c, func() {
			components.EmptyMedia(c, components.EmptyMediaIcon, func() {
				components.Spinner(c)
			})
			components.EmptyTitle(c, "Processing your request")
			components.EmptyDescription(c, "Please wait while we process your request. Do not refresh the page.")
		})
		components.EmptyContent(c, func() {
			components.Button(c, "Cancel", components.ButtonProps{
				Variant: components.ButtonOutline, Size: components.ButtonSizeSM,
			})
		})
	}).Width(560).BorderWidth(1).BorderStyle(ui.BorderDashed).BorderColor(tk.Border)
}

// RTL lays the payment item right to left in Arabic.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		ui.Column(c).Width(320).Gap(16).Children(func() {
			paymentItem(c, "جاري معالجة الدفع...", "١٠٠.٠٠ دولار")
		})
	})
}
