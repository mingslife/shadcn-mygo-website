package questionnaire

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

var demos = map[string]*demo{
	"demo": demoData, "multiple": multipleData, "freeform": freeformData,
	"skip": skipData, "shortcuts": shortcutsData, "validation": validationData,
	"controlled": controlledData, "resume": resumeData, "conditional": conditionalData,
	"navigation-state": navigationStateData, "progress": progressData, "animated": animatedData,
	"card": cardData, "dialog": dialogData,
}

func testDemo(t *testing.T, name string) *ui.Tester {
	t.Helper()
	d := demos[name]
	d.state.Reset(d.saved)
	d.message.Set("")
	d.open.Set(false)
	d.shortcuts.Set(d.props.Shortcuts)
	view, ok := registry.Get("questionnaire/" + name)
	if !ok {
		t.Fatalf("unregistered demo %s", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
	}, float32(720), float32(700))
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
}

func TestRegisteredDemos(t *testing.T) {
	for _, name := range []string{"demo", "multiple", "freeform", "skip", "shortcuts", "validation", "controlled", "resume", "conditional", "navigation-state", "progress", "animated", "card", "dialog"} {
		t.Run(name, func(t *testing.T) {
			tt := testDemo(t, name)
			if name == "dialog" {
				click(t, tt, "Open clarification")
			}
			if !tt.HasText(demos[name].questions[demos[name].state.Index.Get()].Title) {
				t.Fatal("question not rendered")
			}
			if name == "dialog" {
				click(t, tt, "Cancel")
			}
		})
	}
}

func TestExamplesFitDocumentationPreviews(t *testing.T) {
	for _, tc := range []struct {
		name   string
		height int
		action string
	}{
		{"demo", 560, "Next"}, {"multiple", 420, "Share context"},
		{"freeform", 420, "Use this approach"}, {"skip", 520, "Next"},
		{"shortcuts", 480, "Confirm action"}, {"validation", 520, "Next"},
		{"controlled", 520, "Next"}, {"resume", 520, "Next"},
		{"conditional", 520, "Next"}, {"navigation-state", 480, "Next"},
		{"progress", 520, "Next"}, {"animated", 520, "Next"},
		{"card", 560, "Next"}, {"dialog", 560, "Next"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := demos[tc.name]
			d.state.Reset(d.saved)
			d.message.Set("")
			d.open.Set(false)
			d.shortcuts.Set(d.props.Shortcuts)
			view, ok := registry.Get("questionnaire/" + tc.name)
			if !ok {
				t.Fatalf("unregistered demo %s", tc.name)
			}
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20)).Children(view)
			}, float32(638), float32(tc.height))
			if tc.name == "dialog" {
				click(t, tt, "Open clarification")
			}
			action, ok := tt.AccessByRole(ui.RoleButton, tc.action)
			if !ok {
				t.Fatalf("action %q missing", tc.action)
			}
			r := action.Bounds
			if r.H < 28 || r.X < 0 || r.Y < 0 || r.X+r.W > 638 || r.Y+r.H > float32(tc.height) {
				t.Errorf("action outside preview: %+v", r)
			}
			if tc.name == "dialog" {
				click(t, tt, "Cancel")
			}
		})
	}
}

func TestConditionalAndValidation(t *testing.T) {
	tt := testDemo(t, "conditional")
	click(t, tt, "Next")
	if !tt.HasText("When should the agent request approval?") {
		t.Fatal("local should bypass cloud environment")
	}
	click(t, tt, "Previous")
	click(t, tt, "Cloud workspace")
	click(t, tt, "Next")
	if !tt.HasText("Which cloud environment should it use?") {
		t.Fatal("cloud environment missing")
	}

	tt = testDemo(t, "validation")
	click(t, tt, "Concise summary")
	click(t, tt, "Next")
	click(t, tt, "Public audience")
	click(t, tt, "Validate answers")
	if !tt.HasText("Public answers need enough context. Choose a complete answer.") {
		t.Fatal("cross-question validation missing")
	}
	click(t, tt, "Complete answer")
	click(t, tt, "Next")
	click(t, tt, "Validate answers")
	if !tt.HasText("Saved: Complete answer · Public audience") {
		t.Fatal("valid answers not saved")
	}
}

func TestResumeAndDialog(t *testing.T) {
	tt := testDemo(t, "resume")
	click(t, tt, "Perform a manual smoke test")
	click(t, tt, "Reset changes")
	if answers := demos["resume"].state.Answers.Get(); len(answers[1]) != 2 || demos["resume"].state.Index.Get() != 1 {
		t.Fatal("saved state not restored")
	}

	tt = testDemo(t, "dialog")
	click(t, tt, "Open clarification")
	click(t, tt, "Cancel")
	if demos["dialog"].open.Get() {
		t.Fatal("cancel did not close dialog")
	}
	click(t, tt, "Open clarification")
	click(t, tt, "Component only")
	click(t, tt, "Next")
	click(t, tt, "Targeted tests")
	click(t, tt, "Send answer")
	if demos["dialog"].open.Get() || demos["dialog"].message.Get() == "" {
		t.Fatal("dialog submit did not close and save")
	}
}

func TestDialogFooterAndBlankPanel(t *testing.T) {
	tt := testDemo(t, "dialog")
	click(t, tt, "Open clarification")
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Clarification")
	if !ok {
		t.Fatal("dialog not found")
	}
	if panel.Bounds.W != 384 {
		t.Fatalf("dialog width = %v, want 384", panel.Bounds.W)
	}
	cancel, cancelOK := tt.AccessByRole(ui.RoleButton, "Cancel")
	next, nextOK := tt.AccessByRole(ui.RoleButton, "Next")
	if !cancelOK || !nextOK || cancel.Bounds.Y != next.Bounds.Y || cancel.Bounds.X >= next.Bounds.X {
		t.Fatalf("actions not aligned in footer: cancel=%+v next=%+v", cancel, next)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Previous"); ok {
		t.Fatal("previous should be hidden on the first question")
	}
	image := tt.Image()
	x := int(panel.Bounds.X + 8)
	footer := image.RGBAAt(x, int(cancel.Bounds.Y+cancel.Bounds.H/2))
	body := image.RGBAAt(x, int(panel.Bounds.Y+32))
	if footer.R >= body.R && footer.G >= body.G && footer.B >= body.B {
		t.Fatalf("footer background is not shaded: footer=%v body=%v", footer, body)
	}
	tt.ClickAt(ui.Point{X: panel.Bounds.X + 8, Y: panel.Bounds.Y + panel.Bounds.H/2})
	if !demos["dialog"].open.Get() {
		t.Fatal("clicking empty dialog space dismissed it")
	}
	click(t, tt, "Component only")
	click(t, tt, "Next")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Previous"); !ok {
		t.Fatal("previous should appear on the second question")
	}
	click(t, tt, "Cancel")
}

func TestShortcutsAndNavigationState(t *testing.T) {
	tt := testDemo(t, "shortcuts")
	click(t, tt, "numbers")
	tt.Key(0, ui.Key2)
	if got := demos["shortcuts"].state.Answers.Get()[0]; len(got) != 1 || got[0] != 1 {
		t.Fatalf("number shortcut: %v", got)
	}
	click(t, tt, "Confirm action")
	if demos["shortcuts"].message.Get() == "" {
		t.Fatal("shortcut answer was not submitted")
	}

	tt = testDemo(t, "navigation-state")
	next, ok := tt.AccessByRole(ui.RoleButton, "Next")
	if !ok || !next.Disabled {
		t.Fatal("unanswered navigation should be disabled")
	}
	click(t, tt, "Project files")
	next, ok = tt.AccessByRole(ui.RoleButton, "Next")
	if !ok || next.Disabled {
		t.Fatal("answered navigation should be enabled")
	}
	click(t, tt, "Next")
	if demos["navigation-state"].state.Index.Get() != 1 {
		t.Fatal("answered navigation did not advance")
	}
}

func TestControlledCheckpointLabel(t *testing.T) {
	tt := testDemo(t, "controlled")
	if !tt.HasText("Current checkpoint: Change scope") {
		t.Fatal("initial checkpoint label missing")
	}
	click(t, tt, "Only the target component")
	click(t, tt, "Next")
	if !tt.HasText("Current checkpoint: Verification") {
		t.Fatal("checkpoint label did not follow navigation")
	}
}

func TestExampleSourceIsolation(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/example-inventory", "-generate")
	cmd.Dir = ".."
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("generate example sources: %v", err)
	}
	var sources map[string]string
	if err := json.Unmarshal(output, &sources); err != nil {
		t.Fatal(err)
	}
	markers := map[string]string{
		"demo":             "What should the agent build next?",
		"multiple":         "What context should the agent inspect?",
		"freeform":         "How should the agent approach this refactor?",
		"skip":             "What kind of change is this?",
		"shortcuts":        "What should the agent do next?",
		"validation":       "How much detail should the answer include?",
		"controlled":       "What may the agent change?",
		"resume":           "What kind of migration is this?",
		"conditional":      "Where should the agent run?",
		"navigation-state": "What may the agent modify?",
		"progress":         "How large is the change?",
		"animated":         "What should the agent do?",
		"card":             "What should the agent work on?",
		"dialog":           "Which files are in scope?",
	}
	for name, marker := range markers {
		source := sources["questionnaire/"+name]
		if !strings.Contains(source, marker) {
			t.Errorf("%s: own question missing", name)
		}
		for other, forbidden := range markers {
			if other != name && strings.Contains(source, forbidden) {
				t.Errorf("%s: contains %s question", name, other)
			}
		}
	}
	special := map[string]string{
		"shortcuts":   "d.shortcuts.Get()",
		"validation":  "Public answers need enough context",
		"controlled":  "Current checkpoint:",
		"resume":      "Reset changes",
		"conditional": "questions[1].Disabled",
		"progress":    "segmentProgress",
		"dialog":      "Open clarification",
	}
	for name, marker := range special {
		if !strings.Contains(sources["questionnaire/"+name], marker) {
			t.Errorf("%s: behavior %q missing", name, marker)
		}
		for other := range markers {
			if other != name && strings.Contains(sources["questionnaire/"+other], marker) {
				t.Errorf("%s: contains %s-specific behavior %q", other, name, marker)
			}
		}
	}
}
