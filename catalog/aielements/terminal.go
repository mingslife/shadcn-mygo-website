package aielements

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

const (
	terminalUser  = "Run the checks, then build the app."
	terminalReply = "Lint and tests pass, and the build compiled both routes."
)

type terminalCommand struct {
	command string
	output  []string
}

var terminalCommands = []terminalCommand{
	{
		"pnpm lint",
		[]string{
			"> acme-chat@0.1.0 lint",
			"> eslint .",
		},
	},
	{
		"pnpm test",
		[]string{
			"> acme-chat@0.1.0 test",
			"> vitest run",
			"",
			" ✓ lib/ai.test.ts (6 tests) 41ms",
			" ✓ components/chat.test.tsx (9 tests) 212ms",
			"",
			" Test Files  2 passed (2)",
			"      Tests  15 passed (15)",
		},
	},
	{
		"pnpm build",
		[]string{
			"> acme-chat@0.1.0 build",
			"> next build",
			"",
			"   ▲ Next.js 16.3.0",
			"   Creating an optimized production build ...",
			" ✓ Compiled successfully in 4.2s",
			" ✓ Generating static pages (12/12)",
			"",
			"Route (app)                Size  First Load JS",
			"┌ ○ /                     1.9 kB       112 kB",
			"└ ƒ /api/chat              141 B       102 kB",
		},
	},
}

// terminalRow draws a finished command: its output folds into a code block.
func terminalRow(open *ui.Signal[bool], command string, output []string, status components.TraceStatus) {
	components.TraceCollapsible(open, terminalIcon, command, "", status, func() {
		codeSmall(strings.Join(output, "\n"))
	})
}

// runningTerminalRow draws a command that is still running: the trigger stays
// put while lines stream into its panel, so the shimmer keeps its phase instead
// of restarting on every line.
func runningTerminalRow(open *ui.Signal[bool], cmd terminalCommand, streamed *ui.Signal[int]) {
	components.TraceCollapsible(open, terminalIcon, "Running "+cmd.command, "", components.TraceRunning, func() {
		ui.Dynamic(func() {
			n := streamed.Get()
			if n <= 0 {
				return
			}
			codeSmall(strings.Join(cmd.output[:min(n, len(cmd.output))], "\n"))
		})
	})
}

// TerminalDemo plays three commands: each line streams its output while it
// runs, then folds the output into a code block.
func TerminalDemo() {
	c := ui.Current()
	completed := ui.NewSignal(len(terminalCommands)) // settled: every command ran
	runningCmd := ui.NewSignal(-1)
	streamed := ui.NewSignal(0)
	streaming := ui.NewSignal(false)
	answered := ui.NewSignal(true)
	open := []*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)}
	gen := 0
	replay := func() {
		gen++
		run := gen
		completed.Set(0)
		runningCmd.Set(0) // the first command starts at once
		streamed.Set(0)
		streaming.Set(true)
		answered.Set(false)
		for _, block := range open {
			block.Set(false)
		}
		at := 0
		for ci, cmd := range terminalCommands {
			ci, cmd := ci, cmd
			if ci > 0 {
				at += 200
				c.After(time.Duration(at)*time.Millisecond, func() {
					if gen != run {
						return
					}
					runningCmd.Set(ci)
					streamed.Set(0)
				})
			}
			for li := range cmd.output {
				lines := li + 1
				at += 200
				c.After(time.Duration(at)*time.Millisecond, func() {
					if gen != run {
						return
					}
					streamed.Set(lines)
					open[ci].Set(true)
				})
			}
			at += 200
			c.After(time.Duration(at)*time.Millisecond, func() {
				if gen != run {
					return
				}
				completed.Set(ci + 1)
				runningCmd.Set(-1)
				open[ci].Set(false)
			})
		}
		c.After(time.Duration(at+300)*time.Millisecond, func() {
			if gen != run {
				return
			}
			streaming.Set(false)
			answered.Set(true)
			open[len(open)-1].Set(true)
		})
	}
	conversation().Children(func() {
		userTurn(terminalUser)
		assistantTurn(func() {
			ui.Dynamic(func() {
				done := completed.Get()
				live := streaming.Get()
				active := runningCmd.Get()
				components.Trace(func() {
					for i, cmd := range terminalCommands {
						switch {
						case i < done:
							terminalRow(open[i], "Ran "+cmd.command, cmd.output, components.TraceDone)
						case i == active && live:
							runningTerminalRow(open[i], cmd, streamed)
						}
					}
				})
				if answered.Get() {
					paragraph(terminalReply)
				}
			})
		})
		ui.Dynamic(func() {
			if streaming.Get() {
				return
			}
			replayButton("Replay", replay)
		})
	})
}

const terminalLintOutput = `> acme-chat@0.1.0 lint
> eslint .

app/api/chat/route.ts
  14:7  error  'model' is assigned a value but never used  no-unused-vars

components/chat.tsx
  42:5  error  React Hook useEffect has a missing dependency: 'messages'  react-hooks/exhaustive-deps

✖ 2 problems (2 errors, 0 warnings)

 ELIFECYCLE  Command failed with exit code 1.`

// TerminalError shows a command that exited with a non-zero code: the line
// carries the error status and its output is folded below it.
func TerminalError() {
	open := ui.NewSignal(true)
	ui.Column().Style(s.Width(previewWidth(384)), s.PaddingY(24)).Children(func() {
		components.Trace(func() {
			components.TraceLine(terminalIcon, "Ran pnpm install", "", components.TraceDone)
			components.TraceCollapsible(open, terminalIcon, "pnpm lint exited with code 1", "", components.TraceError, func() {
				codeSmall(terminalLintOutput)
			})
		})
	})
}
