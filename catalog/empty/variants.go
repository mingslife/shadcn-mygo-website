package empty

import (
	"github.com/egoist/mygo/ui"
	avatarDemo "github.com/mingslife/shadcn-mygo-website/catalog/avatar"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	cloud   = icon(`<path d="M20 17.6a5 5 0 0 0-2-9.6h-1.3a7 7 0 1 0-7.5 9.9H18a5 5 0 0 0 2-.3Z"/>`)
	bell    = icon(`<path d="M18 8a6 6 0 1 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9m-8 12a2 2 0 0 0 4 0"/>`)
	refresh = icon(`<path d="M20 7a9 9 0 0 0-15-1L3 9m0-5v5h5m-4 8a9 9 0 0 0 15 1l2-3m0 5v-5h-5"/>`)
	plus    = icon(`<path d="M12 5v14M5 12h14"/>`)
	search  = icon(`<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`)
)

func Outline(c *ui.Context) {
	tk := theme.TokensOf(c)
	width, _ := c.Size()
	pad := float32(24)
	if width >= 480 {
		pad = 40
	}
	ui.Column(c).Fill().Padding(pad).Children(func() {
		simple(c, "Cloud Storage Empty", "Upload files to your cloud storage to access them anywhere.",
			components.EmptyMediaIcon, func() { ui.Icon(c, cloud) }, func() {
				components.Button(c, "Upload Files", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
			}).Fill().BorderWidth(1).BorderStyle(ui.BorderDashed).BorderColor(tk.Border)
	})
}

func Background(c *ui.Context) {
	tk := theme.TokensOf(c)
	components.EmptyRoot(c, func() {
		components.EmptyHeader(c, func() {
			components.EmptyMedia(c, components.EmptyMediaIcon, func() { ui.Icon(c, bell) })
			components.EmptyTitle(c, "No Notifications")
			components.EmptyDescription(c, "You're all caught up. New notifications will appear here.").MaxWidth(320)
		})
		components.EmptyContent(c, func() {
			components.Button(c, "Refresh", components.ButtonProps{Variant: components.ButtonOutline, Icon: refresh})
		})
	}).Fill().Background(theme.Over(tk.Background, tk.Muted.Alpha(.3)))
}

func Avatar(c *ui.Context) {
	simple(c, "User Offline", "This user is currently offline. You can leave a message to notify them or try again later.",
		components.EmptyMediaDefault, func() {
			components.Avatar(c, components.AvatarProps{Size: components.AvatarExtraLarge, Image: avatarDemo.TeamPortraits()[0], Fallback: "LR"})
		}, func() {
			components.Button(c, "Leave Message", components.ButtonProps{Size: components.ButtonSizeSM})
		}).Fill()
}

func AvatarGroup(c *ui.Context) {
	simple(c, "No Team Members", "Invite your team to collaborate on this project.",
		components.EmptyMediaDefault, func() {
			components.AvatarGroup(c, func() {
				for i, portrait := range avatarDemo.TeamPortraits() {
					components.Avatar(c, components.AvatarProps{
						Size: components.AvatarExtraLarge, Image: portrait, Ring: true,
						Fallback: [...]string{"CN", "LR", "ER"}[i],
					})
				}
			})
		}, func() {
			components.Button(c, "Invite Members", components.ButtonProps{Size: components.ButtonSizeSM, Icon: plus})
		}).Fill()
}

func InputGroup(c *ui.Context) {
	page := ui.Column(c).Fill()
	query := ui.Local(page, "query", func() string { return "" })
	width, _ := c.Size()
	page.Children(func() {
		simple(c, "404 - Not Found", "The page you're looking for doesn't exist. Try searching for what you need below.",
			components.EmptyMediaDefault, nil, func() {
				components.InputGroup(c, query, components.InputGroupProps{
					Width: min(288, max(1, width-48)), Placeholder: "Try searching for pages...",
					Start: func() { components.InputGroupIcon(c, search) },
					End:   func() { components.Kbd(c, "/") },
				})
				ui.Row(c).Wrap().Center().Gap(4).Children(func() {
					components.EmptyDescription(c, "Need help?")
					ui.ButtonBase(c).Role(ui.RoleLink).Cursor(ui.CursorPointer).Children(func() {
						components.EmptyDescription(c, "Contact support").Underline().UnderlineOffset(4)
					})
				})
			}).Fill()
	})
}

func simple(c *ui.Context, title, description string, variant components.EmptyMediaVariant, media, content func()) ui.Element {
	return components.EmptyRoot(c, func() {
		components.EmptyHeader(c, func() {
			if media != nil {
				components.EmptyMedia(c, variant, media)
			}
			components.EmptyTitle(c, title)
			components.EmptyDescription(c, description)
		})
		components.EmptyContent(c, content)
	})
}
