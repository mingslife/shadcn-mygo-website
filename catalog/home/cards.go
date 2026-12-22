package home

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// alertDialog is the UI elements card's confirmation modal.
func alertDialog() {
	components.AlertDialog(alertOpen, "Allow accessory to connect?",
		"Do you want to allow the USB accessory to connect to this device and your data?", func() {
			components.Button("Don't allow", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
				alertOpen.Set(false)
			})
			components.Button("Allow", components.ButtonProps{}).OnClick(func() {
				alertOpen.Set(false)
			})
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

func contributionHistory() {
	tk := theme.TokensOf()
	card := components.Card(func() {
		components.CardHeader("Contribution History", "Last 6 months of activity")
		components.CardContent(func() {
			row := ui.Row().Style(s.Height(200), s.Gap(12), s.Width(s.Fill), s.Align(s.End))
			row.Children(func() {
				for _, item := range contributions {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Justify(s.End)).Children(func() {
						ui.Box().Style(s.Height(item.amount/1300*176), s.Width(s.Fill), s.Radius(8), s.Background(theme.Over(tk.Background, tk.Foreground.Alpha(item.shade))))
						ui.Row().Style(s.Justify(s.Center)).Children(func() {
							muted(item.month, 12)
						})
					})
				}
			})
		})
		components.CardContent(func() {
			ui.Row().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					mutedBox(func() {
						components.ItemContent(func() {
							statBlock("UPCOMING", "May 2024", "Scheduled")
						})
					})
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					mutedBox(func() {
						components.ItemContent(func() {
							statBlock("SAVINGS PLAN", "Accelerated", "Recurring")
						})
					})
				})
			})
		})
		components.CardFooterCorners(components.CardFooter(func() {
			components.Button("View Full Report", components.ButtonProps{}).Style(s.Width(s.Fill))
		}))
	})
	components.CardWithFooter(card).Style(s.Width(s.Fill))
}

func statBlock(caption, value, sub string) {
	tk := theme.TokensOf()
	ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
		ui.Text(caption).Style(s.FontSize(12), s.FontWeight(500), s.LetterSpacing(0.6), s.TextColor(tk.MutedForeground))
		ui.Text(value).Style(s.FontSize(16), s.FontWeight(600), s.TextColor(tk.Foreground))
		muted(sub, 14)
	})
}

// ---- card 5: claimable balance ----

var yellowDot = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><circle cx="12" cy="12" r="8" fill="#eab308"/></svg>`))

func claimableBalance() {
	tk := theme.TokensOf()
	card := components.Card(func() {
		ui.Column().Style(s.Gap(8), s.Padding(0, 16, 0, 16)).Children(func() {
			muted("Claimable Balance", 14)
			ui.Text("$1,211.29").Style(s.FontSize(36), s.FontWeight(600), s.TextColor(tk.Foreground))
			ui.Row().Children(func() {
				components.Badge("Pending Setup", components.BadgeProps{Variant: components.BadgeOutline, Icon: yellowDot})
			})
		})
		components.CardContent(func() {
			mutedBox(func() {
				components.ItemContent(func() {
					ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
						metaRow("Net Royalties", "$1,248.75", false)
						metaRow("Processing Fee", "-$37.46", false)
						components.Separator(components.SeparatorHorizontal).Style(s.Width(s.Fill))
						metaRow("Total Ready to Claim", "$1,211.29 USD", true)
					})
				})
			})
		})
		components.CardFooterCorners(components.CardFooter(func() {
			muted("Once your bank is connected, balances over $10.00 are automatically eligible for monthly distribution on the 15th of each month.", 14)
		}))
	})
	components.CardWithFooter(card).Style(s.Width(s.Fill))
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

func dividendIncome() {
	tk := theme.TokensOf()
	card := components.Card(func() {
		components.CardHeaderAction("Q2 Dividend Income",
			"Quarterly dividend payouts across your portfolio holdings.", func() {
				components.Button("", components.ButtonProps{
					Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM, Icon: xIcon, Title: "Dismiss dividend income",
				}).Style(s.Background(tk.Muted))
			})
		components.CardContent(func() {
			ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
				for _, h := range holdings {
					components.Item(components.ItemProps{Variant: components.ItemMuted}, func() {
						components.ItemContent(func() {
							components.ItemTitle(h.name)
							components.ItemDescription(h.shares)
						})
						components.ItemActions(func() {
							maxV := float32(0)
							for _, v := range h.data {
								maxV = max(maxV, v)
							}
							ui.Row().Style(s.Height(32), s.Width(96), s.Gap(4), s.Align(s.End)).Children(func() {
								for _, v := range h.data {
									ui.Box().Style(s.Grow(1), s.Height(v/maxV*32), s.Background(theme.Over(tk.Background, tk.Foreground.Alpha(0.4))), s.Radius(2, 2, 0, 0))
								}
							})
						})
					}).Style(s.Width(s.Fill))
				}
			})
		})
	})
	card.Style(s.Width(s.Fill))
}

// ---- card 7: new milestone ----

func newMilestone() {
	card := components.Card(func() {
		components.CardHeader("Set a new milestone",
			"Define your financial target and we'll help you pace your savings.")
		components.CardContent(func() {
			components.FieldGroup(func() {
				components.Field(components.FieldProps{Label: "Goal Name"}, func() ui.Element {
					return components.Input(goalName, components.InputProps{Placeholder: "e.g. New Car, Home Downpayment"}).Style(s.Width(s.Fill))
				})
				ui.Row().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						components.Field(components.FieldProps{Label: "Target Amount"}, func() ui.Element {
							return components.Input(targetAmount, components.InputProps{}).Style(s.Width(s.Fill))
						})
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						components.Field(components.FieldProps{Label: "Target Date"}, func() ui.Element {
							return components.Input(targetDate, components.InputProps{}).Style(s.Width(s.Fill))
						})
					})
				})
			})
		})
		components.CardFooterCorners(components.CardFooter(func() {
			ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
				components.Button("Create Goal", components.ButtonProps{}).Style(s.Width(s.Fill))
				components.Button("Cancel", components.ButtonProps{Variant: components.ButtonOutline}).Style(s.Width(s.Fill))
			})
		}))
	})
	components.CardWithFooter(card).Style(s.Width(s.Fill))
}

// ---- card 8: payout threshold ----

func payoutThreshold() {
	tk := theme.TokensOf()
	card := components.Card(func() {
		components.CardHeaderAction("Payout Threshold",
			"Set the minimum balance required before a payout is triggered.", func() {
				components.Button("", components.ButtonProps{
					Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM, Icon: xIcon, Title: "Dismiss payout threshold",
				}).Style(s.Background(tk.Muted))
			})
		components.CardContent(func() {
			components.FieldGroup(func() {
				components.Field(components.FieldProps{Label: "Preferred Currency"}, func() ui.Element {
					return components.Select(currency, components.SelectProps{
						Options: []string{
							"USD — United States Dollar", "EUR — Euro", "GBP — British Pound", "JPY — Japanese Yen",
						},
					}).Style(s.Width(s.Fill))
				})
				ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
					label("Minimum Payout Amount")
					ui.Text("$2500.00").Style(s.FontSize(24), s.FontWeight(600), s.TextColor(tk.Foreground))
					components.Progress(25).Style(s.Width(s.Fill))
					ui.Row().Style(s.Width(s.Fill)).Children(func() {
						muted("$50 (MIN)", 14)
						ui.Row().Style(s.Grow(1), s.Justify(s.End)).Children(func() {
							muted("$10,000 (MAX)", 14)
						})
					})
				})
				components.Field(components.FieldProps{Label: "Notes"}, func() ui.Element {
					return components.Textarea(notes, components.TextareaProps{
						Placeholder: "Add any notes for this payout configuration...", MinRows: 4, MaxRows: 4,
					}).Style(s.Width(s.Fill))
				})
			})
		})
		components.CardFooterCorners(components.CardFooter(func() {
			components.Button("Save Threshold", components.ButtonProps{}).Style(s.Width(s.Fill))
		}))
	})
	components.CardWithFooter(card).Style(s.Width(s.Fill))
}

// ---- card 9: account access ----

func accountAccess() {
	tk := theme.TokensOf()
	card := components.Card(func() {
		components.CardHeader("Account Access", "Update your credentials or re-authenticate.")
		components.CardContent(func() {
			components.FieldGroup(func() {
				components.Field(components.FieldProps{Label: "Email Address"}, func() ui.Element {
					return components.Input(email, components.InputProps{Placeholder: "artist@studio.inc"}).Style(s.Width(s.Fill))
				})
				ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						label("Current Password")
						ui.Row().Style(s.Grow(1), s.Justify(s.End)).Children(func() {
							ui.Text("FORGOT?").Style(s.FontSize(12), s.FontWeight(500), s.LetterSpacing(0.6), s.TextColor(tk.MutedForeground), s.Cursor(s.CursorPointer))
						})
					})
					components.Input(password, components.InputProps{Placeholder: "••••••••••••••••••••••••"}).Style(s.Width(s.Fill))
				})
			})
		})
		components.CardFooterCorners(components.CardFooter(func() {
			ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
				components.Button("Update Security", components.ButtonProps{Icon: lock}).Style(s.Width(s.Fill))
				components.Item(components.ItemProps{Variant: components.ItemMuted}, func() {
					components.ItemMedia(func() {
						ui.Icon(alertCircle).Style(s.FontSize(16), s.TextColor(tk.Destructive))
					})
					components.ItemContent(func() {
						components.ItemTitle("Danger Zone")
						components.ItemDescription("Archive account and remove catalog")
					})
					components.ItemActions(func() {
						ui.Icon(arrowRight).Style(s.FontSize(16), s.TextColor(tk.Foreground))
					})
				}).Style(s.Width(s.Fill))
			})
		}))
	})
	components.CardWithFooter(card).Style(s.Width(s.Fill))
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

func qrConnect() {
	tk := theme.TokensOf()
	card := components.Card(func() {
		components.CardContent(func() {
			ui.Row().Style(s.Justify(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Padding(16), s.Radius(12), s.BorderWidth(1), s.BorderColor(tk.Border), s.Background(s.RGBA(255, 255, 255, 1))).Children(func() {
					qr := ui.Box().Style(s.Width(160), s.Height(160))
					qr.Draw(func(pt *ui.Painter, r ui.Rect) {
						cell := r.W / 21
						black := s.RGBA(0, 0, 0, 1)
						for y, row := range qrCells {
							for x, ch := range row {
								if ch == '1' {
									pt.Fill(ui.Rect{X: r.X + float32(x)*cell, Y: r.Y + float32(y)*cell, W: cell, H: cell}, black, 0)
								}
							}
						}
					})
				})
			})
		})
		ui.Column().Style(s.Gap(4), s.Padding(0, 16, 0, 16)).Children(func() {
			ui.Row().Style(s.Justify(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Text("Scan to connect your mobile device").Style(s.FontSize(16), s.FontWeight(500), s.TextColor(tk.Foreground), s.TextAlign(s.Center))
			})
			ui.Row().Style(s.Justify(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Text("Open the Ledger mobile app and scan this code to link your device.").
					Style(s.FontSize(14), s.TextColor(tk.MutedForeground), s.TextAlign(s.Center))
			})
		})
	})
	card.Style(s.Width(s.Fill))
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
	chatCount = ui.NewSignal(2)
	chatFeed  = ui.NewScrollState()
)

func newChat() {
	tk := theme.TokensOf()
	card := components.Card(func() {
		ui.Column().Style(s.Gap(4), s.Padding(16), s.Width(s.Fill), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text("New Chat").Style(s.FontSize(16), s.FontWeight(500), s.TextColor(tk.Foreground))
				ui.Row().Style(s.Grow(1), s.Justify(s.End)).Children(func() {
					components.Button("", components.ButtonProps{
						Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: rotateCw, Title: "Reset conversation",
					}).OnClick(func() {
						chatCount.Set(2)
					})
				})
			})
			muted("How can I help you today?", 14)
		})
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			components.MessageScroller(chatFeed, chatCount, func() {
				ui.Column().Style(s.Gap(8), s.Width(s.Fill), s.Padding(16)).Children(func() {
					ui.Dynamic(func() {
						visible := min(chatCount.Get(), len(chatScript))
						components.BubbleGroup(func() {
							for _, m := range chatScript[:visible] {
								if m.user {
									components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, m.text)
								} else {
									components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, m.text)
								}
							}
						})
					})
				})
			})
		})
		ui.Column().Style(s.Gap(8), s.Padding(16), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				visible := min(chatCount.Get(), len(chatScript))
				next := "No messages queued. Reset the conversation."
				canSend := false
				if visible < len(chatScript) && chatScript[visible].user {
					next = chatScript[visible].text
					canSend = true
				}
				box := ui.Column().Style(s.Width(s.Fill), s.Radius(tk.Radius), s.BorderWidth(1), s.BorderColor(tk.Border), s.Padding(12), s.Gap(8))
				box.Children(func() {
					ui.Text(next).Style(s.FontSize(14), s.TextColor(tk.Foreground), s.MaxLines(2))
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						components.Button("", components.ButtonProps{
							Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM, Icon: plus, Title: "Add files",
						})
						ui.Row().Style(s.Grow(1), s.Justify(s.End)).Children(func() {
							components.Button("", components.ButtonProps{
								Size: components.ButtonSizeIconSM, Icon: arrowUp, Title: "Send message", Disabled: !canSend,
							}).OnClick(func() {
								if canSend {
									chatCount.Set(min(chatCount.Peek()+2, len(chatScript)))
								}
							})
						})
					})
				})
			})
		})
	})
	card.Style(s.Padding(0)).Style(s.Gap(0)).Style(s.Height(560)).Style(s.Width(s.Fill))
}

// ---- card 12: payments ----

func payments() {
	tk := theme.TokensOf()
	card := components.Card(func() {
		ui.Column().Style(s.Padding(0, 16, 0, 16)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text("Home").Style(s.FontSize(14), s.TextColor(tk.MutedForeground), s.Cursor(s.CursorPointer))
				ui.Icon(chevronRight).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
				trigger := components.Button("", components.ButtonProps{
					Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM, Icon: ellipsis, Title: "Account options",
				})
				components.DropdownMenu(trigger, crumbOpen, components.DropdownMenuProps{}, func() {
					components.DropdownMenuItem("Profile", components.DropdownMenuItemProps{})
					components.DropdownMenuItem("Statements", components.DropdownMenuItemProps{})
					components.DropdownMenuItem("Documents", components.DropdownMenuItemProps{})
				})
				ui.Icon(chevronRight).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
				ui.Text("Payments").Style(s.FontSize(14), s.TextColor(tk.Foreground))
			})
		})
		components.CardContent(func() {
			ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
				paymentItem(settings, "Change transfer limit", "Adjust how much you can send from your balance.")
				paymentItem(calendarIcon, "Scheduled transfers", "Set up a transfer to send at a later date.")
				paymentItem(refreshCw, "Recurring card payments", "Manage your repeated card transactions.")
			})
		})
	})
	card.Style(s.Width(s.Fill))
}

func paymentItem(glyph *ui.SVG, title, desc string) {
	tk := theme.TokensOf()
	components.Item(components.ItemProps{Variant: components.ItemMuted}, func() {
		components.ItemMedia(func() {
			ui.Icon(glyph).Style(s.FontSize(16), s.TextColor(tk.Foreground))
		})
		components.ItemContent(func() {
			components.ItemTitle(title)
			components.ItemDescription(desc)
		})
		components.ItemActions(func() {
			ui.Icon(arrowRight).Style(s.FontSize(16), s.TextColor(tk.MutedForeground))
		})
	}).Style(s.Width(s.Fill))
}
