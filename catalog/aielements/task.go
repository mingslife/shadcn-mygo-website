package aielements

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

const (
	taskUser  = "Add Open Graph metadata to the home page."
	taskReply = "Added Open Graph defaults to app/layout.tsx and a title, description and image for the home page in app/page.tsx."
)

var taskSpecs = []struct {
	id           string
	before, done string
	steps        [][2]string // running, finished
}{
	{
		"find", "Finding the project files", "Found the project files",
		[][2]string{
			{"Searching for generateMetadata", "Searched for generateMetadata"},
			{"Reading app/layout.tsx", "Read app/layout.tsx"},
			{"Reading app/page.tsx", "Read app/page.tsx"},
		},
	},
	{
		"update", "Updating the page metadata", "Updated the page metadata",
		[][2]string{
			{"Editing app/layout.tsx", "Edited app/layout.tsx"},
			{"Editing app/page.tsx", "Edited app/page.tsx"},
		},
	},
}

// taskTimeline is one entry per scripted update: the task and how many of its
// steps are done. A task's last entry holds how many steps it has.
var taskTimeline = [][2]int{
	{0, 0},
	{0, 1},
	{0, 2},
	{0, 3},
	{1, 0},
	{1, 1},
	{1, 2},
}

type taskPhase int

const (
	taskHidden taskPhase = iota
	taskRunning
	taskSettled
	taskFailed
)

// taskPhaseAt tells how a task row reads from how many of its steps are done.
func taskPhaseAt(task, done int, streaming bool) taskPhase {
	switch {
	case done < 0:
		return taskHidden
	case done >= len(taskSpecs[task].steps):
		return taskSettled
	case streaming:
		return taskRunning
	default:
		return taskFailed
	}
}

// taskRow draws one task: its line closes once settled, and each step appears
// under it when the agent takes it. The trigger is built from the task's phase
// alone, so steps progressing inside the open panel keep its shimmer going.
func taskRow(open *ui.Signal[bool], task int, phase taskPhase, done *ui.Signal[int], streaming *ui.Signal[bool]) {
	spec := taskSpecs[task]
	status := components.TraceDone
	title := spec.done
	switch phase {
	case taskRunning:
		status, title = components.TraceRunning, spec.before
	case taskFailed:
		status, title = components.TraceError, spec.before
	}
	components.TraceCollapsible(open, statusGlyph(status, circleCheck), title, "", status, func() {
		ui.Dynamic(func() {
			n := done.Get()
			live := streaming.Get()
			components.Trace(func() {
				for i := 0; i <= n && i < len(spec.steps); i++ {
					stepStatus := components.TraceDone
					stepTitle := spec.steps[i][1]
					if i == n && live {
						stepStatus, stepTitle = components.TraceRunning, spec.steps[i][0]
					}
					components.TraceLine(statusGlyph(stepStatus, nil), stepTitle, "", stepStatus)
				}
			})
		})
	})
}

// TaskDemo plays two tasks: the first finds the project files, then the second
// updates the page metadata. Each task closes once it is done.
func TaskDemo() {
	c := ui.Current()
	findDone := ui.NewSignal(len(taskSpecs[0].steps))   // settled: finished
	updateDone := ui.NewSignal(len(taskSpecs[1].steps)) // settled: finished
	findPhase := ui.NewSignal(taskSettled)
	updatePhase := ui.NewSignal(taskSettled)
	streaming := ui.NewSignal(false)
	answered := ui.NewSignal(true)
	findOpen := ui.NewSignal(false)
	updateOpen := ui.NewSignal(false)
	gen := 0
	replay := func() {
		gen++
		run := gen
		// The first task starts as soon as the replay does.
		findDone.Set(0)
		findPhase.Set(taskPhaseAt(0, 0, true))
		findOpen.Set(true)
		updateDone.Set(-1)
		updatePhase.Set(taskHidden)
		updateOpen.Set(false)
		streaming.Set(true)
		answered.Set(false)
		for i, step := range taskTimeline[1:] {
			i, step := i, step
			c.After(time.Duration(600*(i+1))*time.Millisecond, func() {
				if gen != run {
					return
				}
				if step[0] == 0 {
					findDone.Set(step[1])
					findOpen.Set(step[1] < len(taskSpecs[0].steps))
					findPhase.Set(taskPhaseAt(0, step[1], true))
				} else {
					updateDone.Set(step[1])
					updateOpen.Set(step[1] < len(taskSpecs[1].steps))
					updatePhase.Set(taskPhaseAt(1, step[1], true))
				}
				if i == len(taskTimeline)-2 {
					streaming.Set(false)
					answered.Set(true)
					findPhase.Set(taskPhaseAt(0, findDone.Peek(), false))
					updatePhase.Set(taskPhaseAt(1, updateDone.Peek(), false))
				}
			})
		}
	}
	conversation().Children(func() {
		userTurn(taskUser)
		assistantTurn(func() {
			ui.Dynamic(func() {
				components.Trace(func() {
					if p := findPhase.Get(); p != taskHidden {
						taskRow(findOpen, 0, p, findDone, streaming)
					}
					if p := updatePhase.Get(); p != taskHidden {
						taskRow(updateOpen, 1, p, updateDone, streaming)
					}
				})
				if answered.Get() {
					paragraph(taskReply)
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
