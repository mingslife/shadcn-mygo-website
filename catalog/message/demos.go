package message

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/attachment"
	"github.com/mingslife/shadcn-mygo-website/catalog/internal/chattheme"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func svg(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + d + `</svg>`))
}

var (
	copyIcon  = svg(`<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>`)
	thumbUp   = svg(`<path d="M7 10v12"/><path d="M15 5.88 14 10h5.83a2 2 0 0 1 1.92 2.56l-2.33 8A2 2 0 0 1 17.5 22H4a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2h2.76a2 2 0 0 0 1.79-1.11L12 2a3.13 3.13 0 0 1 3 3.88Z"/>`)
	thumbDown = svg(`<path d="M17 14V2"/><path d="M9 18.12 10 14H4.17a2 2 0 0 1-1.92-2.56l2.33-8A2 2 0 0 1 6.5 2H20a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-2.76a2 2 0 0 0-1.79 1.11L12 22a3.13 3.13 0 0 1-3-3.88Z"/>`)
	retryIcon = svg(`<path d="M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M3 12a9 9 0 0 0 9 9 9.75 9.75 0 0 0 6.74-2.74L21 16"/><path d="M16 16h5v5"/>`)
	fileText  = svg(`<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M10 9H8"/><path d="M16 13H8"/><path d="M16 17H8"/>`)
	download  = svg(`<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" x2="12" y1="15" y2="3"/>`)
)

// stack is the docs' column: max-w-sm with the demos' vertical rhythm.
func stack(gap float32, content func()) {
	width := float32(ui.Current().Size().Get().Width) - 40
	if width < 0 {
		width = 0
	}
	if width > 384 {
		width = 384
	}
	e := chattheme.With(content)
	e.Style(s.Width(width)).Style(s.Gap(gap)).Style(s.PaddingY(48))
}

func Demo() {
	stack(24, func() {
		components.Message(components.MessageEnd,
			func() {
				components.MessageAvatarWith(components.MessageAvatarProps{Image: chattheme.Portrait("10"), Fallback: "ME"})
			},
			func() {
				components.MessageContent(components.MessageEnd, func() {
					components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "Deploying to prod real quick.")
				})
			})
		components.Message(components.MessageStart,
			func() {
				components.MessageAvatarWith(components.MessageAvatarProps{Image: chattheme.Portrait("02"), Fallback: "R"})
			},
			func() {
				components.MessageContent(components.MessageStart, func() {
					components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "It's 4:55 PM. On a Friday.")
				})
			})
		components.Message(components.MessageEnd,
			func() {
				components.MessageAvatarWith(components.MessageAvatarProps{Image: chattheme.Portrait("10"), Fallback: "ME"}).Style(s.Translate(0, -32))
			},
			func() {
				components.MessageContent(components.MessageEnd, func() {
					components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "It's a one-line change.")
					components.MessageFooter("Delivered")
				})
			})
		components.Message(components.MessageStart,
			func() {
				components.MessageAvatarWith(components.MessageAvatarProps{Image: chattheme.Portrait("02"), Fallback: "R"})
			},
			func() {
				components.MessageContent(components.MessageStart, func() {
					components.BubbleGroup(func() {
						components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "It's always a one-line change 😭.")
						components.Bubble(components.BubbleProps{Variant: components.BubbleMuted, Reactions: "👍"}, "Alright, let me take a look.")
					})
				})
			})
		components.MarkerWith(components.MarkerProps{Status: true}, func() {
			components.MarkerContentWith("Oliver is typing...", components.MarkerContentProps{Shimmer: true})
		})
	})
}

func Avatar() {
	stack(24, func() {
		components.Message(components.MessageStart,
			func() {
				components.MessageAvatarWith(components.MessageAvatarProps{Image: chattheme.Portrait("03"), Fallback: "R"})
			},
			func() {
				components.MessageContent(components.MessageStart, func() {
					components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "The build failed during dependency installation.")
				})
			})
		components.Message(components.MessageEnd,
			func() {
				components.MessageAvatarWith(components.MessageAvatarProps{Image: chattheme.Portrait("10"), Fallback: "R"})
			},
			func() {
				components.MessageContent(components.MessageEnd, func() {
					components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "Can you share the exact error?")
				})
			})
		components.Message(components.MessageStart,
			func() {
				components.MessageAvatarWith(components.MessageAvatarProps{Image: chattheme.Portrait("03"), Fallback: "R"})
			},
			func() {
				components.MessageContent(components.MessageStart, func() {
					components.BubbleGroup(func() {
						components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "Here's the error from the logs")
						components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "Something went wrong with the build. The libraries are not installed correctly. Try running the build again.")
					})
				})
			})
	})
}

func Group() {
	stack(24, func() {
		components.MessageGroup(func() {
			// An empty avatar slot keeps the earlier rows aligned with the
			// last one's avatar.
			components.Message(components.MessageStart, func() { components.MessageAvatar("") }, func() {
				components.MessageContent(components.MessageStart, func() {
					components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "I checked the registry addresses.")
				})
			})
			components.Message(components.MessageStart,
				func() {
					components.MessageAvatarWith(components.MessageAvatarProps{Image: chattheme.Portrait("02"), Fallback: "CN"})
				},
				func() {
					components.MessageContent(components.MessageStart, func() {
						components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "The component and example JSON now live under the UI registry.")
					})
				})
		})
	})
}

func HeaderFooter() {
	tk := theme.TokensOf()
	stack(32, func() {
		components.Message(components.MessageStart, nil, func() {
			components.MessageContent(components.MessageStart, func() {
				components.MessageHeader("Olivia")
				components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "I already checked the logs.")
			})
		})
		components.Message(components.MessageEnd, nil, func() {
			components.MessageContent(components.MessageEnd, func() {
				components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "Send the report to the team. Ping @shadcn if you need help.")
				components.MessageFooterWith(func() {
					ui.Text("Read").Style(s.FontSize(12), s.FontWeight(500), s.TextColor(tk.MutedForeground))
					ui.Text("Yesterday").Style(s.FontSize(12), s.FontWeight(400), s.TextColor(tk.MutedForeground))
				})
			})
		})
	})
}

func Actions() {
	tk := theme.TokensOf()
	stack(32, func() {
		components.Message(components.MessageStart, nil, func() {
			components.MessageContent(components.MessageStart, func() {
				components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "The install failure is coming from the workspace package.")
				components.MessageFooterWith(func() {
					components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIcon, Icon: copyIcon, Title: "Copy"})
					components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIcon, Icon: thumbUp, Title: "Like"})
					components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIcon, Icon: thumbDown, Title: "Dislike"})
				})
			})
		})
		components.Message(components.MessageEnd, nil, func() {
			components.MessageContent(components.MessageEnd, func() {
				components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "Okay drop me a link. Taking a look...")
				components.MessageFooterWith(func() {
					ui.Text("Failed to send").Style(s.FontSize(12), s.FontWeight(400), s.TextColor(tk.Destructive))
					components.Button("", components.ButtonProps{Variant: components.ButtonGhost, Size: components.ButtonSizeIconXS, Icon: retryIcon, Title: "Retry"}).Style(s.Radius(999))
				}).Style(s.Gap(8))
			})
		})
	})
}

func AttachmentDemo() {
	photos := attachment.Photos()
	stack(32, func() {
		components.Message(components.MessageEnd, nil, func() {
			components.MessageContent(components.MessageEnd, func() {
				components.Attachment(components.AttachmentProps{
					Image: photos[0], Vertical: true,
				})
				components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "Here's the image. Can you add it to the PDF? Use it for the cover page.")
			})
		})
		components.Message(components.MessageStart, nil, func() {
			components.MessageContent(components.MessageStart, func() {
				components.Bubble(components.BubbleProps{Variant: components.BubbleMuted}, "Done. Here's the PDF with the image added as the cover page.")
				// w-fit: the card hugs its content instead of stretching to the
				// message column's width.
				pdf := components.Attachment(components.AttachmentProps{
					Title: "sales-dashboard.pdf", Description: "PDF · 2.4 MB", Icon: fileText,
					Actions: func() {
						components.AttachmentAction(download, "Download")
					},
				})
				pdf.Style(s.AlignSelf(s.Start))
			})
		})
		components.Message(components.MessageEnd, nil, func() {
			components.MessageContent(components.MessageEnd, func() {
				components.Bubble(components.BubbleProps{Align: components.BubbleEnd}, "Thanks. Looks good.")
			})
		})
	})
}
