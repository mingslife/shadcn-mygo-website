package questionnaire

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/card"
	"github.com/mingslife/shadcn-mygo/components/dialog"
	q "github.com/mingslife/shadcn-mygo/components/questionnaire"
	"github.com/mingslife/shadcn-mygo/theme"
)

type demo struct {
	questions []q.Question
	props     q.Props
	state     *q.State
	saved     q.State
	message   *ui.Signal[string]
	open      *ui.Signal[bool]
	shortcuts *ui.Signal[string]
}

// savedState builds a snapshot State holding the values Reset copies in.
func savedState(index int, answers [][]int, text ...string) q.State {
	st := q.NewState()
	st.Index.Set(index)
	st.Answers.Set(answers)
	if len(text) > 0 {
		st.Text.Set(text)
	}
	return *st
}

func required(title, description string, choices ...string) q.Question {
	return q.Question{Title: title, Description: description, Choices: choices, Required: true}
}

var demoData = newDemo(&demo{
	questions: []q.Question{
		{
			Title: "What should the agent build next?", Description: "Choose a direction or describe another task.", Required: true,
			Choices:            []string{"Tool call timeline", "Approval checkpoints", "Sub-agent handoffs"},
			ChoiceDescriptions: []string{"Show what the agent ran and what came back.", "Ask before sensitive or destructive actions.", "Make delegated work and results easier to follow."},
			InputLabel:         "Another agent feature", Placeholder: "Describe another feature…",
		},
		{Title: "What should every progress update include?", Description: "Select all that apply, or skip this question.", Multi: true, Choices: []string{"Progress", "Decisions", "Risks", "Next step"}},
		required("When should work begin?", "Choose when the agent should begin the work.", "Start now", "Next development cycle", "Add it to the backlog"),
	}, props: q.Props{Shortcuts: "letters", SubmitLabel: "Save plan"},
})
var multipleData = newDemo(&demo{questions: []q.Question{{Title: "What context should the agent inspect?", Description: "Select every source that may affect the implementation.", Choices: []string{"Relevant source files", "Existing tests", "Architecture documentation", "Recent commit history"}, Required: true, Multi: true}}, props: q.Props{Shortcuts: "letters", HideProgress: true, SubmitLabel: "Share context"}})
var freeformData = newDemo(&demo{questions: []q.Question{{Title: "How should the agent approach this refactor?", Description: "Choose a strategy or write a more specific instruction.", Choices: []string{"Make the smallest safe change", "Refactor one module at a time", "Replace the implementation completely"}, Required: true, InputLabel: "Another refactoring approach", Placeholder: "Describe another approach…"}}, props: q.Props{Shortcuts: "letters", HideProgress: true, SubmitLabel: "Use this approach"}})
var skipData = newDemo(&demo{questions: []q.Question{
	required("What kind of change is this?", "Choose the category that best describes the work.", "New feature", "Bug fix", "Refactor"),
	{Title: "Are there any implementation constraints?", Description: "Answer if needed, or intentionally skip this question.", Choices: []string{"Do not add dependencies", "Do not change the database", "Preserve the public API"}, InputLabel: "Another implementation constraint", Placeholder: "Describe another constraint…"},
	required("How should the work be reviewed?", "Choose the checks the agent should complete before handoff.", "Run the test suite", "Review the final diff", "Tests and diff review"),
}, props: q.Props{SubmitLabel: "Submit brief"}})
var shortcutsData = newDemo(&demo{questions: []q.Question{required("What should the agent do next?", "Use the displayed shortcut or navigate with the keyboard.", "Inspect the implementation", "Run the relevant tests", "Prepare the patch")}, props: q.Props{Shortcuts: "letters", HideProgress: true, SubmitLabel: "Confirm action"}})
var validationData = newDemo(&demo{questions: []q.Question{
	required("How much detail should the answer include?", "Choose the response depth.", "Concise summary", "Complete answer"),
	required("Who will read the answer?", "Public answers require complete context.", "My team", "Public audience"),
}, props: q.Props{HideSkip: true, SubmitLabel: "Validate answers"}})
var controlledData = newDemo(&demo{questions: []q.Question{
	required("What may the agent change?", "The host stores the active checkpoint while Questionnaire navigates.", "Only the target component", "Component and related tests", "The complete feature area"),
	required("Which verification level should it use?", "", "Targeted tests", "Package tests and typecheck", "Full workspace verification"),
	required("What should the agent return when finished?", "", "Concise summary", "Summary with changed files", "Detailed implementation handoff"),
}, props: q.Props{HideSkip: true, SubmitLabel: "Save workflow"}})
var resumeData = newDemo(&demo{questions: []q.Question{
	required("What kind of migration is this?", "This answer was saved during the previous session.", "Incremental migration", "Single cutover"),
	{Title: "How should the migration be verified?", Description: "These checks were selected during the previous session.", Choices: []string{"Run migration tests", "Run the typecheck", "Perform a manual smoke test"}, Multi: true, Required: true},
	{Title: "Anything else the agent should remember?", Description: "This note was saved with the draft.", InputLabel: "Saved migration note"},
}, props: q.Props{HideSkip: true, SubmitLabel: "Update draft"}, saved: savedState(1, [][]int{{0}, {0, 1}, nil}, "", "", "Keep the existing public API stable.")})
var conditionalData = newDemo(&demo{questions: []q.Question{
	required("Where should the agent run?", "Cloud runs add an environment question to this flow.", "Local workspace", "Cloud workspace"),
	required("Which cloud environment should it use?", "", "Preview", "Staging", "Isolated sandbox"),
	required("When should the agent request approval?", "", "Before writing files", "Before running commands", "Only for sensitive actions"),
}, props: q.Props{HideSkip: true, SubmitLabel: "Save execution plan"}, saved: savedState(0, [][]int{{0}})})
var navigationStateData = newDemo(&demo{questions: []q.Question{
	required("What may the agent modify?", "Next is intentionally disabled until an answer is selected.", "Project files", "Project files and tests", "Files, tests, and configuration"),
	required("What must pass before completion?", "", "Tests", "Tests and types", "Tests, types, and visual QA"),
}, props: q.Props{HideSkip: true, DisableNextWhenUnanswered: true, SubmitLabel: "Save permissions"}})
var progressData = newDemo(&demo{questions: []q.Question{
	required("How large is the change?", "", "Small patch", "Feature-sized change", "Cross-package change"),
	required("How should commits be organized?", "", "Single commit", "Logical commits", "Squash before review"),
	required("Which tests should run?", "", "Targeted tests", "Package suite", "Full workspace"),
	required("How should the work be delivered?", "", "Patch only", "Committed locally", "Push a review branch"),
}, props: q.Props{HideSkip: true, SubmitLabel: "Finish plan", Progress: segmentProgress}})
var animatedData = newDemo(&demo{questions: []q.Question{
	required("What should the agent do?", "Choose the task for this run.", "Implement the requested change", "Debug the current behavior", "Review the implementation"),
	required("How should the work be reviewed?", "Select the verification depth.", "Targeted checks", "Complete test suite", "Tests and manual QA"),
	required("How should the result be delivered?", "Choose the final handoff format.", "Concise summary", "Summary and changed files", "Detailed review handoff"),
}, props: q.Props{HideSkip: true, AnimateItems: true, SubmitLabel: "Save workflow"}})
var cardData = newDemo(&demo{questions: []q.Question{
	required("What should the agent work on?", "Choose the task that should be handled next.", "Fix the failing tests", "Refactor the data layer", "Update the integration guide"),
	required("What should the final handoff include?", "Pick the level of detail needed for review.", "Summary only", "Summary and changed files", "Full review handoff"),
}, props: q.Props{Shortcuts: "numbers", HideSkip: true, SubmitLabel: "Create task"}})
var dialogData = newDemo(&demo{questions: []q.Question{
	required("Which files are in scope?", "Choose how broadly the agent can update the workspace.", "Component only", "Complete feature directory", "Any related workspace file"),
	required("How much verification is needed?", "Choose the checks the agent should run before handoff.", "Targeted tests", "Package tests", "Full workspace verification"),
}, props: q.Props{HideSkip: true, SubmitLabel: "Send answer"}})

func newDemo(d *demo) *demo {
	d.state = q.NewState()
	d.message = ui.NewSignal("")
	d.open = ui.NewSignal(false)
	d.shortcuts = ui.NewSignal(d.props.Shortcuts)
	d.state.Reset(d.saved)
	return d
}

func segmentProgress(current, total int) {
	tk := theme.TokensOf()
	ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Role(ui.RoleProgress).Label("Questionnaire progress").Range(0, float64(total), float64(current)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
			for i := 0; i < total; i++ {
				color := tk.Muted
				if i < current {
					color = tk.Primary
				}
				ui.Box().Style(s.Grow(1), s.Height(6), s.Radius(999), s.Background(color))
			}
		})
		ui.Textf("Checkpoint %d of %d", current, total).Style(s.FontSize(12), s.TextColor(tk.MutedForeground))
	})
}

func render(d *demo, content func()) {
	width := ui.Current().Size().Get().Width
	ui.Column().Style(s.Width(min(440, max(0, width-40))), s.Gap(14)).Children(func() {
		ui.Dynamic(func() {
			content()
			ui.Show(func() bool { return d.message.Get() != "" }, func() {
				ui.Text(d.message.Get()).Style(s.FontSize(13), s.TextColor(theme.TokensOf().MutedForeground))
			})
		})
	})
}

func save(d *demo, questions []q.Question) {
	answers := d.state.Answers.Peek()
	text := d.state.Text.Peek()
	skipped := d.state.Skipped.Peek()
	var summary []string
	for i, question := range questions {
		if question.Disabled {
			continue
		}
		var selected []string
		if i < len(answers) {
			for _, choice := range answers[i] {
				if choice >= 0 && choice < len(question.Choices) {
					selected = append(selected, question.Choices[choice])
				}
			}
		}
		if i < len(text) && text[i] != "" {
			selected = append(selected, text[i])
		}
		if i < len(skipped) && skipped[i] {
			selected = append(selected, "Skipped")
		}
		summary = append(summary, strings.Join(selected, ", "))
	}
	d.message.Set("Saved: " + strings.Join(summary, " · "))
}

func simple(d *demo) {
	render(d, func() {
		q.WithProps(d.questions, d.state, d.props, func() { save(d, d.questions) })
	})
}

func Demo()            { simple(demoData) }
func Multiple()        { simple(multipleData) }
func Freeform()        { simple(freeformData) }
func Skip()            { simple(skipData) }
func NavigationState() { simple(navigationStateData) }
func Progress()        { simple(progressData) }
func Animated()        { simple(animatedData) }

func Shortcuts() {
	d := shortcutsData
	render(d, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			for _, mode := range []string{"none", "letters", "numbers"} {
				mode := mode
				button.Button(mode, button.ButtonProps{Variant: button.Outline}).OnClick(func() { d.shortcuts.Set(mode) })
			}
		})
		props := d.props
		props.Shortcuts = d.shortcuts.Get()
		q.WithProps(d.questions, d.state, props, func() { save(d, d.questions) })
	})
}

func Controlled() {
	d := controlledData
	render(d, func() {
		labels := []string{"Change scope", "Verification", "Final output"}
		index := d.state.Index.Get()
		if index >= 0 && index < len(labels) {
			ui.Text("Current checkpoint: "+labels[index]).Style(s.FontSize(13), s.TextColor(theme.TokensOf().MutedForeground))
		}
		q.WithProps(d.questions, d.state, d.props, func() { save(d, d.questions) })
	})
}

func Resume() {
	d := resumeData
	render(d, func() {
		button.Button("Reset changes", button.ButtonProps{Variant: button.Outline}).OnClick(func() {
			d.state.Reset(d.saved)
			d.message.Set("Saved answers restored")
		})
		q.WithProps(d.questions, d.state, d.props, func() { save(d, d.questions) })
	})
}

func Conditional() {
	d := conditionalData
	render(d, func() {
		questions := append([]q.Question(nil), d.questions...)
		answers := d.state.Answers.Get()
		questions[1].Disabled = len(answers) == 0 || len(answers[0]) == 0 || answers[0][0] != 1
		q.WithProps(questions, d.state, d.props, func() { save(d, questions) })
	})
}

func Card() {
	d := cardData
	render(d, func() {
		card.Card(func() {
			card.Content(func() { q.WithProps(d.questions, d.state, d.props, func() { save(d, d.questions) }) }).Style(s.Width(s.Fill))
		}).Style(s.Width(s.Fill))
	})
}

func Validation() {
	d := validationData
	render(d, func() {
		card.Card(func() {
			card.Content(func() {
				q.WithProps(d.questions, d.state, d.props, func() {
					answers := d.state.Answers.Peek()
					if len(answers) > 1 && len(answers[0]) > 0 && answers[0][0] == 0 && len(answers[1]) > 0 && answers[1][0] == 1 {
						errs := append([]string(nil), d.state.Errors.Peek()...)
						for len(errs) < len(d.questions) {
							errs = append(errs, "")
						}
						errs[0] = "Public answers need enough context. Choose a complete answer."
						d.state.Errors.Set(errs)
						d.state.Index.Set(0)
						d.message.Set("")
						return
					}
					save(d, d.questions)
				})
			}).Style(s.Width(s.Fill))
		}).Style(s.Width(s.Fill))
	})
}

func Dialog() {
	d := dialogData
	render(d, func() {
		button.Button("Open clarification", button.ButtonProps{Variant: button.Outline}).OnClick(func() {
			d.open.Set(true)
			d.message.Set("")
			d.state.Reset(d.saved)
		})
		dialog.Dialog(d.open, dialog.Props{Title: "Clarification", Width: 384}, func() {
			props := d.props
			props.HideFirstPrevious = true
			props.Actions = func(actions func()) {
				dialog.Footer(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
						button.Button("Cancel", button.ButtonProps{Variant: button.Outline}).OnClick(func() { d.open.Set(false) })
						actions()
					})
				})
			}
			q.WithProps(d.questions, d.state, props, func() {
				save(d, d.questions)
				d.open.Set(false)
			})
		})
	})
}
