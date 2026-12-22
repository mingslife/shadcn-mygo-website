package inputgroup

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	group "github.com/mingslife/shadcn-mygo/components/inputgroup"
	"github.com/mingslife/shadcn-mygo/theme"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

var (
	searchIcon = svg(`<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`)
	eyeOffIcon = svg(`<path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49"/><path d="M14.084 14.158a3 3 0 0 1-4.242-4.242"/><path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143"/><path d="m2 2 20 20"/>`)
	mailIcon   = svg(`<rect width="20" height="16" x="2" y="4" rx="2"/><path d="m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7"/>`)
	cardIcon   = svg(`<rect width="20" height="14" x="2" y="5" rx="2"/><line x1="2" x2="22" y1="10" y2="10"/>`)
	checkIcon  = svg(`<path d="M20 6 9 17l-5-5"/>`)
	starIcon   = svg(`<path d="M11.525 2.295a.53.53 0 0 1 .95 0l2.31 4.679a2.123 2.123 0 0 0 1.595 1.16l5.166.756a.53.53 0 0 1 .294.904l-3.736 3.638a2.123 2.123 0 0 0-.611 1.878l.882 5.14a.53.53 0 0 1-.771.56l-4.618-2.428a2.122 2.122 0 0 0-1.973 0L6.396 21.01a.53.53 0 0 1-.77-.56l.881-5.139a2.122 2.122 0 0 0-.611-1.879L2.16 9.795a.53.53 0 0 1 .294-.906l5.165-.755a2.122 2.122 0 0 0 1.597-1.16z"/>`)
	// starFilled is the favorite star, filling in blue once toggled.
	starFilled   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11.525 2.295a.53.53 0 0 1 .95 0l2.31 4.679a2.123 2.123 0 0 0 1.595 1.16l5.166.756a.53.53 0 0 1 .294.904l-3.736 3.638a2.123 2.123 0 0 0-.611 1.878l.882 5.14a.53.53 0 0 1-.771.56l-4.618-2.428a2.122 2.122 0 0 0-1.973 0L6.396 21.01a.53.53 0 0 1-.77-.56l.881-5.139a2.122 2.122 0 0 0-.611-1.879L2.16 9.795a.53.53 0 0 1 .294-.906l5.165-.755a2.122 2.122 0 0 0 1.597-1.16z"/></svg>`))
	infoIcon     = svg(`<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>`)
	copyIcon     = svg(`<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>`)
	fileCodeIcon = svg(`<path d="M10 12.5 8 15l2 2.5"/><path d="m14 12.5 2 2.5-2 2.5"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7z"/>`)
	moreIcon     = svg(`<circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/>`)
	chevronDown  = svg(`<path d="m6 9 6 6 6-6"/>`)
	refreshIcon  = svg(`<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>`)
	enterIcon    = svg(`<polyline points="9 10 4 15 9 20"/><path d="M20 4v7a4 4 0 0 1-4 4H4"/>`)
	jsIcon       = svg(`<path d="M3 3h18v18H3z"/><path d="M12 12v6"/><path d="M12 18h-1.5a1.5 1.5 0 0 1-1.5-1.5"/><path d="M17 12h-2a1.5 1.5 0 0 0 0 3h1a1.5 1.5 0 0 1 0 3h-2"/>`)
)

// per-demo state
var (
	demoQuery                                   string
	startQuery                                  string
	endPassword                                 string
	blockName                                   string
	blockScript                                 string
	blockAmount                                 string
	blockPost                                   string
	iconSearch, iconEmail, iconCard1, iconCard2 string
	textAmount, textURL, textUser, textMessage  string
	btnQueryURL                                 string
	btnSecure, btnQuery                         string
	btnInfoOpen, btnFavorite                    bool
	btnCopiedUntil                              time.Time
	kbdQuery                                    string
	dropFile, dropQuery                         string
	dropFileOpen, dropQueryOpen                 bool
	spin1, spin2, spin3, spin4                  string
	editorCode                                  string
	customText                                  string
	rtlQuery, rtlSearch, rtlSave, rtlComment    string
)

// growSpacer pushes the rest of a block addon to the trailing edge, as ml-auto.
func growSpacer(c *ui.Context) {
	ui.Box(c).Grow(1).Height(1)
}

func demoWidth(c *ui.Context, limit float32) float32 {
	w, _ := c.Size()
	return min(limit, max(1, w-40))
}

func Demo(c *ui.Context) {
	components.InputGroup(c, &demoQuery, components.InputGroupProps{
		Width:       demoWidth(c, 320),
		Placeholder: "Search...",
		Start:       func() { components.InputGroupIcon(c, searchIcon) },
		End:         func() { components.InputGroupText(c, "12 results") },
	})
}

func InlineStart(c *ui.Context) {
	components.Field(c, components.FieldProps{
		Label:       "Input",
		Description: "Icon positioned at the start.",
	}, func() ui.Element {
		var control ui.Element
		components.InputGroup(c, &startQuery, components.InputGroupProps{
			Width:       demoWidth(c, 384),
			Control:     &control,
			Placeholder: "Search...",
			Start:       func() { components.InputGroupIcon(c, searchIcon) },
		})
		return control
	}).Width(demoWidth(c, 384))
}

func InlineEnd(c *ui.Context) {
	components.Field(c, components.FieldProps{
		Label:       "Input",
		Description: "Icon positioned at the end.",
	}, func() ui.Element {
		var control ui.Element
		components.InputGroup(c, &endPassword, components.InputGroupProps{
			Width:       demoWidth(c, 384),
			Control:     &control,
			Placeholder: "Enter password",
			Password:    true,
			End:         func() { components.InputGroupIcon(c, eyeOffIcon) },
		})
		return control
	}).Width(demoWidth(c, 384))
}

func BlockStart(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(demoWidth(c, 384)).Children(func() {
		components.FieldGroup(c, func() {
			components.Field(c, components.FieldProps{
				Label:       "Input",
				Description: "Header positioned above the input.",
			}, func() ui.Element {
				var control ui.Element
				components.InputGroup(c, &blockName, components.InputGroupProps{
					Control:     &control,
					Placeholder: "Enter your name",
					BlockStart:  func() { components.InputGroupText(c, "Full Name") },
				})
				return control
			})
			components.Field(c, components.FieldProps{
				Label:       "Textarea",
				Description: "Header positioned above the textarea.",
			}, func() ui.Element {
				var control ui.Element
				components.InputGroup(c, &blockScript, components.InputGroupProps{
					Control:     &control,
					Placeholder: "console.log('Hello, world!');",
					Textarea:    true,
					Mono:        true,
					BlockStart: func() {
						components.InputGroupIcon(c, fileCodeIcon)
						ui.Text(c, "script.js").Font("monospace").FontSize(14).TextColor(tk.MutedForeground)
						growSpacer(c)
						components.Button(c, "", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS, Icon: copyIcon, Title: "Copy"})
					},
				})
				return control
			})
		})
	})
}

func BlockEnd(c *ui.Context) {
	ui.Column(c).Width(demoWidth(c, 384)).Children(func() {
		components.FieldGroup(c, func() {
			components.Field(c, components.FieldProps{
				Label:       "Input",
				Description: "Footer positioned below the input.",
			}, func() ui.Element {
				var control ui.Element
				components.InputGroup(c, &blockAmount, components.InputGroupProps{
					Control:     &control,
					Placeholder: "Enter amount",
					BlockEnd:    func() { components.InputGroupText(c, "USD") },
				})
				return control
			})
			components.Field(c, components.FieldProps{
				Label:       "Textarea",
				Description: "Footer positioned below the textarea.",
			}, func() ui.Element {
				var control ui.Element
				components.InputGroup(c, &blockPost, components.InputGroupProps{
					Control:     &control,
					Placeholder: "Write a comment...",
					Textarea:    true,
					BlockEnd: func() {
						components.InputGroupText(c, "0/280")
						growSpacer(c)
						components.Button(c, "Post", components.ButtonProps{Size: components.ButtonSizeSM})
					},
				})
				return control
			})
		})
	})
}

func Icon(c *ui.Context) {
	ui.Column(c).Width(demoWidth(c, 384)).Gap(24).Children(func() {
		components.InputGroup(c, &iconSearch, components.InputGroupProps{
			Placeholder: "Search...",
			Start:       func() { components.InputGroupIcon(c, searchIcon) },
		})
		components.InputGroup(c, &iconEmail, components.InputGroupProps{
			Placeholder: "Enter your email",
			Start:       func() { components.InputGroupIcon(c, mailIcon) },
		})
		components.InputGroup(c, &iconCard1, components.InputGroupProps{
			Placeholder: "Card number",
			Start:       func() { components.InputGroupIcon(c, cardIcon) },
			End:         func() { components.InputGroupIcon(c, checkIcon) },
		})
		components.InputGroup(c, &iconCard2, components.InputGroupProps{
			Placeholder: "Card number",
			End: func() {
				components.InputGroupIcon(c, starIcon)
				components.InputGroupIcon(c, infoIcon)
			},
		})
	})
}

func Text(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(demoWidth(c, 384)).Gap(24).Children(func() {
		components.InputGroup(c, &textAmount, components.InputGroupProps{
			Placeholder: "0.00",
			Start:       func() { components.InputGroupText(c, "$") },
			End:         func() { components.InputGroupText(c, "USD") },
		})
		components.InputGroup(c, &textURL, components.InputGroupProps{
			Placeholder: "example.com",
			Start:       func() { components.InputGroupText(c, "https://") },
			End:         func() { components.InputGroupText(c, ".com") },
		})
		components.InputGroup(c, &textUser, components.InputGroupProps{
			Placeholder: "Enter your username",
			End:         func() { components.InputGroupText(c, "@company.com") },
		})
		components.InputGroup(c, &textMessage, components.InputGroupProps{
			Placeholder: "Enter your message",
			Textarea:    true,
			BlockEnd: func() {
				ui.Text(c, "120 characters left").FontSize(12).TextColor(tk.MutedForeground)
			},
		})
	})
}

func Button(c *ui.Context) {
	tk := theme.TokensOf(c)
	// The docs' InputGroupButton: 24px tall, radius-3 corners, 16px glyphs
	// taking the addon's muted color; the pill group rounds them fully.
	groupButton := func(title string, variant components.ButtonVariant, radius float32, glyph *ui.SVG, color ui.Color) ui.Element {
		b := components.Button(c, "", components.ButtonProps{
			Variant: variant, Size: components.ButtonSizeIconXS, Title: title,
		}).Radius(radius)
		b.Children(func() {
			icon := ui.Icon(c, glyph).FontSize(16)
			if color != ui.Transparent {
				icon.TextColor(color)
			} else if variant == components.ButtonGhost {
				icon.TextColor(tk.MutedForeground)
			}
		})
		return b
	}
	ui.Column(c).Width(demoWidth(c, 384)).Gap(24).Children(func() {
		// Copy reports through the check glyph for a moment, as the docs' hook.
		// The url shows as a readOnly placeholder, muted.
		copied := c.Now().Before(btnCopiedUntil)
		components.InputGroup(c, &btnQueryURL, components.InputGroupProps{
			Placeholder: "https://x.com/shadcn",
			End: func() {
				glyph := copyIcon
				if copied {
					glyph = checkIcon
				}
				if groupButton("Copy", components.ButtonGhost, tk.Radius-3, glyph, ui.Transparent).Clicked() {
					c.WriteClipboard("https://x.com/shadcn")
					btnCopiedUntil = c.Now().Add(1500 * time.Millisecond)
					c.After(1500 * time.Millisecond)
				}
			},
		})
		// The pill group swaps the radius, as [--radius:9999px].
		var infoBtn ui.Element
		components.InputGroup(c, &btnSecure, components.InputGroupProps{
			Radius: 999,
			Start: func() {
				infoBtn = groupButton("Info", components.ButtonSecondary, 999, infoIcon, ui.Transparent)
				components.InputGroupText(c, "https://").FontWeight(500)
			},
			End: func() {
				// The favorite star fills blue while the button stays ghost,
				// as data-[favorite=true]:fill-blue-600.
				glyph, color := starIcon, ui.Transparent
				if btnFavorite {
					glyph = starFilled
					color = theme.OKLCH(0.546, 0.245, 262.881)
				}
				if groupButton("Favorite", components.ButtonGhost, 999, glyph, color).Clicked() {
					btnFavorite = !btnFavorite
				}
			},
		})
		components.Popover(c, infoBtn, &btnInfoOpen, components.PopoverProps{Width: 260}, func() {
			ui.Column(c).Gap(4).Children(func() {
				ui.Text(c, "Your connection is not secure.").FontSize(14).FontWeight(500)
				ui.Text(c, "You should not enter any sensitive information on this site.").FontSize(14).TextColor(tk.MutedForeground)
			})
		})
		components.InputGroup(c, &btnQuery, components.InputGroupProps{
			Placeholder: "Type to search...",
			End: func() {
				components.Button(c, "Search", components.ButtonProps{
					Variant: components.ButtonSecondary, Size: components.ButtonSizeXS,
				}).Height(24).PaddingX(6).Radius(tk.Radius - 3).FontSize(14)
			},
		})
	})
}

func Kbd(c *ui.Context) {
	components.InputGroup(c, &kbdQuery, components.InputGroupProps{
		Width:       demoWidth(c, 384),
		Placeholder: "Search...",
		Start:       func() { components.InputGroupIcon(c, searchIcon) },
		End:         func() { components.Kbd(c, "⌘K") },
	})
}

func Dropdown(c *ui.Context) {
	ui.Column(c).Width(demoWidth(c, 384)).Gap(16).Children(func() {
		var moreBtn ui.Element
		components.InputGroup(c, &dropFile, components.InputGroupProps{
			Placeholder: "Enter file name",
			End: func() {
				moreBtn = components.Button(c, "", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS, Icon: moreIcon, Title: "More"})
			},
		})
		components.DropdownMenu(c, moreBtn, &dropFileOpen, components.DropdownMenuProps{}, func() {
			components.DropdownMenuItem(c, "Settings", components.DropdownMenuItemProps{})
			components.DropdownMenuItem(c, "Copy path", components.DropdownMenuItemProps{})
			components.DropdownMenuItem(c, "Open location", components.DropdownMenuItemProps{})
		})
		var searchInBtn ui.Element
		components.InputGroup(c, &dropQuery, components.InputGroupProps{
			Placeholder: "Enter search query",
			End: func() {
				searchInBtn = components.Button(c, "Search In...", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeXS, Icon: chevronDown, IconEnd: true})
			},
		})
		components.DropdownMenu(c, searchInBtn, &dropQueryOpen, components.DropdownMenuProps{}, func() {
			components.DropdownMenuItem(c, "Documentation", components.DropdownMenuItemProps{})
			components.DropdownMenuItem(c, "Blog Posts", components.DropdownMenuItemProps{})
			components.DropdownMenuItem(c, "Changelog", components.DropdownMenuItemProps{})
		})
	})
}

func Spinner(c *ui.Context) {
	ui.Column(c).Width(demoWidth(c, 384)).Gap(16).Children(func() {
		components.InputGroup(c, &spin1, components.InputGroupProps{
			Placeholder: "Searching...",
			End:         func() { components.Spinner(c) },
		})
		components.InputGroup(c, &spin2, components.InputGroupProps{
			Placeholder: "Processing...",
			Start:       func() { components.Spinner(c) },
		})
		components.InputGroup(c, &spin3, components.InputGroupProps{
			Placeholder: "Saving changes...",
			End: func() {
				components.InputGroupText(c, "Saving...")
				components.Spinner(c)
			},
		})
		components.InputGroup(c, &spin4, components.InputGroupProps{
			Placeholder: "Refreshing data...",
			Start:       func() { components.Spinner(c) },
			End:         func() { components.InputGroupText(c, "Please wait...") },
		})
	})
}

func Textarea(c *ui.Context) {
	tk := theme.TokensOf(c)
	components.InputGroup(c, &editorCode, components.InputGroupProps{
		Width:            demoWidth(c, 448),
		Placeholder:      "console.log('Hello, world!');",
		Textarea:         true,
		Mono:             true,
		MinHeight:        200,
		BlockStartBorder: true,
		BlockEndBorder:   true,
		BlockStart: func() {
			components.InputGroupIcon(c, jsIcon)
			ui.Text(c, "script.js").Font("monospace").FontSize(14).FontWeight(500).TextColor(tk.MutedForeground)
			growSpacer(c)
			components.Button(c, "", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS, Icon: refreshIcon, Title: "Refresh"})
			components.Button(c, "", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS, Icon: copyIcon, Title: "Copy"})
		},
		BlockEnd: func() {
			components.InputGroupText(c, "Line 1, Column 1")
			growSpacer(c)
			components.Button(c, "Run", components.ButtonProps{Size: components.ButtonSizeSM, Icon: enterIcon, IconEnd: true})
		},
	})
}

func Custom(c *ui.Context) {
	// Supply a custom control: its focus state drives the group ring.
	group.Custom(c, group.Props{
		Width:    demoWidth(c, 384),
		Textarea: true,
		BlockEnd: func() {
			growSpacer(c)
			components.Button(c, "Submit", components.ButtonProps{Size: components.ButtonSizeSM})
		},
	}, func() ui.Element {
		return ui.TextAreaBase(c, &customText).
			Lines(3, 1<<20).MinHeight(64).FillWidth().Padding(8, 10).
			Placeholder("Autoresize textarea...").FontSize(14).
			TextColor(theme.TokensOf(c).Foreground).
			FocusRing(false).Border(0, ui.Transparent).Background(ui.Transparent)
	})
}

type rtlLocale struct {
	search, results, searching, saving, savingChanges string
	label, placeholder, count, post, description      string
}

var rtlLocales = []rtlLocale{
	{"Search...", "12 results", "Searching...", "Saving...", "Saving changes...", "Textarea", "Write a comment...", "0/280", "Post", "Footer positioned below the textarea."},
	{"بحث...", "١٢ نتيجة", "جاري البحث...", "جاري الحفظ...", "جاري حفظ التغييرات...", "منطقة النص", "اكتب تعليقًا...", "٠/٢٨٠", "نشر", "تذييل موضع أسفل منطقة النص."},
	{"חפש...", "12 תוצאות", "מחפש...", "שומר...", "שומר שינויים...", "אזור טקסט", "כתוב תגובה...", "0/280", "פרסם", "כותרת תחתונה ממוקמת מתחת לאזור הטקסט."},
}

func RTL(c *ui.Context) {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	page := ui.Column(c).Fill()
	selected := ui.Local(page, "language", func() string { return languages[1] })
	page.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		index := 0
		for i, lang := range languages {
			if lang == *selected {
				index = i
			}
		}
		locale := rtlLocales[index]
		dir := components.DirectionLeftToRight
		if index != 0 {
			dir = components.DirectionRightToLeft
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Children(func() {
				ui.Column(c).Width(demoWidth(c, 384)).Gap(24).Children(func() {
					components.InputGroup(c, &rtlQuery, components.InputGroupProps{
						Width:       demoWidth(c, 320),
						Placeholder: locale.search,
						Start:       func() { components.InputGroupIcon(c, searchIcon) },
						End:         func() { components.InputGroupText(c, locale.results) },
					})
					components.InputGroup(c, &rtlSearch, components.InputGroupProps{
						Placeholder: locale.searching,
						End:         func() { components.Spinner(c) },
					})
					components.InputGroup(c, &rtlSave, components.InputGroupProps{
						Placeholder: locale.savingChanges,
						End: func() {
							components.InputGroupText(c, locale.saving)
							components.Spinner(c)
						},
					})
					components.Field(c, components.FieldProps{
						Label:       locale.label,
						Description: locale.description,
					}, func() ui.Element {
						var control ui.Element
						components.InputGroup(c, &rtlComment, components.InputGroupProps{
							Control:     &control,
							Placeholder: locale.placeholder,
							Textarea:    true,
							BlockEnd: func() {
								components.InputGroupText(c, locale.count)
								growSpacer(c)
								components.Button(c, locale.post, components.ButtonProps{Size: components.ButtonSizeSM})
							},
						})
						return control
					})
				})
			})
		}).FillWidth().Grow(1)
	})
}
