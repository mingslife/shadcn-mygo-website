package dropdownmenu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	avatarDemo "github.com/mingslife/shadcn-mygo-website/catalog/avatar"
	"github.com/mingslife/shadcn-mygo/components"
)

func Avatar() {
	b := components.Button("", components.ButtonProps{
		Variant: components.ButtonGhost, Size: components.ButtonSizeIcon, Title: "Open account menu",
	}).Style(s.Radius(999))
	b.Children(func() {
		components.Avatar(components.AvatarProps{Image: avatarDemo.ShadcnPortrait(), Fallback: "LR"})
	})
	show(b, 128, true,
		action("Account", badge), action("Billing", card), action("Notifications", bell), rule,
		action("Sign Out", logout))
}

func Complex() {
	b := button("Complex Menu")
	s := struct {
		notifications
		theme *ui.Signal[string]
	}{
		notifications: notifications{email: ui.NewSignal(true), sms: ui.NewSignal(false), push: ui.NewSignal(true)},
		theme:         ui.NewSignal("light"),
	}
	show(b, 176, false,
		heading("File"),
		command("New File", "⌘N", file), command("New Folder", "⇧⌘N", folder),
		sub("Open Recent", folderOpen,
			heading("Recent Projects"), action("Project Alpha", code), action("Project Beta", code),
			sub("More Projects", more, action("Project Gamma", code), action("Project Delta", code)),
			rule, action("Browse...", folderSearch)),
		rule, command("Save", "⌘S", save), command("Export", "⇧⌘E", download),
		rule, heading("View"),
		toggle("Show Sidebar", s.email, eye, false), toggle("Show Status Bar", s.sms, layout, false),
		sub("Theme", palette, heading("Appearance"),
			radio("Light", "light", s.theme, sun), radio("Dark", "dark", s.theme, moon), radio("System", "system", s.theme, monitor)),
		rule, heading("Account"),
		command("Profile", "⇧⌘P", user), action("Billing", card),
		sub("Settings", settings, heading("Preferences"), action("Keyboard Shortcuts", keyboard), action("Language", language),
			sub("Notifications", bell, heading("Notification Types"),
				toggle("Push Notifications", s.push, bell, false), toggle("Email Notifications", s.email, mail, false)),
			rule, action("Privacy & Security", shield)),
		rule, action("Help & Support", help), action("Documentation", textFile),
		rule, danger("Sign Out", "⇧⌘Q", logout))
}
