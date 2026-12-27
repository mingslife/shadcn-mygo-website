package aielements

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

const (
	stackUser  = "Reset the database and seed it."
	stackReply = "The migrations ran, but the seed failed in seedUsers. One fixture has no profile, so profile.email is undefined."
)

const stackDemo = `TypeError: Cannot read properties of undefined (reading 'email')
    at seedUsers (prisma/seed.ts:27:34)
    at main (prisma/seed.ts:51:9)
    at Module._compile (node:internal/modules/cjs/loader:1554:14)
    at Object.transformer (node_modules/tsx/dist/register.cjs:3:1104)
    at Module.load (node:internal/modules/cjs/loader:1289:32)
    at process.processTicksAndRejections (node:internal/process/task_queues:105:5)`

const stackFrames = `TypeError: Cannot read properties of undefined (reading 'total')
    at formatInvoice (app/lib/billing.ts:42:31)
    at InvoiceRow (app/components/invoice-row.tsx:18:12)
    at renderWithHooks (node_modules/react-dom/cjs/react-dom.development.js:14985:18)
    at beginWork (node_modules/react-dom/cjs/react-dom.development.js:19049:16)
    at performUnitOfWork (node_modules/react-dom/cjs/react-dom.development.js:22776:12)
    at workLoopSync (node_modules/react-dom/cjs/react-dom.development.js:22707:5)`

const migrateOutput = `Database reset successful

The following migrations have been applied:

migrations/
  └─ 20260912_init/
  └─ 20260920_add_profiles/`

// frame is one parsed stack frame line.
type frame struct {
	line     string
	name     string
	file     string
	lineNo   string
	internal bool
}

// parseStack splits a stack into its error line and frames. Frames from
// node_modules or node: internals stay muted and fold under their own line.
func parseStack(stack string) (errText string, app, internal []frame) {
	lines := strings.Split(strings.TrimSpace(stack), "\n")
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if i == 0 {
			errText = line
			continue
		}
		f := frame{line: line, internal: strings.Contains(line, "node_modules") || strings.Contains(line, "node:")}
		if rest, ok := strings.CutPrefix(line, "at "); ok {
			if open := strings.Index(rest, " ("); open >= 0 {
				f.name = rest[:open]
				loc := strings.TrimSuffix(rest[open+2:], ")")
				parts := strings.Split(loc, ":")
				if len(parts) >= 3 {
					f.file = strings.Join(parts[:len(parts)-2], ":")
					f.lineNo = parts[len(parts)-2]
				}
			}
		}
		if f.internal {
			internal = append(internal, f)
		} else {
			app = append(app, f)
		}
	}
	return errText, app, internal
}

// frameRow draws one of the app's own frames as a link that copies its
// file:line, the desktop equivalent of the docs' link to the file.
func frameRow(f frame) ui.Element {
	title := f.name
	if f.file != "" {
		title = fmt.Sprintf("%s in %s:%s", f.name, f.file, f.lineNo)
	}
	loc := f.file
	if loc != "" && f.lineNo != "" {
		loc = f.file + ":" + f.lineNo
	}
	b := ui.ButtonBase().Style(
		s.AlignSelf(s.Start), s.Justify(s.Start), s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Shrink(1),
		s.Cursor(s.CursorPointer), s.Radius(theme.TokensOf().Radius),
	).Role(ui.RoleLink).Label(title).Focusable().FocusRing(false)
	b.Children(func() {
		components.TraceLine(fileCodeIcon, title, "", components.TraceDone)
	})
	b.OnClick(func() {
		if loc != "" {
			ui.Current().WriteClipboard(loc)
		}
	})
	return b
}

// stackContent draws a stack's frames: the error repeated at the top, the
// app's own frames as links, and the framework frames folded below them.
func stackContent(stack string, frameworkOpen *ui.Signal[bool]) {
	tk := theme.TokensOf()
	errText, app, internal := parseStack(stack)
	ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
		ui.Text(errText).Style(
			s.Font("Geist Mono"), s.FontSize(12), s.LineHeight(1.5), s.TextColor(tk.Destructive),
		)
		components.Trace(func() {
			for _, f := range app {
				frameRow(f)
			}
			if len(internal) > 0 {
				lines := make([]string, len(internal))
				for i, f := range internal {
					lines[i] = f.line
				}
				components.TraceCollapsible(frameworkOpen, layersIcon,
					fmt.Sprintf("%d framework frames", len(internal)), "", components.TraceDone, func() {
						descriptionCode(lines, nil)
					})
			}
		})
	})
}

// StackTraceDemo plays the failing seed command: the reset succeeds, then the
// seed call folds its stack frames.
func StackTraceDemo() {
	c := ui.Current()
	stage := ui.NewSignal(3) // settled: both commands ran, the stack is open
	seedOpen := ui.NewSignal(true)
	migrateOpen := ui.NewSignal(false)
	frameworkOpen := ui.NewSignal(false)
	gen := 0
	replay := func() {
		gen++
		run := gen
		stage.Set(1)
		seedOpen.Set(true)
		migrateOpen.Set(false)
		frameworkOpen.Set(false)
		c.After(900*time.Millisecond, func() {
			if gen != run {
				return
			}
			stage.Set(2)
		})
		c.After(1500*time.Millisecond, func() {
			if gen != run {
				return
			}
			stage.Set(3)
		})
	}
	conversation().Children(func() {
		userTurn(stackUser)
		assistantTurn(func() {
			ui.Dynamic(func() {
				n := stage.Get()
				components.Trace(func() {
					switch n {
					case 1, 2:
						components.TraceLine(terminalIcon, "Running pnpm prisma migrate reset --skip-seed", "", components.TraceRunning)
					case 3:
						migrateRow(migrateOpen)
					}
					if n >= 2 {
						if n == 2 {
							components.TraceLine(terminalIcon, "Running pnpm prisma db seed", "", components.TraceRunning)
						} else {
							components.TraceCollapsible(seedOpen, terminalIcon,
								"Failed: TypeError: Cannot read properties of undefined (reading 'email')",
								"", components.TraceError, func() {
									stackContent(stackDemo, frameworkOpen)
								})
						}
					}
				})
				if n == 3 {
					paragraph(stackReply)
				}
			})
		})
		ui.Dynamic(func() {
			if stage.Get() == 1 || stage.Get() == 2 {
				return
			}
			replayButton("Replay", replay)
		})
	})
}

// StackTraceFrames is a settled stack: the app's own frames are links, and the
// framework frames fold behind their own line.
func StackTraceFrames() {
	open := ui.NewSignal(true)
	frameworkOpen := ui.NewSignal(false)
	ui.Column().Style(s.Width(previewWidth(384)), s.PaddingY(24)).Children(func() {
		components.Trace(func() {
			components.TraceCollapsible(open, circleXIcon,
				"Failed: TypeError: Cannot read properties of undefined (reading 'total')",
				"", components.TraceError, func() {
					stackContent(stackFrames, frameworkOpen)
				})
		})
	})
}

// migrateRow draws the reset command's line with its stdout folded below.
func migrateRow(open *ui.Signal[bool]) {
	components.TraceCollapsible(open, terminalIcon, "Ran pnpm prisma migrate reset --skip-seed", "", components.TraceDone, func() {
		codeSmall(migrateOutput)
	})
}
