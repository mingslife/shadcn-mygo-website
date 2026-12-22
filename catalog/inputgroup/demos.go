package inputgroup

import (
	"time"

	s "github.com/egoist/mygo/style"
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
	demoQuery                                   = ui.NewSignal("")
	startQuery                                  = ui.NewSignal("")
	endPassword                                 = ui.NewSignal("")
	blockName                                   = ui.NewSignal("")
	blockScript                                 = ui.NewSignal("")
	blockAmount                                 = ui.NewSignal("")
	blockPost                                   = ui.NewSignal("")
	iconSearch, iconEmail, iconCard1, iconCard2 = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	textAmount, textURL, textUser, textMessage  = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	btnQueryURL                                 = ui.NewSignal("")
	btnSecure, btnQuery                         = ui.NewSignal(""), ui.NewSignal("")
	btnInfoOpen, btnFavorite, btnCopied         = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	kbdQuery                                    = ui.NewSignal("")
	dropFile, dropQuery                         = ui.NewSignal(""), ui.NewSignal("")
	dropFileOpen, dropQueryOpen                 = ui.NewSignal(false), ui.NewSignal(false)
	spin1, spin2, spin3, spin4                  = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	editorCode                                  = ui.NewSignal("")
	customText                                  = ui.NewSignal("")
	rtlQuery, rtlSearch, rtlSave, rtlComment    = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
)

// growSpacer pushes the rest of a block addon to the trailing edge, as ml-auto.
func growSpacer() {
	ui.Box().Style(s.Grow(1), s.Height(1))
}

func demoWidth(limit float32) float32 {
	w := ui.Current().Size().Get().Width
	return min(limit, max(1, w-40))
}

func Demo() {
	components.InputGroup(demoQuery, components.InputGroupProps{
		Width:       demoWidth(320),
		Placeholder: "Search...",
		Start:       func() { components.InputGroupIcon(searchIcon) },
		End:         func() { components.InputGroupText("12 results") },
	})
}

func InlineStart() {
	components.Field(components.FieldProps{
		Label:       "Input",
		Description: "Icon positioned at the start.",
	}, func() ui.Element {
		var control ui.Element
		components.InputGroup(startQuery, components.InputGroupProps{
			Width:       demoWidth(384),
			Control:     &control,
			Placeholder: "Search...",
			Start:       func() { components.InputGroupIcon(searchIcon) },
		})
		return control
	}).Style(s.Width(demoWidth(384)))
}

func InlineEnd() {
	components.Field(components.FieldProps{
		Label:       "Input",
		Description: "Icon positioned at the end.",
	}, func() ui.Element {
		var control ui.Element
		components.InputGroup(endPassword, components.InputGroupProps{
			Width:       demoWidth(384),
			Control:     &control,
			Placeholder: "Enter password",
			Password:    true,
			End:         func() { components.InputGroupIcon(eyeOffIcon) },
		})
		return control
	}).Style(s.Width(demoWidth(384)))
}

func BlockStart() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(demoWidth(384))).Children(func() {
		components.FieldGroup(func() {
			components.Field(components.FieldProps{
				Label:       "Input",
				Description: "Header positioned above the input.",
			}, func() ui.Element {
				var control ui.Element
				components.InputGroup(blockName, components.InputGroupProps{
					Control:     &control,
					Placeholder: "Enter your name",
					BlockStart:  func() { components.InputGroupText("Full Name") },
				})
				return control
			})
			components.Field(components.FieldProps{
				Label:       "Textarea",
				Description: "Header positioned above the textarea.",
			}, func() ui.Element {
				var control ui.Element
				components.InputGroup(blockScript, components.InputGroupProps{
					Control:     &control,
					Placeholder: "console.log('Hello, world!');",
					Textarea:    true,
					Mono:        true,
					BlockStart: func() {
						components.InputGroupIcon(fileCodeIcon)
						ui.Text("script.js").Style(s.Font("monospace"), s.FontSize(14), s.TextColor(tk.MutedForeground))
						growSpacer()
						components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS, Icon: copyIcon, Title: "Copy"})
					},
				})
				return control
			})
		})
	})
}

func BlockEnd() {
	ui.Column().Style(s.Width(demoWidth(384))).Children(func() {
		components.FieldGroup(func() {
			components.Field(components.FieldProps{
				Label:       "Input",
				Description: "Footer positioned below the input.",
			}, func() ui.Element {
				var control ui.Element
				components.InputGroup(blockAmount, components.InputGroupProps{
					Control:     &control,
					Placeholder: "Enter amount",
					BlockEnd:    func() { components.InputGroupText("USD") },
				})
				return control
			})
			components.Field(components.FieldProps{
				Label:       "Textarea",
				Description: "Footer positioned below the textarea.",
			}, func() ui.Element {
				var control ui.Element
				components.InputGroup(blockPost, components.InputGroupProps{
					Control:     &control,
					Placeholder: "Write a comment...",
					Textarea:    true,
					BlockEnd: func() {
						components.InputGroupText("0/280")
						growSpacer()
						components.Button("Post", components.ButtonProps{Size: components.ButtonSizeSM})
					},
				})
				return control
			})
		})
	})
}

func Icon() {
	ui.Column().Style(s.Width(demoWidth(384)), s.Gap(24)).Children(func() {
		components.InputGroup(iconSearch, components.InputGroupProps{
			Placeholder: "Search...",
			Start:       func() { components.InputGroupIcon(searchIcon) },
		})
		components.InputGroup(iconEmail, components.InputGroupProps{
			Placeholder: "Enter your email",
			Start:       func() { components.InputGroupIcon(mailIcon) },
		})
		components.InputGroup(iconCard1, components.InputGroupProps{
			Placeholder: "Card number",
			Start:       func() { components.InputGroupIcon(cardIcon) },
			End:         func() { components.InputGroupIcon(checkIcon) },
		})
		components.InputGroup(iconCard2, components.InputGroupProps{
			Placeholder: "Card number",
			End: func() {
				components.InputGroupIcon(starIcon)
				components.InputGroupIcon(infoIcon)
			},
		})
	})
}

func Text() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(demoWidth(384)), s.Gap(24)).Children(func() {
		components.InputGroup(textAmount, components.InputGroupProps{
			Placeholder: "0.00",
			Start:       func() { components.InputGroupText("$") },
			End:         func() { components.InputGroupText("USD") },
		})
		components.InputGroup(textURL, components.InputGroupProps{
			Placeholder: "example.com",
			Start:       func() { components.InputGroupText("https://") },
			End:         func() { components.InputGroupText(".com") },
		})
		components.InputGroup(textUser, components.InputGroupProps{
			Placeholder: "Enter your username",
			End:         func() { components.InputGroupText("@company.com") },
		})
		components.InputGroup(textMessage, components.InputGroupProps{
			Placeholder: "Enter your message",
			Textarea:    true,
			BlockEnd: func() {
				ui.Text("120 characters left").Style(s.FontSize(12), s.TextColor(tk.MutedForeground))
			},
		})
	})
}

func Button() {
	c := ui.Current()
	tk := theme.TokensOf()
	// The docs' InputGroupButton: 24px tall, radius-3 corners, 16px glyphs
	// taking the addon's muted color; the pill group rounds them fully.
	groupButton := func(title string, variant components.ButtonVariant, radius float32, glyph *ui.SVG, color s.Color) ui.Element {
		b := components.Button("", components.ButtonProps{
			Variant: variant, Size: components.ButtonSizeIconXS, Title: title,
		}).Style(s.Radius(radius))
		b.Children(func() {
			icon := ui.Icon(glyph).Style(s.FontSize(16))
			if color != s.Transparent {
				icon.Style(s.TextColor(color))
			} else if variant == components.ButtonGhost {
				icon.Style(s.TextColor(tk.MutedForeground))
			}
		})
		return b
	}
	ui.Column().Style(s.Width(demoWidth(384)), s.Gap(24)).Children(func() {
		// Copy reports through the check glyph for a moment, as the docs' hook.
		// The url shows as a readOnly placeholder, muted.
		components.InputGroup(btnQueryURL, components.InputGroupProps{
			Placeholder: "https://x.com/shadcn",
			End: func() {
				ui.Dynamic(func() {
					glyph := copyIcon
					if btnCopied.Get() {
						glyph = checkIcon
					}
					groupButton("Copy", components.ButtonGhost, tk.Radius-3, glyph, s.Transparent).OnClick(func() {
						c.WriteClipboard("https://x.com/shadcn")
						btnCopied.Set(true)
						c.After(1500*time.Millisecond, func() { btnCopied.Set(false) })
					})
				})
			},
		})
		// The pill group swaps the radius, as [--radius:9999px].
		var infoBtn ui.Element
		components.InputGroup(btnSecure, components.InputGroupProps{
			Radius: 999,
			Start: func() {
				infoBtn = groupButton("Info", components.ButtonSecondary, 999, infoIcon, s.Transparent)
				components.InputGroupText("https://").Style(s.FontWeight(500))
			},
			End: func() {
				ui.Dynamic(func() {
					// The favorite star fills blue while the button stays ghost,
					// as data-[favorite=true]:fill-blue-600.
					glyph, color := starIcon, s.Transparent
					if btnFavorite.Get() {
						glyph = starFilled
						color = theme.OKLCH(0.546, 0.245, 262.881)
					}
					groupButton("Favorite", components.ButtonGhost, 999, glyph, color).OnClick(func() {
						btnFavorite.Set(!btnFavorite.Peek())
					})
				})
			},
		})
		components.Popover(infoBtn, btnInfoOpen, components.PopoverProps{Width: 260}, func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text("Your connection is not secure.").Style(s.FontSize(14), s.FontWeight(500))
				ui.Text("You should not enter any sensitive information on this site.").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
			})
		})
		components.InputGroup(btnQuery, components.InputGroupProps{
			Placeholder: "Type to search...",
			End: func() {
				components.Button("Search", components.ButtonProps{
					Variant: components.ButtonSecondary, Size: components.ButtonSizeXS,
				}).Style(s.Height(24)).Style(s.PaddingX(6)).Style(s.Radius(tk.Radius - 3)).Style(s.FontSize(14))
			},
		})
	})
}

func Kbd() {
	components.InputGroup(kbdQuery, components.InputGroupProps{
		Width:       demoWidth(384),
		Placeholder: "Search...",
		Start:       func() { components.InputGroupIcon(searchIcon) },
		End:         func() { components.Kbd("⌘K") },
	})
}

func Dropdown() {
	ui.Column().Style(s.Width(demoWidth(384)), s.Gap(16)).Children(func() {
		var moreBtn ui.Element
		components.InputGroup(dropFile, components.InputGroupProps{
			Placeholder: "Enter file name",
			End: func() {
				moreBtn = components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS, Icon: moreIcon, Title: "More"})
			},
		})
		components.DropdownMenu(moreBtn, dropFileOpen, components.DropdownMenuProps{}, func() {
			components.DropdownMenuItem("Settings", components.DropdownMenuItemProps{})
			components.DropdownMenuItem("Copy path", components.DropdownMenuItemProps{})
			components.DropdownMenuItem("Open location", components.DropdownMenuItemProps{})
		})
		var searchInBtn ui.Element
		components.InputGroup(dropQuery, components.InputGroupProps{
			Placeholder: "Enter search query",
			End: func() {
				searchInBtn = components.Button("Search In...", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeXS, Icon: chevronDown, IconEnd: true})
			},
		})
		components.DropdownMenu(searchInBtn, dropQueryOpen, components.DropdownMenuProps{}, func() {
			components.DropdownMenuItem("Documentation", components.DropdownMenuItemProps{})
			components.DropdownMenuItem("Blog Posts", components.DropdownMenuItemProps{})
			components.DropdownMenuItem("Changelog", components.DropdownMenuItemProps{})
		})
	})
}

func Spinner() {
	ui.Column().Style(s.Width(demoWidth(384)), s.Gap(16)).Children(func() {
		components.InputGroup(spin1, components.InputGroupProps{
			Placeholder: "Searching...",
			End:         func() { components.Spinner() },
		})
		components.InputGroup(spin2, components.InputGroupProps{
			Placeholder: "Processing...",
			Start:       func() { components.Spinner() },
		})
		components.InputGroup(spin3, components.InputGroupProps{
			Placeholder: "Saving changes...",
			End: func() {
				components.InputGroupText("Saving...")
				components.Spinner()
			},
		})
		components.InputGroup(spin4, components.InputGroupProps{
			Placeholder: "Refreshing data...",
			Start:       func() { components.Spinner() },
			End:         func() { components.InputGroupText("Please wait...") },
		})
	})
}

func Textarea() {
	tk := theme.TokensOf()
	components.InputGroup(editorCode, components.InputGroupProps{
		Width:            demoWidth(448),
		Placeholder:      "console.log('Hello, world!');",
		Textarea:         true,
		Mono:             true,
		MinHeight:        200,
		BlockStartBorder: true,
		BlockEndBorder:   true,
		BlockStart: func() {
			components.InputGroupIcon(jsIcon)
			ui.Text("script.js").Style(s.Font("monospace"), s.FontSize(14), s.FontWeight(500), s.TextColor(tk.MutedForeground))
			growSpacer()
			components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS, Icon: refreshIcon, Title: "Refresh"})
			components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS, Icon: copyIcon, Title: "Copy"})
		},
		BlockEnd: func() {
			components.InputGroupText("Line 1, Column 1")
			growSpacer()
			components.Button("Run", components.ButtonProps{Size: components.ButtonSizeSM, Icon: enterIcon, IconEnd: true})
		},
	})
}

func Custom() {
	// Supply a custom control: its focus state drives the group ring.
	group.Custom(group.Props{
		Width:    demoWidth(384),
		Textarea: true,
		BlockEnd: func() {
			growSpacer()
			components.Button("Submit", components.ButtonProps{Size: components.ButtonSizeSM})
		},
	}, func() ui.Element {
		return ui.TextAreaBase(customText).
			Lines(3, 1<<20).
			Placeholder("Autoresize textarea...").Style(s.MinHeight(64), s.Width(s.Fill), s.Padding(8, 10), s.FontSize(14), s.TextColor(theme.TokensOf().Foreground), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent)).FocusRing(false)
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

func RTL() {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	selected := ui.NewSignal(languages[1])
	page.Children(func() {
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center),
			s.BorderColor(func() s.Color { return theme.TokensOf().Border }), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		ui.Dynamic(func() {
			index := 0
			for i, lang := range languages {
				if lang == selected.Get() {
					index = i
				}
			}
			locale := rtlLocales[index]
			dir := components.DirectionLeftToRight
			if index != 0 {
				dir = components.DirectionRightToLeft
			}
			components.DirectionProvider(dir, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Column().Style(s.Width(demoWidth(384)), s.Gap(24)).Children(func() {
						components.InputGroup(rtlQuery, components.InputGroupProps{
							Width:       demoWidth(320),
							Placeholder: locale.search,
							Start:       func() { components.InputGroupIcon(searchIcon) },
							End:         func() { components.InputGroupText(locale.results) },
						})
						components.InputGroup(rtlSearch, components.InputGroupProps{
							Placeholder: locale.searching,
							End:         func() { components.Spinner() },
						})
						components.InputGroup(rtlSave, components.InputGroupProps{
							Placeholder: locale.savingChanges,
							End: func() {
								components.InputGroupText(locale.saving)
								components.Spinner()
							},
						})
						components.Field(components.FieldProps{
							Label:       locale.label,
							Description: locale.description,
						}, func() ui.Element {
							var control ui.Element
							components.InputGroup(rtlComment, components.InputGroupProps{
								Control:     &control,
								Placeholder: locale.placeholder,
								Textarea:    true,
								BlockEnd: func() {
									components.InputGroupText(locale.count)
									growSpacer()
									components.Button(locale.post, components.ButtonProps{Size: components.ButtonSizeSM})
								},
							})
							return control
						})
					})
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
