package questionnaire

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var questions = []components.QuestionnaireQuestion{
	{
		Title:       "What brings you here?",
		Description: "Pick the closest match — it shapes what we show next.",
		Choices:     []string{"Building a product", "Learning MyGo", "Just browsing"},
	},
	{
		Title:       "Which topics interest you?",
		Description: "Choose as many as you like.",
		Multi:       true,
		Choices:     []string{"Components", "Theming", "Animation", "Accessibility"},
	},
	{
		Title:   "Want release updates?",
		Choices: []string{"Yes, monthly", "Only major releases", "No thanks"},
	},
}

var state components.QuestionnaireState

// Demo is the three-question wizard with previous, skip and submit.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(440).Children(func() {
		if _, done := components.Questionnaire(c, questions, &state); done {
			ui.Text(c, "Thanks! Answers recorded.").FontSize(14).
				TextColor(tk.MutedForeground)
		}
	})
}
