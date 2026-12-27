package aielements

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

const (
	reasoningText         = "The deploy log has three phases. Install takes 38s and next build takes 52s, both normal for this repo.\n\nImage optimization takes 3m 50s. It reruns on every deploy because its cache key includes the commit hash, so the cache never hits."
	reasoningReply        = "Image optimization is the bottleneck. Key its cache on the lockfile and the image directory instead of the commit hash, and the deploy should take under two minutes."
	reasoningDurationText = "The build log shows install and compile finish in under a minute. Image optimization takes almost four, and it reruns on every deploy because the cache key includes the commit hash."
)

// ReasoningDemo plays the streaming reasoning row: the line reads "Thinking"
// while the model thinks, then closes and reads "Thought for 5s".
func ReasoningDemo() {
	c := ui.Current()
	phase := ui.NewSignal(2)
	open := ui.NewSignal(true)
	start := func() {
		phase.Set(1)
		open.Set(true)
		c.After(900*time.Millisecond, func() {
			if phase.Peek() == 1 {
				open.Set(false)
				phase.Set(2)
			}
		})
	}
	ui.Column().Style(s.Width(previewWidth(384)), s.Gap(16), s.PaddingY(24)).Children(func() {
		components.Message(components.MessageEnd, nil, func() {
			components.MessageContent(components.MessageEnd, func() {
				components.Bubble(components.BubbleProps{Align: components.BubbleEnd, Variant: components.BubbleMuted}, "Why is the checkout deploy so slow?")
			})
		})
		ui.Dynamic(func() {
			p := phase.Get()
			if p == 1 {
				components.Trace(func() {
					components.TraceCollapsible(open, nil, "Thinking", "", components.TraceRunning, func() {
						paragraph(reasoningText)
					})
				})
				return
			}
			components.Trace(func() {
				components.TraceCollapsible(open, nil, "Thought for 5s", "", components.TraceDone, func() {
					paragraph(reasoningText)
				})
			})
			paragraph(reasoningReply)
		})
		ui.Dynamic(func() {
			if phase.Get() == 1 {
				return
			}
			components.Button("Replay", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM}).
				Style(s.Radius(999)).OnClick(start)
		})
	})
}

// ReasoningDuration shows the settled reasoning row with its duration note,
// as "Thought · 12s".
func ReasoningDuration() {
	open := ui.NewSignal(false)
	ui.Column().Style(s.Width(previewWidth(384)), s.PaddingY(24)).Children(func() {
		components.Trace(func() {
			components.TraceCollapsible(open, circleCheck, "Thought", "12s", components.TraceDone, func() {
				paragraph(reasoningDurationText)
			})
		})
	})
}
