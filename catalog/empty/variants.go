package empty

import (
	s "github.com/egoist/mygo/style"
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

func Outline() {
	tk := theme.TokensOf()
	width := ui.Current().Size().Get().Width
	pad := float32(24)
	if width >= 480 {
		pad = 40
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(pad)).Children(func() {
		simple("Cloud Storage Empty", "Upload files to your cloud storage to access them anywhere.",
			components.EmptyMediaIcon, func() { ui.Icon(cloud) }, func() {
				components.Button("Upload Files", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM})
			}).Style(s.Width(s.Fill), s.Height(s.Fill), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(tk.Border))
	})
}

func Background() {
	tk := theme.TokensOf()
	components.EmptyRoot(func() {
		components.EmptyHeader(func() {
			components.EmptyMedia(components.EmptyMediaIcon, func() { ui.Icon(bell) })
			components.EmptyTitle("No Notifications")
			components.EmptyDescription("You're all caught up. New notifications will appear here.").Style(s.MaxWidth(320))
		})
		components.EmptyContent(func() {
			components.Button("Refresh", components.ButtonProps{Variant: components.ButtonOutline, Icon: refresh})
		})
	}).Style(s.Width(s.Fill), s.Height(s.Fill)).Style(s.Background(theme.Over(tk.Background, tk.Muted.Alpha(.3))))
}

func Avatar() {
	simple("User Offline", "This user is currently offline. You can leave a message to notify them or try again later.",
		components.EmptyMediaDefault, func() {
			components.Avatar(components.AvatarProps{Size: components.AvatarExtraLarge, Image: avatarDemo.ShadcnGrayPortrait(), Fallback: "LR"})
		}, func() {
			components.Button("Leave Message", components.ButtonProps{Size: components.ButtonSizeSM})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
}

func AvatarGroup() {
	simple("No Team Members", "Invite your team to collaborate on this project.",
		components.EmptyMediaDefault, func() {
			components.AvatarGroup(func() {
				for i, portrait := range avatarDemo.TeamPortraits() {
					components.Avatar(components.AvatarProps{
						Size: components.AvatarExtraLarge, Image: portrait, Ring: true,
						Fallback: [...]string{"CN", "LR", "ER"}[i],
					})
				}
			})
		}, func() {
			components.Button("Invite Members", components.ButtonProps{Size: components.ButtonSizeSM, Icon: plus})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
}

func InputGroup() {
	page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	query := ui.NewSignal("")
	width := ui.Current().Size().Get().Width
	inputWidth := min(384, max(1, width-48))
	if width >= 480 {
		inputWidth *= .75
	}
	page.Children(func() {
		simple("404 - Not Found", "The page you're looking for doesn't exist. Try searching for what you need below.",
			components.EmptyMediaDefault, nil, func() {
				components.InputGroup(query, components.InputGroupProps{
					Width: inputWidth, Placeholder: "Try searching for pages...",
					Start: func() { components.InputGroupIcon(search) },
					End:   func() { components.Kbd("/") },
				})
				ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(4)).Children(func() {
					components.EmptyDescription("Need help?")
					ui.ButtonBase().Role(ui.RoleLink).Style(s.Cursor(s.CursorPointer)).Children(func() {
						components.EmptyDescription("Contact support").Style(s.Underline(true)).Style(s.UnderlineOffset(4))
					})
				})
			}).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

func simple(title, description string, variant components.EmptyMediaVariant, media, content func()) ui.Element {
	return components.EmptyRoot(func() {
		components.EmptyHeader(func() {
			if media != nil {
				components.EmptyMedia(variant, media)
			}
			components.EmptyTitle(title)
			components.EmptyDescription(description)
		})
		components.EmptyContent(content)
	})
}
