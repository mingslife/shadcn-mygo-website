package aielements

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func toolRow(open *ui.Signal[bool], status components.TraceStatus, title, output string) {
	if output == "" {
		components.TraceLine(terminalIcon, title, "", status)
		return
	}
	components.TraceCollapsible(open, terminalIcon, title, "", status, func() {
		codeSmall(output)
	})
}

// ToolDemo plays the scripted package-manager tool calls: each step runs as
// a plain line, then folds its output into a code block when it settles.
func ToolDemo() {
	c := ui.Current()
	step := ui.NewSignal(0)
	openNode := ui.NewSignal(false)
	openNpm := ui.NewSignal(false)
	openErr := ui.NewSignal(true)
	replay := func() {
		step.Set(1)
		openErr.Set(false)
		c.After(700*time.Millisecond, func() {
			if step.Peek() == 1 {
				step.Set(2)
			}
		})
		c.After(1400*time.Millisecond, func() {
			if step.Peek() == 2 {
				step.Set(3)
			}
		})
		c.After(2100*time.Millisecond, func() {
			if step.Peek() == 3 {
				openErr.Set(true)
				step.Set(4)
			}
		})
	}
	ui.Column().Style(s.Width(previewWidth(384)), s.Gap(16), s.PaddingY(24), s.MinHeight(288)).Children(func() {
		components.Message(components.MessageEnd, nil, func() {
			components.MessageContent(components.MessageEnd, func() {
				components.Bubble(components.BubbleProps{Align: components.BubbleEnd, Variant: components.BubbleMuted}, "Which package managers are installed?")
			})
		})
		components.Message(components.MessageStart, nil, func() {
			components.MessageContent(components.MessageStart, func() {
				ui.Dynamic(func() {
					n := step.Get()
					components.Trace(func() {
						switch n {
						case 0:
							toolRow(openNode, components.TraceDone, "Ran node --version", "v24.18.0")
							toolRow(openNpm, components.TraceDone, "Ran npm --version", "11.6.2")
							toolRow(openErr, components.TraceError, "Failed to run pnpm --version", "command not found: pnpm")
						case 1:
							components.TraceLine(terminalIcon, "Running node --version", "", components.TraceRunning)
						case 2:
							toolRow(openNode, components.TraceDone, "Ran node --version", "v24.18.0")
							components.TraceLine(terminalIcon, "Running npm --version", "", components.TraceRunning)
						case 3:
							toolRow(openNode, components.TraceDone, "Ran node --version", "v24.18.0")
							toolRow(openNpm, components.TraceDone, "Ran npm --version", "11.6.2")
							components.TraceLine(terminalIcon, "Running pnpm --version", "", components.TraceRunning)
						default:
							toolRow(openNode, components.TraceDone, "Ran node --version", "v24.18.0")
							toolRow(openNpm, components.TraceDone, "Ran npm --version", "11.6.2")
							toolRow(openErr, components.TraceError, "Failed to run pnpm --version", "command not found: pnpm")
						}
					})
					if n == 0 || n == 4 {
						paragraph("Node 24 and npm 11 are installed. pnpm is not.")
					}
				})
			}).Style(s.Gap(16))
		})
		ui.Dynamic(func() {
			if n := step.Get(); n != 0 && n != 4 {
				return
			}
			components.Button("Replay", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM}).
				Style(s.Radius(999)).OnClick(replay)
		})
	})
}

// ToolStates shows a settled run, an error, a denied call and a call still
// running.
func ToolStates() {
	open1 := ui.NewSignal(false)
	open2 := ui.NewSignal(false)
	ui.Column().Style(s.Width(previewWidth(384)), s.PaddingY(24)).Children(func() {
		components.Trace(func() {
			components.TraceCollapsible(open1, terminalIcon, "Ran git status --short", "", components.TraceDone, func() {
				codeSmall(" M app/api/chat/route.ts\n M components/chat.tsx")
			})
			components.TraceCollapsible(open2, terminalIcon, "Failed to run pnpm dev", "", components.TraceError, func() {
				codeSmall("Command timed out after 120 seconds.")
			})
			components.TraceLine(terminalIcon, "Denied rm -rf dist", "", components.TraceDone)
			components.TraceLine(terminalIcon, "Running pnpm test", "", components.TraceRunning)
		})
	})
}

const goMod = `module acme-chat

go 1.27.3

require (
    github.com/egoist/mygo v1.0.0-beta.14
    github.com/mingslife/shadcn-mygo v0.2.0
)`

// ToolSheet opens a sheet holding the tool's long output from the trace line.
func ToolSheet() {
	c := ui.Current()
	phase := ui.NewSignal(0)
	sheetOpen := ui.NewSignal(false)
	send := func() {
		phase.Set(1)
		c.After(800*time.Millisecond, func() {
			if phase.Peek() == 1 {
				phase.Set(2)
			}
		})
	}
	reset := func() {
		sheetOpen.Set(false)
		phase.Set(0)
	}
	ui.Column().Style(s.Width(previewWidth(384)), s.Gap(16), s.PaddingY(24), s.MinHeight(288)).Children(func() {
		ui.Dynamic(func() {
			p := phase.Get()
			if p >= 1 {
				components.Message(components.MessageEnd, nil, func() {
					components.MessageContent(components.MessageEnd, func() {
						components.Bubble(components.BubbleProps{Align: components.BubbleEnd, Variant: components.BubbleMuted}, "Which mygo version does this app use?")
					})
				})
				components.Message(components.MessageStart, nil, func() {
					components.MessageContent(components.MessageStart, func() {
						if p == 1 {
							components.Trace(func() {
								components.TraceLine(fileTextIcon, "Reading go.mod", "", components.TraceRunning)
							})
							return
						}
						components.Trace(func() {
							traceButton(fileTextIcon, "Read go.mod", func() { sheetOpen.Set(true) })
						})
						paragraph("It uses mygo v1.0.0-beta.14 and shadcn-mygo v0.2.0.")
					}).Style(s.Gap(16))
				})
			}
		})
		ui.Dynamic(func() {
			p := phase.Get()
			if p == 1 {
				return
			}
			label := "Send message"
			action := send
			if p == 2 {
				label = "Reset"
				action = reset
			}
			components.Button(label, components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM}).
				Style(s.AlignSelf(s.Start), s.MarginTop(s.AutoMargin), s.Radius(999)).OnClick(action)
		})
	})
	components.Sheet(sheetOpen, components.SheetProps{Side: components.SheetRight, Title: "go.mod"}, func() {
		tk := theme.TokensOf()
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Text("go.mod").Style(s.Font("monospace"), s.FontSize(16), s.FontWeight(500), s.TextColor(tk.Foreground))
			ui.Text("8 lines").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
		})
		components.CodeBlockWith(components.CodeBlockProps{}, func() {
			components.CodeBlockContent(goMod, components.CodeBlockContentProps{LineNumbers: true})
		})
	})
}

// ToolApproval asks for confirmation before a destructive tool call, then
// turns the call back into a trace line.
func ToolApproval() {
	c := ui.Current()
	stage := ui.NewSignal(0)
	approved := ui.NewSignal(false)
	openReasoning := ui.NewSignal(false)
	start := func() {
		stage.Set(1)
		openReasoning.Set(true)
		c.After(600*time.Millisecond, func() {
			if stage.Peek() == 1 {
				openReasoning.Set(false)
				stage.Set(2)
			}
		})
	}
	respond := func(ok bool) {
		if stage.Peek() != 2 {
			return
		}
		approved.Set(ok)
		stage.Set(3)
		c.After(600*time.Millisecond, func() {
			if stage.Peek() == 3 {
				stage.Set(4)
			}
		})
	}
	reset := func() {
		stage.Set(0)
		approved.Set(false)
		openReasoning.Set(false)
	}
	ui.Column().Style(s.Width(previewWidth(384)), s.Gap(16), s.PaddingY(24), s.MinHeight(288)).Children(func() {
		ui.Dynamic(func() {
			n := stage.Get()
			if n == 0 {
				return
			}
			components.Message(components.MessageEnd, nil, func() {
				components.MessageContent(components.MessageEnd, func() {
					components.Bubble(components.BubbleProps{Align: components.BubbleEnd, Variant: components.BubbleMuted}, "Clean up the build folder.")
				})
			})
			components.Message(components.MessageStart, nil, func() {
				components.MessageContent(components.MessageStart, func() {
					components.Trace(func() {
						status := components.TraceRunning
						title := "Thinking"
						reasoningIcon := circleCheck
						if n >= 2 {
							status, title = components.TraceDone, "Thought"
						} else {
							reasoningIcon = nil
						}
						components.TraceCollapsible(openReasoning, reasoningIcon, title, "", status, func() {
							paragraph("The build output lives in dist. Deleting it cannot be undone, so I should ask before I run the command.")
						})
					})
					if n == 2 {
						components.Item(components.ItemProps{Variant: components.ItemOutline, Size: components.ItemSizeSM}, func() {
							components.ItemMediaWith(components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
								ui.Icon(terminalIcon).Style(s.FontSize(16))
							})
							components.ItemContent(func() {
								components.ItemTitle("Run rm -rf dist?")
								components.ItemDescription("The command runs in this project.")
							})
							components.ItemActions(func() {
								components.Button("Deny", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM}).
									Style(s.Radius(999)).OnClick(func() { respond(false) })
								components.Button("Approve", components.ButtonProps{Size: components.ButtonSizeSM}).
									Style(s.Radius(999)).OnClick(func() { respond(true) })
							})
						})
					}
					if n >= 3 {
						components.Trace(func() {
							title := "Denied rm -rf dist"
							if approved.Get() {
								title = "Ran rm -rf dist"
							}
							components.TraceLine(terminalIcon, title, "", components.TraceDone)
						})
					}
					if n >= 4 {
						reply := "Okay, I left the dist folder in place."
						if approved.Get() {
							reply = "Removed the dist folder."
						}
						paragraph(reply)
					}
				}).Style(s.Gap(16))
			})
		})
		ui.Dynamic(func() {
			n := stage.Get()
			if n == 1 || n == 2 || n == 3 {
				return
			}
			label := "Send message"
			action := start
			if n == 4 {
				label = "Reset"
				action = reset
			}
			components.Button(label, components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM}).
				Style(s.AlignSelf(s.Start), s.MarginTop(s.AutoMargin), s.Radius(999)).OnClick(action)
		})
	})
}
