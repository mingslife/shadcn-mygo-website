package aielements

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	group "github.com/mingslife/shadcn-mygo/components/inputgroup"
	"github.com/mingslife/shadcn-mygo/theme"
)

var suggestionItems = []string{
	"Add a dark mode toggle",
	"Fix the failing build",
	"Write tests for the form",
	"Upgrade to Next.js 16",
	"Add a loading state",
	"Find unused dependencies",
}

var suggestionReplies = map[string]string{
	"Add a dark mode toggle":   "Added a ModeToggle to the site header. It calls setTheme from next-themes.",
	"Fix the failing build":    "The build failed on a missing import in app/page.tsx. I added it and the build passes.",
	"Write tests for the form": "Added four tests in signup-form.test.tsx. They cover the empty, invalid and valid states.",
	"Upgrade to Next.js 16":    "Ran the codemod and bumped next to 16. Two routes needed async params, so I updated them.",
	"Add a loading state":      "Added a loading.tsx to the dashboard route. It shows skeletons while the data loads.",
	"Find unused dependencies": "Three packages are not imported anywhere: lodash, moment and classnames. Should I remove them?",
}

const suggestionFallback = "This demo only knows the suggestions. Pick one."

// suggestionRow draws the suggestions as a sideways row: each a rounded-full
// outline button that never wraps, with the docs' scroll-fade-x fading the
// edges that have more to show.
func suggestionRow(send func(string)) ui.Element {
	state := ui.NewScrollState()
	row := ui.ScrollView().Style(
		s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.Gap(8),
	).Scrollbars(false)
	row.TrackScroll(state)
	row.Children(func() {
		for _, label := range suggestionItems {
			label := label
			components.Button(label, components.ButtonProps{
				Variant: components.ButtonOutline, Size: components.ButtonSizeSM,
			}).Style(s.NoShrink(true), s.Radius(999)).OnClick(func() { send(label) })
		}
	})
	// As scroll-fade-x: the fade is min(12%, 40px) once scrolled a full 96px
	// away from the edge, and grows in over those 96px.
	surface := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })
	reveal := func(distance float32) float32 {
		r := max(0, min(1, distance/96))
		return r * r * (3 - 2*r)
	}
	row.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		w := min(0.12*r.W, 40)
		if fs := reveal(state.X()); fs > 0 {
			pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: w * fs, H: r.H}, ui.LinearGradient{
				From: surface, To: surface.Alpha(0), Angle: 90,
			}, 0)
		}
		if fe := reveal(state.MaxX() - state.X()); fe > 0 {
			pt.FillGradient(ui.Rect{X: r.X + r.W - w*fe, Y: r.Y, W: w * fe, H: r.H}, ui.LinearGradient{
				From: surface.Alpha(0), To: surface, Angle: 90,
			}, 0)
		}
	})
	return row
}

// SuggestionDemo offers a row of suggested prompts above the composer; each
// pick or send answers with the scripted reply.
func SuggestionDemo() {
	text := ui.NewSignal("")
	hasTurn := ui.NewSignal(false)
	prompt := ui.NewSignal("")
	reply := ui.NewSignal("")
	send := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		r, ok := suggestionReplies[p]
		if !ok {
			r = suggestionFallback
		}
		prompt.Set(p)
		reply.Set(r)
		hasTurn.Set(true)
		text.Set("")
	}
	ui.Column().Style(s.Width(previewWidth(512)), s.Gap(24), s.PaddingY(24)).Children(func() {
		ui.Dynamic(func() {
			if !hasTurn.Get() {
				return
			}
			ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
				userTurn(prompt.Get())
				assistantTurn(func() { paragraph(reply.Get()) })
			})
		})
		ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
			suggestionRow(send)
			suggestionComposer(text, send)
		})
	})
}

func suggestionComposer(text *ui.Signal[string], send func(string)) ui.Element {
	submit := func() { send(text.Peek()) }
	return composerGroup(group.Props{Textarea: true, BlockEnd: func() {
		components.Button("", components.ButtonProps{
			Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM, Icon: plusIcon, Title: "Attach files",
		}).Style(s.Radius(999))
		ui.Box().Style(s.Grow(1), s.Height(1))
		ui.Dynamic(func() {
			can := strings.TrimSpace(text.Get()) != ""
			components.Button("", components.ButtonProps{
				Size: components.ButtonSizeIconSM, Icon: arrowUpIcon, Title: "Send", Disabled: !can,
			}).Style(s.Radius(999)).OnClick(submit)
		})
	}}, func() ui.Element {
		return composerTextarea(text, "Ask the agent to change your code...", "Prompt", 64, 12, submit)
	})
}
