package aielements

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

const (
	queueUser  = "Add dark mode to the settings page."
	queueReply = "Dark mode is in. The toggle is under Settings, Appearance."
)

var queueTodos = []string{
	"Add a dark variant to the theme tokens",
	"Read the theme from a cookie",
	"Add a toggle to the settings page",
	"Check contrast on the charts",
}

type todoStatus int

const (
	todoPending todoStatus = iota
	todoProgress
	todoCompleted
)

// todoLine draws one todo: the icon shows its status, and the in-progress
// todo shimmers while the reply streams.
func todoLine(title string, status todoStatus, streaming bool) {
	glyph := circleIcon
	lineStatus := components.TraceDone
	switch status {
	case todoCompleted:
		glyph = circleCheck
	case todoProgress:
		glyph = circleDot
		if streaming {
			lineStatus = components.TraceRunning
		}
	}
	components.TraceLine(glyph, title, "", lineStatus)
}

func todoStatusAt(index, current int) todoStatus {
	switch {
	case index < current:
		return todoCompleted
	case index == current:
		return todoProgress
	}
	return todoPending
}

// QueueDemo plays the todo list: todos move from "to do" to "completed" one at
// a time as the agent works.
func QueueDemo() {
	c := ui.Current()
	current := ui.NewSignal(len(queueTodos)) // settled: every todo is done
	streaming := ui.NewSignal(false)
	answered := ui.NewSignal(true)
	pendingOpen := ui.NewSignal(true)
	completedOpen := ui.NewSignal(true)
	gen := 0
	replay := func() {
		gen++
		run := gen
		current.Set(0)
		streaming.Set(true)
		answered.Set(false)
		for i := 0; i < len(queueTodos); i++ {
			at := time.Duration(800*(i+1)) * time.Millisecond
			i := i
			c.After(at, func() {
				if gen != run {
					return
				}
				current.Set(i + 1)
				if i == len(queueTodos)-1 {
					streaming.Set(false)
					answered.Set(true)
				}
			})
		}
	}
	conversation().Children(func() {
		userTurn(queueUser)
		assistantTurn(func() {
			ui.Dynamic(func() {
				n := current.Get()
				live := streaming.Get()
				var pending, completed []int
				for i := range queueTodos {
					if todoStatusAt(i, n) == todoCompleted {
						completed = append(completed, i)
					} else {
						pending = append(pending, i)
					}
				}
				components.Trace(func() {
					if len(pending) > 0 {
						components.TraceCollapsible(pendingOpen, listTodoIcon,
							fmt.Sprintf("%d to do", len(pending)), "", components.TraceDone, func() {
								components.Trace(func() {
									for _, i := range pending {
										todoLine(queueTodos[i], todoStatusAt(i, n), live)
									}
								})
							})
					}
					if len(completed) > 0 {
						components.TraceCollapsible(completedOpen, listChecks,
							fmt.Sprintf("%d completed", len(completed)), "", components.TraceDone, func() {
								components.Trace(func() {
									for _, i := range completed {
										todoLine(queueTodos[i], todoStatusAt(i, n), live)
									}
								})
							})
					}
				})
				if answered.Get() {
					paragraph(queueReply)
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

type queueItem struct {
	title       string
	description string
	done        bool
}

var queueDescriptionTodos = []queueItem{
	{"Write the migration guide", "Cover the renamed props and the new data attributes.", true},
	{"Add a changeset", "", true},
	{"Fix the focus ring on the select trigger", "It is clipped by overflow-hidden on the field.", false},
	{"Update the registry snapshots", "", false},
	{"Add tests for the combobox", "Typing, clearing and keyboard selection.", false},
}

// QueueDescriptions is a settled queue whose todos that have a description
// open to show it.
func QueueDescriptions() {
	pendingOpen := ui.NewSignal(true)
	completedOpen := ui.NewSignal(false)
	var pending, completed []queueItem
	for _, todo := range queueDescriptionTodos {
		if todo.done {
			completed = append(completed, todo)
		} else {
			pending = append(pending, todo)
		}
	}
	todoRow := func(todo queueItem) {
		glyph := circleIcon
		if todo.done {
			glyph = circleCheck
		}
		if todo.description == "" {
			components.TraceLine(glyph, todo.title, "", components.TraceDone)
			return
		}
		open := ui.NewSignal(false)
		components.TraceCollapsible(open, glyph, todo.title, "", components.TraceDone, func() {
			paragraph(todo.description)
		})
	}
	ui.Column().Style(s.Width(previewWidth(384)), s.PaddingY(24)).Children(func() {
		components.Trace(func() {
			components.TraceCollapsible(pendingOpen, listTodoIcon,
				fmt.Sprintf("%d to do", len(pending)), "", components.TraceDone, func() {
					components.Trace(func() {
						for _, todo := range pending {
							todoRow(todo)
						}
					})
				})
			components.TraceCollapsible(completedOpen, listChecks,
				fmt.Sprintf("%d completed", len(completed)), "", components.TraceDone, func() {
					components.Trace(func() {
						for _, todo := range completed {
							todoRow(todo)
						}
					})
				})
		})
	})
}
