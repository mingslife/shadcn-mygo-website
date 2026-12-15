package home

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// alertDialog is the UI elements card's confirmation modal.
func alertDialog(c *ui.Context) {
	components.AlertDialog(c, &alertOpen, "Allow accessory to connect?",
		"Do you want to allow the USB accessory to connect to this device and your data?", func() {
			if components.Button(c, "Don't allow", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
				alertOpen = false
			}
			if components.Button(c, "Allow", components.ButtonProps{}).Clicked() {
				alertOpen = false
			}
		})
}

// ---- card 4: contribution history ----

var contributions = []struct {
	month  string
	amount float32
	shade  float32
}{
	{"Dec", 800, 0.15}, {"Jan", 1100, 0.35}, {"Feb", 900, 0.5}, {"Mar", 1300, 0.75}, {"Apr", 750, 1},
}

func contributionHistory(c *ui.Context) {
	tk := theme.TokensOf(c)
	card := components.Card(c, func() {
		components.CardHeader(c, "Contribution History", "Last 6 months of activity")
		components.CardContent(c, func() {
			row := ui.Row(c).Height(200).Gap(12).FillWidth().AlignItems(ui.End)
			row.Children(func() {
				for _, item := range contributions {
					ui.Column(c).Grow(1).MinWidth(0).Gap(8).Justify(ui.End).Children(func() {
						ui.Box(c).Height(item.amount / 1300 * 176).FillWidth().Radius(8).
							Background(theme.Over(tk.Background, tk.Foreground.Alpha(item.shade)))
						ui.Row(c).Justify(ui.Center).Children(func() {
							muted(c, item.month, 12)
						})
					})
				}
			})
		})
		components.CardContent(c, func() {
			ui.Row(c).Gap(12).FillWidth().Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Children(func() {
					mutedBox(c, func() {
						components.ItemContent(c, func() {
							statBlock(c, "UPCOMING", "May 2024", "Scheduled")
						})
					})
				})
				ui.Column(c).Grow(1).MinWidth(0).Children(func() {
					mutedBox(c, func() {
						components.ItemContent(c, func() {
							statBlock(c, "SAVINGS PLAN", "Accelerated", "Recurring")
						})
					})
				})
			})
		})
		components.CardFooterCorners(c, components.CardFooter(c, func() {
			components.Button(c, "View Full Report", components.ButtonProps{}).FillWidth()
		}))
	})
	components.CardWithFooter(c, card).FillWidth()
}

func statBlock(c *ui.Context, caption, value, sub string) {
	tk := theme.TokensOf(c)
	ui.Column(c).Gap(4).FillWidth().Children(func() {
		ui.Text(c, caption).FontSize(12).FontWeight(500).LetterSpacing(0.6).TextColor(tk.MutedForeground)
		ui.Text(c, value).FontSize(16).FontWeight(600).TextColor(tk.Foreground)
		muted(c, sub, 14)
	})
}

// ---- card 5: claimable balance ----

var yellowDot = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><circle cx="12" cy="12" r="8" fill="#eab308"/></svg>`))

func claimableBalance(c *ui.Context) {
	tk := theme.TokensOf(c)
	card := components.Card(c, func() {
		ui.Column(c).Gap(8).PaddingX(16).Children(func() {
			muted(c, "Claimable Balance", 14)
			ui.Text(c, "$1,211.29").FontSize(36).FontWeight(600).TextColor(tk.Foreground)
			ui.Row(c).Children(func() {
				components.Badge(c, "Pending Setup", components.BadgeProps{Variant: components.BadgeOutline, Icon: yellowDot})
			})
		})
		components.CardContent(c, func() {
			mutedBox(c, func() {
				components.ItemContent(c, func() {
					ui.Column(c).Gap(12).FillWidth().Children(func() {
						metaRow(c, "Net Royalties", "$1,248.75", false)
						metaRow(c, "Processing Fee", "-$37.46", false)
						components.Separator(c, components.SeparatorHorizontal).FillWidth()
						metaRow(c, "Total Ready to Claim", "$1,211.29 USD", true)
					})
				})
			})
		})
		components.CardFooterCorners(c, components.CardFooter(c, func() {
			muted(c, "Once your bank is connected, balances over $10.00 are automatically eligible for monthly distribution on the 15th of each month.", 14)
		}))
	})
	components.CardWithFooter(c, card).FillWidth()
}

// ---- card 6: dividend income ----

var holdings = []struct {
	name   string
	shares string
	data   []float32
}{
	{"Vanguard", "450 Shares", []float32{380, 420, 390, 652}},
	{"S&P 500 VOO", "112 Shares", []float32{180, 210, 320, 218}},
	{"Apple AAPL", "85 Shares", []float32{60, 70, 120, 90}},
	{"Realty Income", "320 Shares", []float32{240, 260, 280, 360}},
}

func dividendIncome(c *ui.Context) {
	tk := theme.TokensOf(c)
	card := components.Card(c, func() {
		components.CardHeaderAction(c, "Q2 Dividend Income",
			"Quarterly dividend payouts across your portfolio holdings.", func() {
				components.Button(c, "", components.ButtonProps{
					Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM, Icon: xIcon, Title: "Dismiss dividend income",
				}).Background(tk.Muted)
			})
		components.CardContent(c, func() {
			ui.Column(c).Gap(8).FillWidth().Children(func() {
				for _, h := range holdings {
					components.Item(c, components.ItemProps{Variant: components.ItemMuted}, func() {
						components.ItemContent(c, func() {
							components.ItemTitle(c, h.name)
							components.ItemDescription(c, h.shares)
						})
						components.ItemActions(c, func() {
							maxV := float32(0)
							for _, v := range h.data {
								maxV = max(maxV, v)
							}
							ui.Row(c).Height(32).Width(96).Gap(4).AlignItems(ui.End).Children(func() {
								for _, v := range h.data {
									ui.Box(c).Grow(1).Height(v/maxV*32).Radius(2, 2, 0, 0).
										Background(theme.Over(tk.Background, tk.Foreground.Alpha(0.4)))
								}
							})
						})
					}).FillWidth()
				}
			})
		})
	})
	card.FillWidth()
}

// ---- card 7: new milestone ----

func newMilestone(c *ui.Context) {
	card := components.Card(c, func() {
		components.CardHeader(c, "Set a new milestone",
			"Define your financial target and we'll help you pace your savings.")
		components.CardContent(c, func() {
			components.FieldGroup(c, func() {
				components.Field(c, components.FieldProps{Label: "Goal Name"}, func() ui.Element {
					return components.Input(c, &goalName, components.InputProps{Placeholder: "e.g. New Car, Home Downpayment"}).FillWidth()
				})
				ui.Row(c).Gap(12).FillWidth().Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Children(func() {
						components.Field(c, components.FieldProps{Label: "Target Amount"}, func() ui.Element {
							return components.Input(c, &targetAmount, components.InputProps{}).FillWidth()
						})
					})
					ui.Column(c).Grow(1).MinWidth(0).Children(func() {
						components.Field(c, components.FieldProps{Label: "Target Date"}, func() ui.Element {
							return components.Input(c, &targetDate, components.InputProps{}).FillWidth()
						})
					})
				})
			})
		})
		components.CardFooterCorners(c, components.CardFooter(c, func() {
			ui.Column(c).Gap(8).FillWidth().Children(func() {
				components.Button(c, "Create Goal", components.ButtonProps{}).FillWidth()
				components.Button(c, "Cancel", components.ButtonProps{Variant: components.ButtonOutline}).FillWidth()
			})
		}))
	})
	components.CardWithFooter(c, card).FillWidth()
}

// ---- card 8: payout threshold ----

func payoutThreshold(c *ui.Context) {
	tk := theme.TokensOf(c)
	card := components.Card(c, func() {
		components.CardHeaderAction(c, "Payout Threshold",
			"Set the minimum balance required before a payout is triggered.", func() {
				components.Button(c, "", components.ButtonProps{
					Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM, Icon: xIcon, Title: "Dismiss payout threshold",
				}).Background(tk.Muted)
			})
		components.CardContent(c, func() {
			components.FieldGroup(c, func() {
				components.Field(c, components.FieldProps{Label: "Preferred Currency"}, func() ui.Element {
					return components.Select(c, &currency, components.SelectProps{
						Options: []string{
							"USD — United States Dollar", "EUR — Euro", "GBP — British Pound", "JPY — Japanese Yen",
						},
					}).FillWidth()
				})
				ui.Column(c).Gap(8).FillWidth().Children(func() {
					label(c, "Minimum Payout Amount")
					ui.Text(c, "$2500.00").FontSize(24).FontWeight(600).TextColor(tk.Foreground)
					components.Progress(c, 25).FillWidth()
					ui.Row(c).FillWidth().Children(func() {
						muted(c, "$50 (MIN)", 14)
						ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
							muted(c, "$10,000 (MAX)", 14)
						})
					})
				})
				components.Field(c, components.FieldProps{Label: "Notes"}, func() ui.Element {
					return components.Textarea(c, &notes, components.TextareaProps{
						Placeholder: "Add any notes for this payout configuration...", MinRows: 4, MaxRows: 4,
					}).FillWidth()
				})
			})
		})
		components.CardFooterCorners(c, components.CardFooter(c, func() {
			components.Button(c, "Save Threshold", components.ButtonProps{}).FillWidth()
		}))
	})
	components.CardWithFooter(c, card).FillWidth()
}

// ---- card 9: account access ----

func accountAccess(c *ui.Context) {
	tk := theme.TokensOf(c)
	card := components.Card(c, func() {
		components.CardHeader(c, "Account Access", "Update your credentials or re-authenticate.")
		components.CardContent(c, func() {
			components.FieldGroup(c, func() {
				components.Field(c, components.FieldProps{Label: "Email Address"}, func() ui.Element {
					return components.Input(c, &email, components.InputProps{Placeholder: "artist@studio.inc"}).FillWidth()
				})
				ui.Column(c).Gap(8).FillWidth().Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
						label(c, "Current Password")
						ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
							ui.Text(c, "FORGOT?").FontSize(12).FontWeight(500).LetterSpacing(0.6).
								TextColor(tk.MutedForeground).Cursor(ui.CursorPointer)
						})
					})
					components.Input(c, &password, components.InputProps{Placeholder: "••••••••••••••••••••••••"}).FillWidth()
				})
			})
		})
		components.CardFooterCorners(c, components.CardFooter(c, func() {
			ui.Column(c).Gap(16).FillWidth().Children(func() {
				components.Button(c, "Update Security", components.ButtonProps{Icon: lock}).FillWidth()
				components.Item(c, components.ItemProps{Variant: components.ItemMuted}, func() {
					components.ItemMedia(c, func() {
						ui.Icon(c, alertCircle).FontSize(16).TextColor(tk.Destructive)
					})
					components.ItemContent(c, func() {
						components.ItemTitle(c, "Danger Zone")
						components.ItemDescription(c, "Archive account and remove catalog")
					})
					components.ItemActions(c, func() {
						ui.Icon(c, arrowRight).FontSize(16).TextColor(tk.Foreground)
					})
				}).FillWidth()
			})
		}))
	})
	components.CardWithFooter(c, card).FillWidth()
}

// ---- card 10: QR connect ----

// qrCells is the site's decorative QR matrix (21×21).
var qrCells = []string{
	"111111100101101111111",
	"100000101001001000001",
	"101110101111101011101",
	"101110100100001011101",
	"101110101010101011101",
	"100000100111001000001",
	"111111101010101111111",
	"000000001101000000000",
	"101011111001111010110",
	"010100001110010101001",
	"111010111011101111010",
	"001101000101000010101",
	"110111101111010111011",
	"000000001001010001010",
	"111111101101111101001",
	"100000100010001001111",
	"101110101011101110100",
	"101110100110100010011",
	"101110101000111101110",
	"100000101101000011001",
	"111111101011101101111",
}

func qrConnect(c *ui.Context) {
	tk := theme.TokensOf(c)
	card := components.Card(c, func() {
		components.CardContent(c, func() {
			ui.Row(c).Justify(ui.Center).FillWidth().Children(func() {
				ui.Column(c).Padding(16).Radius(12).Border(1, tk.Border).
					Background(ui.RGBA(255, 255, 255, 1)).Children(func() {
					qr := ui.Box(c).Size(160, 160)
					qr.Draw(func(pt *ui.Painter, r ui.Rect) {
						cell := r.W / 21
						black := ui.RGBA(0, 0, 0, 1)
						for y, row := range qrCells {
							for x, ch := range row {
								if ch == '1' {
									pt.Fill(ui.Rect{
										X: r.X + float32(x)*cell, Y: r.Y + float32(y)*cell,
										W: cell, H: cell,
									}, black, 0)
								}
							}
						}
					})
				})
			})
		})
		ui.Column(c).Gap(4).PaddingX(16).Children(func() {
			ui.Row(c).Justify(ui.Center).FillWidth().Children(func() {
				ui.Text(c, "Scan to connect your mobile device").FontSize(16).FontWeight(500).
					TextColor(tk.Foreground).TextAlign(ui.Center)
			})
			ui.Row(c).Justify(ui.Center).FillWidth().Children(func() {
				ui.Text(c, "Open the Ledger mobile app and scan this code to link your device.").
					FontSize(14).TextColor(tk.MutedForeground).TextAlign(ui.Center)
			})
		})
	})
	card.FillWidth()
}

// ---- card 11: new chat (message scroller) ----

var chatScript = []struct {
	user bool
	text string
}{
	{true, "I'm building a chat for our app and the scroll behavior is driving me nuts. Every time the AI streams a reply, the whole thread jumps around."},
	{false, "That's the classic streaming scroll problem. Wrap your message list in MessageScroller and turn on autoScroll — the viewport pins to the bottom as tokens arrive, so users always see the latest text land in place.\n\nThe important part: it only auto-scrolls while the reader is already at the bottom. The moment they scroll up to read something earlier, auto-scroll backs off and their position is preserved."},
	{true, "Okay, but when someone sends a new message the view still feels jarring — like the whole conversation reloads from the top."},
	{false, "MessageScrollerItem fixes that with turn anchoring. Set scrollAnchor on the turn that should settle near the top instead of blindly snapping to the document bottom.\n\nIt also leaves a small peek of the previous exchange visible above the anchor, so context isn't lost."},
	{true, "And if they've scrolled up to re-read an older answer? I don't want to yank them back down."},
	{false, "You won't. Auto-scroll only runs when the viewport is already pinned to the bottom, so scrolling up is a deliberate opt-out — their place in the thread stays put even as new tokens keep arriving below.\n\nWhen there is content they haven't seen yet, MessageScrollerButton appears at the bottom of the viewport. One tap jumps them back to the newest message."},
}

var (
	chatCount = 2
	chatFeed  ui.ScrollState
)

func newChat(c *ui.Context) {
	tk := theme.TokensOf(c)
	card := components.Card(c, func() {
		ui.Column(c).Gap(4).Padding(16).FillWidth().
			BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, "New Chat").FontSize(16).FontWeight(500).TextColor(tk.Foreground)
				ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
					if components.Button(c, "", components.ButtonProps{
						Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: rotateCw, Title: "Reset conversation",
					}).Clicked() {
						chatCount = 2
					}
				})
			})
			muted(c, "How can I help you today?", 14)
		})
		ui.Column(c).Grow(1).FillWidth().Clip().Children(func() {
			components.MessageScroller(c, &chatFeed, chatCount, func() {
				ui.Column(c).Gap(8).FillWidth().Padding(16).Children(func() {
					components.BubbleGroup(c, func() {
						for _, m := range chatScript[:chatCount] {
							if m.user {
								components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd}, m.text)
							} else {
								components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted}, m.text)
							}
						}
					})
				})
			})
		})
		ui.Column(c).Gap(8).Padding(16).FillWidth().Children(func() {
			next := "No messages queued. Reset the conversation."
			canSend := false
			if chatCount < len(chatScript) && chatScript[chatCount].user {
				next = chatScript[chatCount].text
				canSend = true
			}
			box := ui.Column(c).FillWidth().Radius(tk.Radius).Border(1, tk.Border).Padding(12).Gap(8)
			box.Children(func() {
				ui.Text(c, next).FontSize(14).TextColor(tk.Foreground).MaxLines(2)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					components.Button(c, "", components.ButtonProps{
						Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM, Icon: plus, Title: "Add files",
					})
					ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
						send := components.Button(c, "", components.ButtonProps{
							Size: components.ButtonSizeIconSM, Icon: arrowUp, Title: "Send message", Disabled: !canSend,
						})
						if send.Clicked() && canSend {
							chatCount = min(chatCount+2, len(chatScript))
						}
					})
				})
			})
		})
	})
	card.Padding(0).Gap(0).Height(560).FillWidth()
}

// ---- card 12: payments ----

func payments(c *ui.Context) {
	tk := theme.TokensOf(c)
	card := components.Card(c, func() {
		ui.Column(c).PaddingX(16).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Home").FontSize(14).TextColor(tk.MutedForeground).Cursor(ui.CursorPointer)
				ui.Icon(c, chevronRight).FontSize(14).TextColor(tk.MutedForeground)
				trigger := components.Button(c, "", components.ButtonProps{
					Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM, Icon: ellipsis, Title: "Account options",
				})
				components.DropdownMenu(c, trigger, &crumbOpen, components.DropdownMenuProps{}, func() {
					components.DropdownMenuItem(c, "Profile", components.DropdownMenuItemProps{})
					components.DropdownMenuItem(c, "Statements", components.DropdownMenuItemProps{})
					components.DropdownMenuItem(c, "Documents", components.DropdownMenuItemProps{})
				})
				ui.Icon(c, chevronRight).FontSize(14).TextColor(tk.MutedForeground)
				ui.Text(c, "Payments").FontSize(14).TextColor(tk.Foreground)
			})
		})
		components.CardContent(c, func() {
			ui.Column(c).Gap(8).FillWidth().Children(func() {
				paymentItem(c, settings, "Change transfer limit", "Adjust how much you can send from your balance.")
				paymentItem(c, calendarIcon, "Scheduled transfers", "Set up a transfer to send at a later date.")
				paymentItem(c, refreshCw, "Recurring card payments", "Manage your repeated card transactions.")
			})
		})
	})
	card.FillWidth()
}

func paymentItem(c *ui.Context, glyph *ui.SVG, title, desc string) {
	tk := theme.TokensOf(c)
	components.Item(c, components.ItemProps{Variant: components.ItemMuted}, func() {
		components.ItemMedia(c, func() {
			ui.Icon(c, glyph).FontSize(16).TextColor(tk.Foreground)
		})
		components.ItemContent(c, func() {
			components.ItemTitle(c, title)
			components.ItemDescription(c, desc)
		})
		components.ItemActions(c, func() {
			ui.Icon(c, arrowRight).FontSize(16).TextColor(tk.MutedForeground)
		})
	}).FillWidth()
}
