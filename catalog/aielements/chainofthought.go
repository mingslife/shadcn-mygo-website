package aielements

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

const (
	cotUser     = "Why is the checkout deploy so slow?"
	cotReply    = "Image optimization takes almost four minutes because its cache key includes the commit hash. Key it on the image directory instead."
	cotBuildLog = "install    41s\ncompile    38s\nimages   3m 52s"
	cotSummary  = "Researched in 3 steps"
	cotRunning  = "Researching"
)

var cotWebResults = []struct{ title, url string }{
	{"Image component | nextjs.org", "https://nextjs.org/docs/app/api-reference/components/image"},
	{"Build cache | vercel.com", "https://vercel.com/docs/deployments/troubleshoot-a-build"},
}

var cotFiles = []string{"next.config.ts", "scripts/optimize-images.ts"}

// cotSteps describes each research step: its running and done verbs, and the
// rest of the title.
var cotSteps = []struct {
	run, done string
	subject   string
}{
	{"Reading", "Read", "the build log for dpl_8Kx2"},
	{"Searching", "Searched", "the web for next.js image cache key"},
	{"Searching", "Searched", "the code for cacheKey"},
}

// ChainOfThoughtDemo plays the research summary: a line that opens while the
// steps run, then closes to "Researched in 3 steps" with its fold-away steps.
func ChainOfThoughtDemo() {
	c := ui.Current()
	running := ui.NewSignal(false)
	done := ui.NewSignal(len(cotSteps)) // settled: every step finished
	answered := ui.NewSignal(true)
	summary := ui.NewSignal(false)
	stepOpen := []*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)}
	gen := 0
	replay := func() {
		gen++
		run := gen
		running.Set(true)
		done.Set(0)
		answered.Set(false)
		summary.Set(true)
		for _, open := range stepOpen[1:] {
			open.Set(false)
		}
		for i := range cotSteps {
			i := i
			c.After(time.Duration(900*(i+1))*time.Millisecond, func() {
				if gen != run {
					return
				}
				done.Set(i + 1)
				if i == len(cotSteps)-1 {
					// The reply starts, and the summary folds back up.
					running.Set(false)
					answered.Set(true)
					summary.Set(false)
				}
			})
		}
	}
	conversation().Children(func() {
		userTurn(cotUser)
		assistantTurn(func() {
			ui.Dynamic(func() {
				live := running.Get()
				status := components.TraceDone
				title := cotSummary
				if live {
					status, title = components.TraceRunning, cotRunning
				}
				components.Trace(func() {
					components.TraceCollapsible(summary, statusGlyph(status, circleCheck), title, "", status, func() {
						ui.Dynamic(func() {
							n := done.Get()
							components.Trace(func() {
								for i := range cotSteps {
									if i > n || (i == n && !live) {
										continue
									}
									stepStatus := components.TraceDone
									verb := cotSteps[i].done
									if i == n && live {
										stepStatus, verb = components.TraceRunning, cotSteps[i].run
									}
									lineTitle := verb + " " + cotSteps[i].subject
									icon := statusGlyph(stepStatus, circleCheck)
									if stepStatus == components.TraceRunning {
										components.TraceLine(icon, lineTitle, "", stepStatus)
										continue
									}
									var content func()
									switch i {
									case 0:
										content = func() { codeSmall(cotBuildLog) }
									case 1:
										content = func() {
											components.Trace(func() {
												for _, r := range cotWebResults {
													traceLink(globeIcon, r.title, r.url)
												}
											})
										}
									case 2:
										content = func() {
											badges(func() {
												for _, file := range cotFiles {
													components.Badge(file, components.BadgeProps{Variant: components.BadgeSecondary}).
														Style(s.Font("Geist Mono"))
												}
											})
										}
									}
									components.TraceCollapsible(stepOpen[i], icon, lineTitle, "", stepStatus, content)
								}
							})
						})
					})
				})
				if answered.Get() {
					paragraph(cotReply)
				}
			})
		})
		ui.Dynamic(func() {
			if running.Get() {
				return
			}
			replayButton("Replay", replay)
		})
	})
}
