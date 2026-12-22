package questionnaire

import (
	"fmt"
	"strings"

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
	state     q.State
	saved     q.State
	message   string
	open      bool
}

func required(title, description string, choices ...string) q.Question {
	return q.Question{Title: title, Description: description, Choices: choices, Required: true}
}

var demos = map[string]*demo{
	"demo": {
		questions: []q.Question{
			{Title: "What should the agent build next?", Description: "Choose a direction or describe another task.", Required: true,
				Choices:            []string{"Tool call timeline", "Approval checkpoints", "Sub-agent handoffs"},
				ChoiceDescriptions: []string{"Show what the agent ran and what came back.", "Ask before sensitive or destructive actions.", "Make delegated work and results easier to follow."},
				InputLabel:         "Another agent feature", Placeholder: "Describe another feature…"},
			{Title: "What should every progress update include?", Description: "Select all that apply, or skip this question.", Multi: true, Choices: []string{"Progress", "Decisions", "Risks", "Next step"}},
			required("When should work begin?", "Choose when the agent should begin the work.", "Start now", "Next development cycle", "Add it to the backlog"),
		}, props: q.Props{Shortcuts: "letters", SubmitLabel: "Save plan"},
	},
	"multiple": {questions: []q.Question{{Title: "What context should the agent inspect?", Description: "Select every source that may affect the implementation.", Choices: []string{"Relevant source files", "Existing tests", "Architecture documentation", "Recent commit history"}, Required: true, Multi: true}}, props: q.Props{Shortcuts: "letters", HideProgress: true, SubmitLabel: "Share context"}},
	"freeform": {questions: []q.Question{{Title: "How should the agent approach this refactor?", Description: "Choose a strategy or write a more specific instruction.", Choices: []string{"Make the smallest safe change", "Refactor one module at a time", "Replace the implementation completely"}, Required: true, InputLabel: "Another refactoring approach", Placeholder: "Describe another approach…"}}, props: q.Props{Shortcuts: "letters", HideProgress: true, SubmitLabel: "Use this approach"}},
	"skip": {questions: []q.Question{
		required("What kind of change is this?", "Choose the category that best describes the work.", "New feature", "Bug fix", "Refactor"),
		{Title: "Are there any implementation constraints?", Description: "Answer if needed, or intentionally skip this question.", Choices: []string{"Do not add dependencies", "Do not change the database", "Preserve the public API"}, InputLabel: "Another implementation constraint", Placeholder: "Describe another constraint…"},
		required("How should the work be reviewed?", "Choose the checks the agent should complete before handoff.", "Run the test suite", "Review the final diff", "Tests and diff review"),
	}, props: q.Props{SubmitLabel: "Submit brief"}},
	"shortcuts": {questions: []q.Question{required("What should the agent do next?", "Use the displayed shortcut or navigate with the keyboard.", "Inspect the implementation", "Run the relevant tests", "Prepare the patch")}, props: q.Props{Shortcuts: "letters", HideProgress: true, SubmitLabel: "Confirm action"}},
	"validation": {questions: []q.Question{
		required("How much detail should the answer include?", "Choose the response depth.", "Concise summary", "Complete answer"),
		required("Who will read the answer?", "Public answers require complete context.", "My team", "Public audience"),
	}, props: q.Props{HideSkip: true, SubmitLabel: "Validate answers"}},
	"controlled": {questions: []q.Question{
		required("What may the agent change?", "The host stores the active checkpoint while Questionnaire navigates.", "Only the target component", "Component and related tests", "The complete feature area"),
		required("Which verification level should it use?", "", "Targeted tests", "Package tests and typecheck", "Full workspace verification"),
		required("What should the agent return when finished?", "", "Concise summary", "Summary with changed files", "Detailed implementation handoff"),
	}, props: q.Props{HideSkip: true, SubmitLabel: "Save workflow"}},
	"resume": {questions: []q.Question{
		required("What kind of migration is this?", "This answer was saved during the previous session.", "Incremental migration", "Single cutover"),
		{Title: "How should the migration be verified?", Description: "These checks were selected during the previous session.", Choices: []string{"Run migration tests", "Run the typecheck", "Perform a manual smoke test"}, Multi: true, Required: true},
		{Title: "Anything else the agent should remember?", Description: "This note was saved with the draft.", InputLabel: "Saved migration note"},
	}, props: q.Props{HideSkip: true, SubmitLabel: "Update draft"}, saved: q.State{Index: 1, Answers: [][]int{{0}, {0, 1}, nil}, Text: []string{"", "", "Keep the existing public API stable."}}},
	"conditional": {questions: []q.Question{
		required("Where should the agent run?", "Cloud runs add an environment question to this flow.", "Local workspace", "Cloud workspace"),
		required("Which cloud environment should it use?", "", "Preview", "Staging", "Isolated sandbox"),
		required("When should the agent request approval?", "", "Before writing files", "Before running commands", "Only for sensitive actions"),
	}, props: q.Props{HideSkip: true, SubmitLabel: "Save execution plan"}, saved: q.State{Answers: [][]int{{0}}}},
	"navigation-state": {questions: []q.Question{
		required("What may the agent modify?", "Next is intentionally disabled until an answer is selected.", "Project files", "Project files and tests", "Files, tests, and configuration"),
		required("What must pass before completion?", "", "Tests", "Tests and types", "Tests, types, and visual QA"),
	}, props: q.Props{HideSkip: true, DisableNextWhenUnanswered: true, SubmitLabel: "Save permissions"}},
	"progress": {questions: []q.Question{
		required("How large is the change?", "", "Small patch", "Feature-sized change", "Cross-package change"),
		required("How should commits be organized?", "", "Single commit", "Logical commits", "Squash before review"),
		required("Which tests should run?", "", "Targeted tests", "Package suite", "Full workspace"),
		required("How should the work be delivered?", "", "Patch only", "Committed locally", "Push a review branch"),
	}, props: q.Props{HideSkip: true, SubmitLabel: "Finish plan", Progress: segmentProgress}},
	"animated": {questions: []q.Question{
		required("What should the agent do?", "Choose the task for this run.", "Implement the requested change", "Debug the current behavior", "Review the implementation"),
		required("How should the work be reviewed?", "Select the verification depth.", "Targeted checks", "Complete test suite", "Tests and manual QA"),
		required("How should the result be delivered?", "Choose the final handoff format.", "Concise summary", "Summary and changed files", "Detailed review handoff"),
	}, props: q.Props{HideSkip: true, AnimateItems: true, SubmitLabel: "Save workflow"}},
	"card": {questions: []q.Question{
		required("What should the agent work on?", "Choose the task that should be handled next.", "Fix the failing tests", "Refactor the data layer", "Update the integration guide"),
		required("What should the final handoff include?", "Pick the level of detail needed for review.", "Summary only", "Summary and changed files", "Full review handoff"),
	}, props: q.Props{Shortcuts: "numbers", HideSkip: true, SubmitLabel: "Create task"}},
	"dialog": {questions: []q.Question{
		required("Which files are in scope?", "Choose how broadly the agent can update the workspace.", "Component only", "Complete feature directory", "Any related workspace file"),
		required("How much verification is needed?", "Choose the checks the agent should run before handoff.", "Targeted tests", "Package tests", "Full workspace verification"),
	}, props: q.Props{HideSkip: true, SubmitLabel: "Send answer"}},
}

func init() {
	for _, d := range demos {
		d.state.Reset(d.saved)
	}
}

func segmentProgress(c *ui.Context, current, total int) {
	tk := theme.TokensOf(c)
	ui.Column(c).Gap(8).FillWidth().Role(ui.RoleProgress).Label("Questionnaire progress").Range(0, float64(total), float64(current)).Children(func() {
		ui.Row(c).Gap(6).FillWidth().Children(func() {
			for i := 0; i < total; i++ {
				color := tk.Muted
				if i < current {
					color = tk.Primary
				}
				ui.Box(c).Grow(1).Height(6).Radius(999).Background(color)
			}
		})
		ui.Text(c, fmt.Sprintf("Checkpoint %d of %d", current, total)).FontSize(12).TextColor(tk.MutedForeground)
	})
}

func render(c *ui.Context, name string) {
	d := demos[name]
	tk := theme.TokensOf(c)
	width, _ := c.Size()
	ui.Column(c).Width(min(440, max(0, width-40))).Gap(14).Children(func() {
		if name == "shortcuts" {
			ui.Row(c).Gap(8).Children(func() {
				for _, mode := range []string{"none", "letters", "numbers"} {
					mode := mode
					if button.Button(c, mode, button.ButtonProps{Variant: button.Outline}).Clicked() {
						d.props.Shortcuts = mode
						c.Invalidate()
					}
				}
			})
		}
		if name == "controlled" {
			ui.Text(c, fmt.Sprintf("Current checkpoint: %d", d.state.Index+1)).FontSize(13).TextColor(tk.MutedForeground)
		}
		if name == "resume" && button.Button(c, "Reset changes", button.ButtonProps{Variant: button.Outline}).Clicked() {
			d.state.Reset(d.saved)
			d.message = "Saved answers restored"
			c.Invalidate()
		}
		if name == "dialog" {
			if button.Button(c, "Open clarification", button.ButtonProps{Variant: button.Outline}).Clicked() {
				d.open = true
				d.message = ""
				d.state.Reset(d.saved)
				c.Invalidate()
			}
			dialog.Dialog(c, &d.open, dialog.Props{Title: "Clarification", Width: 384}, func() {
				draw(c, name, d)
			})
		} else if name == "card" || name == "validation" {
			card.Card(c, func() { card.Content(c, func() { draw(c, name, d) }).FillWidth() }).FillWidth()
		} else {
			draw(c, name, d)
		}
		if d.message != "" {
			ui.Text(c, d.message).FontSize(13).TextColor(tk.MutedForeground)
		}
	})
}

func draw(c *ui.Context, name string, d *demo) {
	questions := append([]q.Question(nil), d.questions...)
	if name == "conditional" {
		questions[1].Disabled = len(d.state.Answers) == 0 || len(d.state.Answers[0]) == 0 || d.state.Answers[0][0] != 1
	}
	props := d.props
	if name == "dialog" {
		props.HideFirstPrevious = true
		props.Actions = func(c *ui.Context, actions func()) {
			dialog.Footer(c, func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					if button.Button(c, "Cancel", button.ButtonProps{Variant: button.Outline}).Clicked() {
						d.open = false
						c.Invalidate()
					}
					actions()
				})
			})
		}
	}
	if _, done := q.WithProps(c, questions, &d.state, props); done {
		if name == "validation" && len(d.state.Answers[0]) > 0 && d.state.Answers[0][0] == 0 && len(d.state.Answers[1]) > 0 && d.state.Answers[1][0] == 1 {
			d.state.Index = 0
			d.state.Errors[0] = "Public answers need enough context. Choose a complete answer."
			d.message = ""
		} else {
			var answers []string
			for i, question := range questions {
				if question.Disabled {
					continue
				}
				var selected []string
				for _, choice := range d.state.Answers[i] {
					if choice >= 0 && choice < len(question.Choices) {
						selected = append(selected, question.Choices[choice])
					}
				}
				if d.state.Text[i] != "" {
					selected = append(selected, d.state.Text[i])
				}
				if d.state.Skipped[i] {
					selected = append(selected, "Skipped")
				}
				answers = append(answers, strings.Join(selected, ", "))
			}
			d.message = "Saved: " + strings.Join(answers, " · ")
			if name == "dialog" {
				d.open = false
			}
		}
		c.Invalidate()
	}
}

func Demo(c *ui.Context) { render(c, "demo") }
