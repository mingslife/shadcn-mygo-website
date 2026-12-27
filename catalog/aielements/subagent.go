package aielements

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

const (
	subagentUser   = "Why does image optimization rerun on every deploy?"
	subagentReport = "The cache is keyed on the commit SHA, so every deploy misses it and optimizes all 1,240 images again."
	subagentReply  = "Image optimization reruns because its cache is keyed on the commit SHA, which changes on every deploy. Key the cache on a hash of public/images instead, and unchanged images will be skipped."
)

var subagentSteps = []struct{ command, stdout string }{
	{"grep -rn cacheKey scripts", "scripts/optimize-images.ts:14:  const cacheKey = process.env.COMMIT_SHA"},
	{"sed -n 13,15p scripts/optimize-images.ts", "const cacheDir = \".next/cache/images\"\nconst cacheKey = process.env.COMMIT_SHA\nconst cached = await restoreCache(cacheDir, cacheKey)"},
	{"ls public/images | wc -l", "1240"},
}

// subagentStepRow draws one tool call the subagent made: a finished call
// folds its output, a running one shimmers with a spinner.
func subagentStepRow(open *ui.Signal[bool], i int, done bool) {
	step := subagentSteps[i]
	if done {
		components.TraceCollapsible(open, circleCheck, "Ran "+step.command, "", components.TraceDone, func() {
			codeSmall(step.stdout)
		})
		return
	}
	components.TraceLine(nil, "Running "+step.command, "", components.TraceRunning)
}

// subagentBody draws a subagent run's inner trace and its report.
func subagentBody(stage int, finished bool, stepOpen []*ui.Signal[bool]) {
	done := 0
	if finished {
		done = len(subagentSteps)
	} else if stage > 0 {
		done = stage - 1
	}
	ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
		components.Trace(func() {
			for i := range subagentSteps {
				if i < done {
					subagentStepRow(stepOpen[i], i, true)
				} else if i == done && !finished && stage > 0 {
					subagentStepRow(stepOpen[i], i, false)
				}
			}
		})
		if finished {
			paragraph(subagentReport)
		}
	})
}

// SubagentDemo plays a research subagent run: the line stays open while the
// tool calls stream in, then shows the report.
func SubagentDemo() {
	c := ui.Current()
	stage := ui.NewSignal(len(subagentSteps) + 1) // settled: done and reported
	finished := ui.NewSignal(true)
	open := ui.NewSignal(true)
	stepOpen := []*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)}
	gen := 0
	replay := func() {
		gen++
		run := gen
		stage.Set(0)
		finished.Set(false)
		open.Set(true)
		for _, s := range stepOpen {
			s.Set(false)
		}
		for i := 1; i <= len(subagentSteps)+1; i++ {
			i := i
			c.After(time.Duration(800*i)*time.Millisecond, func() {
				if gen != run {
					return
				}
				stage.Set(i)
				if i > len(subagentSteps) {
					finished.Set(true)
				}
			})
		}
	}
	conversation().Children(func() {
		userTurn(subagentUser)
		assistantTurn(func() {
			ui.Dynamic(func() {
				done := finished.Get()
				status := components.TraceDone
				title := "Ran the research subagent"
				if !done {
					status, title = components.TraceRunning, "Running the research subagent"
				}
				components.Trace(func() {
					components.TraceCollapsible(open, statusGlyph(status, circleCheck), title, "", status, func() {
						ui.Dynamic(func() {
							subagentBody(stage.Get(), done, stepOpen)
						})
					})
				})
				if done {
					paragraph(subagentReply)
				}
			})
		})
		ui.Dynamic(func() {
			if !finished.Get() {
				return
			}
			replayButton("Replay", replay)
		})
	})
}

// SubagentRunning shows a subagent at work: its line shimmers while the tool
// calls it made so far sit underneath.
func SubagentRunning() {
	open := ui.NewSignal(true)
	ui.Column().Style(s.Width(previewWidth(384)), s.PaddingY(24)).Children(func() {
		components.Trace(func() {
			components.TraceCollapsible(open, nil, "Running the research agent", "", components.TraceRunning, func() {
				components.Trace(func() {
					components.TraceLine(circleCheck, "Ran grep -rn cacheKey scripts", "", components.TraceDone)
					components.TraceLine(nil, "Running sed -n 13,15p scripts/optimize-images.ts", "", components.TraceRunning)
				})
			})
		})
	})
}

// SubagentDetails shows a finished run with what the subagent was given, its
// model and tools as badges, and how long it took.
func SubagentDetails() {
	open := ui.NewSignal(true)
	ui.Column().Style(s.Width(previewWidth(384)), s.PaddingY(24)).Children(func() {
		components.Trace(func() {
			components.TraceCollapsible(open, circleCheck, "Ran the research agent", "48s", components.TraceDone, func() {
				ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
					badges(func() {
						components.Badge("anthropic/claude-sonnet-4.5", components.BadgeProps{Variant: components.BadgeSecondary})
						components.Badge("runCommand", components.BadgeProps{Variant: components.BadgeOutline}).
							Style(s.Font("Geist Mono"))
					})
					paragraph("Find out why image optimization reruns on every deploy.")
					components.Trace(func() {
						components.TraceLine(circleCheck, "Ran grep -rn cacheKey scripts", "", components.TraceDone)
						components.TraceLine(circleCheck, "Ran sed -n 13,15p scripts/optimize-images.ts", "", components.TraceDone)
					})
					paragraph("The cache is keyed on the commit SHA.")
				})
			})
		})
	})
}
