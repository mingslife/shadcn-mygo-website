package item

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/avatar"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

func previewWidth(max float32) float32 {
	width := float32(ui.Current().Size().Get().Width) - 40
	if width < 0 {
		return 0
	}
	if width < max {
		return width
	}
	return max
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

var dropOpen = ui.NewSignal(false)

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
func Demo() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(previewWidth(448)), s.Gap(24)).Children(func() {
		components.Item(components.ItemProps{Variant: components.ItemOutline}, func() {
			components.ItemContent(func() {
				components.ItemTitle("Basic Item")
				components.ItemDescription("A simple item with title and description.")
			})
			components.ItemActions(func() {
				components.Button("Action", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
			})
		})
		components.Item(components.ItemProps{Variant: components.ItemOutline, Size: components.ItemSizeSM, Href: "#"}, func() {
			components.ItemMedia(func() {
				ui.Icon(badgeCheck).Style(s.FontSize(20), s.TextColor(tk.Foreground))
			})
			components.ItemContent(func() {
				components.ItemTitle("Your profile has been verified.")
			})
			components.ItemActions(func() {
				ui.Icon(chevronRight).Style(s.FontSize(16), s.TextColor(tk.Foreground))
			})
		})
	})
}

// variantItem draws one inbox row in the given variant.
func variantItem(v components.ItemVariant, title, desc string) {
	components.Item(components.ItemProps{Variant: v}, func() {
		components.ItemMediaWith(components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
			ui.Icon(inbox).Style(s.FontSize(16), s.TextColor(theme.TokensOf().Foreground))
		})
		components.ItemContent(func() {
			components.ItemTitle(title)
			components.ItemDescription(desc)
		})
	})
}

func Variant() {
	ui.Column().Style(s.Width(previewWidth(448)), s.Gap(24)).Children(func() {
		variantItem(components.ItemDefault, "Default Variant", "Transparent background with no border.")
		variantItem(components.ItemOutline, "Outline Variant", "Outlined style with a visible border.")
		variantItem(components.ItemMuted, "Muted Variant", "Muted background for secondary content.")
	})
}

func Size() {
	ui.Column().Style(s.Width(previewWidth(448)), s.Gap(24)).Children(func() {
		for _, it := range []struct {
			size        components.ItemSize
			title, desc string
		}{
			{components.ItemSizeDefault, "Default Size", "The standard size for most use cases."},
			{components.ItemSizeSM, "Small Size", "A compact size for dense layouts."},
			{components.ItemSizeXS, "Extra Small Size", "The most compact size available."},
		} {
			components.Item(components.ItemProps{Variant: components.ItemOutline, Size: it.size}, func() {
				components.ItemMediaWith(components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
					ui.Icon(inbox).Style(s.FontSize(16), s.TextColor(theme.TokensOf().Foreground))
				})
				components.ItemContent(func() {
					components.ItemTitle(it.title)
					components.ItemDescription(it.desc)
				})
			})
		}
	})
}

func Icon() {
	ui.Column().Style(s.Width(previewWidth(512))).Children(func() {
		components.Item(components.ItemProps{Variant: components.ItemOutline}, func() {
			components.ItemMediaWith(components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
				ui.Icon(shieldAlert).Style(s.FontSize(16), s.TextColor(theme.TokensOf().Foreground))
			})
			components.ItemContent(func() {
				components.ItemTitle("Security Alert")
				components.ItemDescription("New login detected from unknown device.")
			})
			components.ItemActions(func() {
				components.Button("Review", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
			})
		})
	})
}

func Avatar() {
	portraits := avatar.TeamPortraits()
	ui.Column().Style(s.Width(previewWidth(512)), s.Gap(24)).Children(func() {
		components.Item(components.ItemProps{Variant: components.ItemOutline}, func() {
			components.ItemMedia(func() {
				components.Avatar(components.AvatarProps{Size: components.AvatarLarge, Image: portraits[2], Fallback: "ER"})
			})
			components.ItemContent(func() {
				components.ItemTitle("Evil Rabbit")
				components.ItemDescription("Last seen 5 months ago")
			})
			components.ItemActions(func() {
				components.Button("", components.ButtonProps{
					Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM,
					Icon: plus, Title: "Invite",
				}).Style(s.Radius(999))
			})
		})
		components.Item(components.ItemProps{Variant: components.ItemOutline}, func() {
			components.ItemMedia(func() {
				components.AvatarGroup(func() {
					for i, p := range portraits {
						if i < 2 && ui.Current().Size().Get().Width < 640 {
							continue
						}
						components.Avatar(components.AvatarProps{Image: p, Fallback: []string{"CN", "LR", "ER"}[i], Ring: true})
					}
				})
			})
			components.ItemContent(func() {
				components.ItemTitle("No Team Members")
				components.ItemDescription("Invite your team to collaborate on this project.")
			})
			components.ItemActions(func() {
				components.Button("Invite", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
			})
		})
	})
}

func Image() {
	tk := theme.TokensOf()
	photos := musicImages()
	music := []struct {
		title, artist, album, duration string
	}{
		{"Midnight City Lights", "Neon Dreams", "Electric Nights", "3:45"},
		{"Coffee Shop Conversations", "The Morning Brew", "Urban Stories", "4:05"},
		{"Digital Rain", "Cyber Symphony", "Binary Beats", "3:30"},
	}
	ui.Column().Style(s.Width(previewWidth(448))).Children(func() {
		components.ItemGroup(components.ItemSizeDefault, func() {
			for i, song := range music {
				components.Item(components.ItemProps{Variant: components.ItemOutline, Href: "#"}, func() {
					components.ItemMediaWith(components.ItemMediaProps{Variant: components.ItemMediaImage}, func() {
						ui.Image(func() ui.ImageSource { return photos[i] }).Fit(ui.Cover).Grayscale(true).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
					components.ItemContent(func() {
						ui.Row().Style(s.Width(s.Fill)).Children(func() {
							ui.Text(song.title+" - ").Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
							ui.Text(song.album).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.TextColor(tk.MutedForeground))
						})
						components.ItemDescription(song.artist)
					})
					ui.Column().Style(s.NoShrink(true)).Children(func() {
						components.ItemDescription(song.duration)
					})
				})
			}
		})
	})
}

func Group() {
	portraits := avatar.TeamPortraits()
	ui.Column().Style(s.Width(previewWidth(384))).Children(func() {
		components.ItemGroup(components.ItemSizeDefault, func() {
			for i, person := range people {
				components.Item(components.ItemProps{Variant: components.ItemOutline}, func() {
					components.ItemMedia(func() {
						components.Avatar(components.AvatarProps{Image: portraits[i], Fallback: person.initials})
					})
					components.ItemContent(func() {
						components.ItemTitle(person.name)
						components.ItemDescription(person.email)
					})
					components.ItemActions(func() {
						components.Button("", components.ButtonProps{
							Variant: components.ButtonGhost, Size: components.ButtonSizeIcon,
							Icon: plus, Title: "Add " + person.name,
						}).Style(s.Radius(999))
					})
				})
			}
		})
	})
}

func Header() {
	photos := modelImages()
	models := []struct{ name, desc string }{
		{"v0-1.5-sm", "Everyday tasks and UI generation."},
		{"v0-1.5-lg", "Advanced thinking or reasoning."},
		{"v0-2.0-mini", "Open Source model for everyone."},
	}
	ui.Row().Style(s.Width(previewWidth(576)), s.Gap(16)).Children(func() {
		for i, m := range models {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				components.Item(components.ItemProps{Variant: components.ItemOutline, Group: components.ItemColumn}, func() {
					components.ItemHeader(func() {
						ui.Box().Style(s.Width(s.Fill), s.AspectRatio(1), s.Radius(4), s.Overflow(s.Clip)).Children(func() {
							ui.Image(func() ui.ImageSource { return photos[i] }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
						})
					})
					components.ItemContent(func() {
						components.ItemTitle(m.name)
						components.ItemDescription(m.desc)
					})
				})
			})
		}
	})
}

func Link() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(previewWidth(448)), s.Gap(16)).Children(func() {
		components.Item(components.ItemProps{Href: "#"}, func() {
			components.ItemContent(func() {
				components.ItemTitle("Visit our documentation")
				components.ItemDescription("Learn how to get started with our components.")
			})
			components.ItemActions(func() {
				ui.Icon(chevronRight).Style(s.FontSize(16), s.TextColor(tk.Foreground))
			})
		})
		components.Item(components.ItemProps{Variant: components.ItemOutline, Href: "https://ui.shadcn.com"}, func() {
			components.ItemContent(func() {
				components.ItemTitle("External resource")
				components.ItemDescription("Opened by the host platform.")
			})
			components.ItemActions(func() {
				ui.Icon(externalLink).Style(s.FontSize(16), s.TextColor(tk.Foreground))
			})
		})
	})
}

func Dropdown() {
	tk := theme.TokensOf()
	portraits := avatar.TeamPortraits()
	trigger := components.Button("Select", components.ButtonProps{
		Variant: components.ButtonOutline, Icon: chevronDown, IconEnd: true,
	})
	// The trigger sits high so the three-row menu fits below it, as the
	// docs' tall preview.
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 0, 180, 0), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		components.DropdownMenu(trigger, dropOpen, components.DropdownMenuProps{Width: 192, AlignEnd: true}, func() {
			for i, person := range people {
				// The menu row is an xs item: portrait, name and email, with the
				// menu's own hover wash and dismissal.
				row := ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Padding(8), s.Width(s.Fill), s.Radius(tk.Radius-4), s.Cursor(s.CursorPointer), s.NoShrink(true),
					s.Hover(s.Background(tk.Accent)))
				row.Children(func() {
					components.ItemMedia(func() {
						components.Avatar(components.AvatarProps{Size: components.AvatarSmall, Image: portraits[i], Fallback: person.initials})
					})
					ui.Column().Style(s.Grow(1)).Children(func() {
						ui.Text(person.name).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
						ui.Text(person.email).Style(s.SingleLine(true), s.FontSize(12), s.TextColor(tk.MutedForeground))
					})
				})
				row.OnClick(func() {
					dropOpen.Set(false)
				})
			}
		})
	})
}

func RTL() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		components.DirectionProvider(components.DirectionRightToLeft, func() {
			ui.Column().Style(s.Width(previewWidth(448)), s.Gap(24)).Children(func() {
				components.Item(components.ItemProps{Variant: components.ItemOutline}, func() {
					components.ItemContent(func() {
						components.ItemTitle("عنصر أساسي")
						components.ItemDescription("عنصر بسيط يحتوي على عنوان ووصف.")
					})
					components.ItemActions(func() {
						components.Button("إجراء", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
					})
				})
				components.Item(components.ItemProps{Variant: components.ItemOutline, Size: components.ItemSizeSM, Href: "#"}, func() {
					components.ItemMedia(func() {
						ui.Icon(badgeCheck).Style(s.FontSize(20), s.TextColor(tk.Foreground))
					})
					components.ItemContent(func() {
						components.ItemTitle("تم التحقق من ملفك الشخصي.")
					})
					components.ItemActions(func() {
						ui.Icon(chevronRight).Style(s.FontSize(16), s.TextColor(tk.Foreground))
					})
				})
			})
		})
	})
}
