package item

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/attachment"
	"github.com/mingslife/shadcn-mygo-website/catalog/avatar"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

var (
	badgeCheck   = svg(`<path d="M3.85 8.62a4 4 0 0 1 4.78-4.77 4 4 0 0 1 6.74 0 4 4 0 0 1 4.78 4.78 4 4 0 0 1 0 6.74 4 4 0 0 1-4.77 4.78 4 4 0 0 1-6.75 0 4 4 0 0 1-4.78-4.77 4 4 0 0 1 0-6.76Z"/><path d="m9 12 2 2 4-4"/>`)
	chevronRight = svg(`<path d="m9 18 6-6-6-6"/>`)
	inbox        = svg(`<polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/>`)
	shieldAlert  = svg(`<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/><path d="M12 8v4"/><path d="M12 16h.01"/>`)
	plus         = svg(`<path d="M5 12h14"/><path d="M12 5v14"/>`)
	externalLink = svg(`<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>`)
	chevronDown  = svg(`<path d="m6 9 6 6 6-6"/>`)
)

var dropOpen bool

// people are the docs' trio, with the embedded grayscale portraits.
var people = []struct {
	name, email, initials string
}{
	{"shadcn", "shadcn@vercel.com", "CN"},
	{"maxleiter", "maxleiter@vercel.com", "LR"},
	{"evilrabbit", "evilrabbit@vercel.com", "ER"},
}

// Demo is the docs' pair: a basic item with an action, and a verified-profile
// link item.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(448).Gap(24).Children(func() {
		components.Item(c, components.ItemProps{Variant: components.ItemOutline}, func() {
			components.ItemContent(c, func() {
				components.ItemTitle(c, "Basic Item")
				components.ItemDescription(c, "A simple item with title and description.")
			})
			components.ItemActions(c, func() {
				components.Button(c, "Action", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
			})
		})
		components.Item(c, components.ItemProps{Variant: components.ItemOutline, Size: components.ItemSizeSM, Href: "#"}, func() {
			components.ItemMedia(c, func() {
				ui.Icon(c, badgeCheck).FontSize(20).TextColor(tk.Foreground)
			})
			components.ItemContent(c, func() {
				components.ItemTitle(c, "Your profile has been verified.")
			})
			components.ItemActions(c, func() {
				ui.Icon(c, chevronRight).FontSize(16).TextColor(tk.Foreground)
			})
		})
	})
}

// variantItem draws one inbox row in the given variant.
func variantItem(c *ui.Context, v components.ItemVariant, title, desc string) {
	components.Item(c, components.ItemProps{Variant: v}, func() {
		components.ItemMediaWith(c, components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
			ui.Icon(c, inbox).FontSize(16).TextColor(theme.TokensOf(c).Foreground)
		})
		components.ItemContent(c, func() {
			components.ItemTitle(c, title)
			components.ItemDescription(c, desc)
		})
	})
}

func Variant(c *ui.Context) {
	ui.Column(c).Width(448).Gap(24).Children(func() {
		variantItem(c, components.ItemDefault, "Default Variant", "Transparent background with no border.")
		variantItem(c, components.ItemOutline, "Outline Variant", "Outlined style with a visible border.")
		variantItem(c, components.ItemMuted, "Muted Variant", "Muted background for secondary content.")
	})
}

func Size(c *ui.Context) {
	ui.Column(c).Width(448).Gap(24).Children(func() {
		for _, it := range []struct {
			size        components.ItemSize
			title, desc string
		}{
			{components.ItemSizeDefault, "Default Size", "The standard size for most use cases."},
			{components.ItemSizeSM, "Small Size", "A compact size for dense layouts."},
			{components.ItemSizeXS, "Extra Small Size", "The most compact size available."},
		} {
			components.Item(c, components.ItemProps{Variant: components.ItemOutline, Size: it.size}, func() {
				components.ItemMediaWith(c, components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
					ui.Icon(c, inbox).FontSize(16).TextColor(theme.TokensOf(c).Foreground)
				})
				components.ItemContent(c, func() {
					components.ItemTitle(c, it.title)
					components.ItemDescription(c, it.desc)
				})
			})
		}
	})
}

func Icon(c *ui.Context) {
	ui.Column(c).Width(512).Children(func() {
		components.Item(c, components.ItemProps{Variant: components.ItemOutline}, func() {
			components.ItemMediaWith(c, components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
				ui.Icon(c, shieldAlert).FontSize(16).TextColor(theme.TokensOf(c).Foreground)
			})
			components.ItemContent(c, func() {
				components.ItemTitle(c, "Security Alert")
				components.ItemDescription(c, "New login detected from unknown device.")
			})
			components.ItemActions(c, func() {
				components.Button(c, "Review", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
			})
		})
	})
}

func Avatar(c *ui.Context) {
	portraits := avatar.TeamPortraits()
	ui.Column(c).Width(512).Gap(24).Children(func() {
		components.Item(c, components.ItemProps{Variant: components.ItemOutline}, func() {
			components.ItemMedia(c, func() {
				components.Avatar(c, components.AvatarProps{Size: components.AvatarLarge, Image: portraits[2], Fallback: "ER"})
			})
			components.ItemContent(c, func() {
				components.ItemTitle(c, "Evil Rabbit")
				components.ItemDescription(c, "Last seen 5 months ago")
			})
			components.ItemActions(c, func() {
				components.Button(c, "", components.ButtonProps{
					Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM,
					Icon: plus, Title: "Invite",
				}).Radius(999)
			})
		})
		components.Item(c, components.ItemProps{Variant: components.ItemOutline}, func() {
			components.ItemMedia(c, func() {
				components.AvatarGroup(c, func() {
					for i, p := range portraits {
						components.Avatar(c, components.AvatarProps{Image: p, Fallback: people[i].initials, Ring: true})
					}
				})
			})
			components.ItemContent(c, func() {
				components.ItemTitle(c, "No Team Members")
				components.ItemDescription(c, "Invite your team to collaborate on this project.")
			})
			components.ItemActions(c, func() {
				components.Button(c, "Invite", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
			})
		})
	})
}

func Image(c *ui.Context) {
	tk := theme.TokensOf(c)
	photos := attachment.Photos()
	music := []struct {
		title, artist, album, duration string
	}{
		{"Midnight City Lights", "Neon Dreams", "Electric Nights", "3:45"},
		{"Coffee Shop Conversations", "The Morning Brew", "Urban Stories", "4:05"},
		{"Digital Rain", "Cyber Symphony", "Binary Beats", "3:30"},
	}
	ui.Column(c).Width(448).Children(func() {
		components.ItemGroup(c, components.ItemSizeDefault, func() {
			for i, song := range music {
				components.Item(c, components.ItemProps{Variant: components.ItemOutline, Href: "#"}, func() {
					components.ItemMediaWith(c, components.ItemMediaProps{Variant: components.ItemMediaImage}, func() {
						ui.Image(c, photos[i]).Fill().Fit(ui.Cover).Grayscale()
					})
					components.ItemContent(c, func() {
						ui.Row(c).FillWidth().Children(func() {
							ui.Text(c, song.title+" - ").SingleLine().FontSize(14).FontWeight(500).TextColor(tk.Foreground)
							ui.Text(c, song.album).SingleLine().FontSize(14).FontWeight(500).TextColor(tk.MutedForeground)
						})
						components.ItemDescription(c, song.artist)
					})
					ui.Column(c).Shrink(0).Children(func() {
						components.ItemDescription(c, song.duration)
					})
				})
			}
		})
	})
}

func Group(c *ui.Context) {
	portraits := avatar.TeamPortraits()
	ui.Column(c).Width(384).Children(func() {
		components.ItemGroup(c, components.ItemSizeDefault, func() {
			for i, person := range people {
				components.Item(c, components.ItemProps{Variant: components.ItemOutline}, func() {
					components.ItemMedia(c, func() {
						components.Avatar(c, components.AvatarProps{Image: portraits[i], Fallback: person.initials})
					})
					components.ItemContent(c, func() {
						components.ItemTitle(c, person.name)
						components.ItemDescription(c, person.email)
					})
					components.ItemActions(c, func() {
						components.Button(c, "", components.ButtonProps{
							Variant: components.ButtonGhost, Size: components.ButtonSizeIcon,
							Icon: plus, Title: "Add " + person.name,
						}).Radius(999)
					})
				})
			}
		})
	})
}

func Header(c *ui.Context) {
	photos := attachment.Photos()
	models := []struct{ name, desc string }{
		{"v0-1.5-sm", "Everyday tasks and UI generation."},
		{"v0-1.5-lg", "Advanced thinking or reasoning."},
		{"v0-2.0-mini", "Open Source model for everyone."},
	}
	ui.Row(c).Width(576).Gap(16).Children(func() {
		for i, m := range models {
			ui.Column(c).Grow(1).Children(func() {
				components.Item(c, components.ItemProps{Variant: components.ItemOutline, Group: components.ItemColumn}, func() {
					components.ItemHeader(c, func() {
						ui.Box(c).FillWidth().AspectRatio(1).Radius(4).Clip().Children(func() {
							ui.Image(c, photos[i]).Fill().Fit(ui.Cover)
						})
					})
					components.ItemContent(c, func() {
						components.ItemTitle(c, m.name)
						components.ItemDescription(c, m.desc)
					})
				})
			})
		}
	})
}

func Link(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(448).Gap(16).Children(func() {
		components.Item(c, components.ItemProps{Href: "#"}, func() {
			components.ItemContent(c, func() {
				components.ItemTitle(c, "Visit our documentation")
				components.ItemDescription(c, "Learn how to get started with our components.")
			})
			components.ItemActions(c, func() {
				ui.Icon(c, chevronRight).FontSize(16).TextColor(tk.Foreground)
			})
		})
		components.Item(c, components.ItemProps{Variant: components.ItemOutline, Href: "https://ui.shadcn.com"}, func() {
			components.ItemContent(c, func() {
				components.ItemTitle(c, "External resource")
				components.ItemDescription(c, "Opens in a new tab with security attributes.")
			})
			components.ItemActions(c, func() {
				ui.Icon(c, externalLink).FontSize(16).TextColor(tk.Foreground)
			})
		})
	})
}

func Dropdown(c *ui.Context) {
	tk := theme.TokensOf(c)
	portraits := avatar.TeamPortraits()
	trigger := components.Button(c, "Select", components.ButtonProps{
		Variant: components.ButtonOutline, Icon: chevronDown, IconEnd: true,
	})
	// The trigger sits high so the three-row menu fits below it, as the
	// docs' tall preview.
	ui.Column(c).Fill().PaddingBottom(180).Center().Children(func() {
		components.DropdownMenu(c, trigger, &dropOpen, components.DropdownMenuProps{Width: 192, AlignEnd: true}, func() {
			for i, person := range people {
				// The menu row is an xs item: portrait, name and email, with the
				// menu's own hover wash and dismissal.
				row := ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(8).FillWidth().
					Radius(tk.Radius - 4).Cursor(ui.CursorPointer).Shrink(0)
				if row.Hovered() {
					row.Background(tk.Accent)
				}
				row.Children(func() {
					components.ItemMedia(c, func() {
						components.Avatar(c, components.AvatarProps{Size: components.AvatarSmall, Image: portraits[i], Fallback: person.initials})
					})
					ui.Column(c).Grow(1).Children(func() {
						ui.Text(c, person.name).SingleLine().FontSize(14).FontWeight(500).TextColor(tk.Foreground)
						ui.Text(c, person.email).SingleLine().FontSize(12).TextColor(tk.MutedForeground)
					})
				})
				if row.Clicked() {
					dropOpen = false
				}
			}
		})
	})
}

func RTL(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Fill().Center().Children(func() {
		components.DirectionProvider(c, components.DirectionRightToLeft, func() {
			ui.Column(c).Width(448).Gap(24).Children(func() {
				components.Item(c, components.ItemProps{Variant: components.ItemOutline}, func() {
					components.ItemContent(c, func() {
						components.ItemTitle(c, "عنصر أساسي")
						components.ItemDescription(c, "عنصر بسيط يحتوي على عنوان ووصف.")
					})
					components.ItemActions(c, func() {
						components.Button(c, "إجراء", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
					})
				})
				components.Item(c, components.ItemProps{Variant: components.ItemOutline, Size: components.ItemSizeSM, Href: "#"}, func() {
					components.ItemMedia(c, func() {
						ui.Icon(c, badgeCheck).FontSize(20).TextColor(tk.Foreground)
					})
					components.ItemContent(c, func() {
						components.ItemTitle(c, "تم التحقق من ملفك الشخصي.")
					})
					components.ItemActions(c, func() {
						ui.Icon(c, chevronRight).FontSize(16).TextColor(tk.Foreground)
					})
				})
			})
		})
	})
}
