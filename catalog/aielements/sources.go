package aielements

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

const (
	sourcesQuestion = "How do I start an Astro project with pnpm?"
	sourcesAnswer   = "Run pnpm create astro@latest and follow the prompts. It scaffolds the project and installs the dependencies."
)

type sourceRef struct {
	Title, URL string
}

// sourceRefs holds the results the answer cites; two point at the same page.
var sourceRefs = []sourceRef{
	{"Install Astro | docs.astro.build", "https://docs.astro.build/en/install-and-setup/"},
	{"create-astro | npmjs.com", "https://www.npmjs.com/package/create-astro"},
	{"Install Astro | docs.astro.build", "https://docs.astro.build/en/install-and-setup/"},
	{"pnpm create | pnpm.io", "https://pnpm.io/cli/create"},
}

// uniqueSources keeps the first result per url, as the docs' Sources does.
func uniqueSources() []sourceRef {
	seen := map[string]bool{}
	var out []sourceRef
	for _, ref := range sourceRefs {
		if seen[ref.URL] {
			continue
		}
		seen[ref.URL] = true
		out = append(out, ref)
	}
	return out
}

// SourcesDemo answers the setup question with a collapsible source list that
// replays the streaming answer.
func SourcesDemo() {
	c := ui.Current()
	step := ui.NewSignal(3)
	open := ui.NewSignal(true)
	refs := uniqueSources()
	gen := 0
	replay := func() {
		gen++
		run := gen
		step.Set(1)
		open.Set(true)
		c.After(500*time.Millisecond, func() {
			if gen != run {
				return
			}
			step.Set(2)
		})
		c.After(900*time.Millisecond, func() {
			if gen != run {
				return
			}
			step.Set(3)
		})
	}
	conversation().Children(func() {
		userTurn(sourcesQuestion)
		assistantTurn(func() {
			ui.Dynamic(func() {
				n := step.Get()
				if n < 2 {
					return
				}
				paragraph(sourcesAnswer)
				if n < 3 {
					return
				}
				components.Trace(func() {
					components.TraceCollapsible(open, globeIcon, fmt.Sprintf("Used %d sources", len(refs)), "", components.TraceDone, func() {
						components.Trace(func() {
							for _, ref := range refs {
								linkRow(nil, ref.Title, "↗", ref.URL)
							}
						})
					})
				})
			})
		})
		ui.Dynamic(func() {
			if step.Get() < 3 {
				return
			}
			replayButton("Replay", replay)
		})
	})
}
