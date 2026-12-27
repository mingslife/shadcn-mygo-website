package aielements

import (
	"bytes"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(demo func(), width, height float32) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		demo()
	}, width, height)
}

func TestExamplesRender(t *testing.T) {
	tests := []struct {
		name string
		demo func()
		text string
	}{
		{"tool-demo", ToolDemo, "Failed to run pnpm --version"},
		{"tool-states", ToolStates, "Denied rm -rf dist"},
		{"tool-sheet", ToolSheet, "Send message"},
		{"tool-approval", ToolApproval, "Send message"},
		{"message-pattern", MessagePattern, "How do I add a settings dialog?"},
		{"model-selector-demo", ModelSelectorDemo, "GPT-5"},
		{"prompt-input-demo", PromptInputDemo, "Effort"},
		{"chat-demo", ChatDemo, "What should we build?"},
		{"reasoning-demo", ReasoningDemo, "Thought for 5s"},
		{"reasoning-duration", ReasoningDuration, "12s"},
		{"chain-of-thought-demo", ChainOfThoughtDemo, "Researched in 3 steps"},
		{"plan-demo", PlanDemo, "Plan: migrate to Base UI"},
		{"plan-description", PlanDescription, "Plan: add dark mode"},
		{"queue-demo", QueueDemo, "4 completed"},
		{"queue-descriptions", QueueDescriptions, "3 to do"},
		{"task-demo", TaskDemo, "Found the project files"},
		{"terminal-demo", TerminalDemo, "Ran pnpm build"},
		{"terminal-error", TerminalError, "pnpm lint exited with code 1"},
		{"stack-trace-demo", StackTraceDemo, "Failed: TypeError: Cannot read properties of undefined (reading 'email')"},
		{"stack-trace-frames", StackTraceFrames, "Failed: TypeError: Cannot read properties of undefined (reading 'total')"},
		{"test-results-demo", TestResultsDemo, "Ran 5 tests, 1 failed"},
		{"test-results-suites", TestResultsSuites, "Ran 8 tests, 2 failed, 1 skipped"},
		{"subagent-demo", SubagentDemo, "Ran the research subagent"},
		{"subagent-running", SubagentRunning, "Running the research agent"},
		{"subagent-details", SubagentDetails, "Ran the research agent"},
		{"sources-demo", SourcesDemo, "Used 3 sources"},
		{"suggestion-demo", SuggestionDemo, "Add a dark mode toggle"},
		{"confirmation-demo", ConfirmationDemo, "Send message"},
		{"context-demo", ContextDemo, "8% context"},
		{"checkpoint-demo", CheckpointDemo, "Button renamed"},
		{"file-tree-demo", FileTreeDemo, "login-form.tsx"},
		{"inline-citation-demo", InlineCitationDemo, "nextjs.org"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tt := harness(tc.demo, 640, 640)
			if !tt.HasText(tc.text) {
				t.Fatalf("missing %q", tc.text)
			}
		})
	}
}

func TestDocumentPreviewBounds(t *testing.T) {
	tests := []struct {
		name   string
		demo   func()
		height float32
		text   string
	}{
		{"tool-demo", ToolDemo, 460, "Replay"},
		{"tool-states", ToolStates, 300, "Running pnpm test"},
		{"tool-sheet", ToolSheet, 460, "Send message"},
		{"tool-approval", ToolApproval, 460, "Send message"},
		{"message-pattern", MessagePattern, 460, "Retry"},
		{"model-selector-demo", ModelSelectorDemo, 260, "Effort"},
		{"prompt-input-demo", PromptInputDemo, 320, "Attach files"},
		{"chat-demo", ChatDemo, 800, "What should we build?"},
		{"reasoning-demo", ReasoningDemo, 520, "Replay"},
		{"reasoning-duration", ReasoningDuration, 240, "12s"},
		{"chain-of-thought-demo", ChainOfThoughtDemo, 460, "Replay"},
		{"plan-demo", PlanDemo, 460, "Replay"},
		{"plan-description", PlanDescription, 300, "Add a toggle to the settings page"},
		{"queue-demo", QueueDemo, 480, "Replay"},
		{"queue-descriptions", QueueDescriptions, 320, "Update the registry snapshots"},
		{"task-demo", TaskDemo, 420, "Replay"},
		{"terminal-demo", TerminalDemo, 680, "Replay"},
		{"terminal-error", TerminalError, 400, "pnpm lint exited with code 1"},
		{"stack-trace-demo", StackTraceDemo, 560, "Replay"},
		{"stack-trace-frames", StackTraceFrames, 460, "4 framework frames"},
		{"test-results-demo", TestResultsDemo, 620, "retries a declined card"},
		{"test-results-suites", TestResultsSuites, 560, "Skipped deletes a user"},
		{"subagent-demo", SubagentDemo, 560, "Replay"},
		{"subagent-running", SubagentRunning, 220, "Running sed -n 13,15p scripts/optimize-images.ts"},
		{"subagent-details", SubagentDetails, 460, "anthropic/claude-sonnet-4.5"},
		{"sources-demo", SourcesDemo, 420, "Used 3 sources"},
		{"suggestion-demo", SuggestionDemo, 400, "Add a dark mode toggle"},
		{"confirmation-demo", ConfirmationDemo, 460, "Send message"},
		{"context-demo", ContextDemo, 300, "8% context"},
		{"checkpoint-demo", CheckpointDemo, 340, "Updated the Button page to say Action."},
		{"file-tree-demo", FileTreeDemo, 300, "login-form.tsx"},
		{"inline-citation-demo", InlineCitationDemo, 480, "developer.mozilla.org"},
	}
	for _, width := range []float32{320, 638} {
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
						s.Padding(20), s.Background(theme.TokensOf().Background),
					).Children(tc.demo)
				}, width, tc.height)
				b, ok := tt.Find(tc.text)
				if !ok || b.X < 0 || b.Y < 0 || b.X+b.W > width || b.Y+b.H > tc.height {
					t.Fatalf("%q outside %vx%v preview: %+v, found %v", tc.text, width, tc.height, b, ok)
				}
			})
		}
	}
}

func TestReasoningReplay(t *testing.T) {
	tt := harness(ReasoningDemo, 640, 460)
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Thinking") {
		t.Fatal("running title missing")
	}
	tt.Advance(time.Second)
	if !tt.HasText("Thought for 5s") || !tt.HasText("Image optimization is the bottleneck.") {
		t.Fatal("settled reply missing")
	}
}

func TestToolReplay(t *testing.T) {
	tt := harness(ToolDemo, 640, 460)
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Running node --version") {
		t.Fatal("first running step missing")
	}
	tt.Advance(time.Second)
	if !tt.HasText("Running npm --version") {
		t.Fatal("second running step missing")
	}
	tt.Advance(time.Second)
	if !tt.HasText("Running pnpm --version") {
		t.Fatal("third running step missing")
	}
	tt.Advance(time.Second)
	if !tt.HasText("Failed to run pnpm --version") || !tt.HasText("command not found: pnpm") {
		t.Fatal("settled error missing")
	}
	if !tt.HasText("Node 24 and npm 11 are installed. pnpm is not.") {
		t.Fatal("reply missing")
	}
}

func TestToolSheet(t *testing.T) {
	tt := harness(ToolSheet, 640, 460)
	if err := tt.Click("Send message"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Reading go.mod") {
		t.Fatal("running line missing")
	}
	tt.Advance(time.Second)
	if err := tt.Click("Read go.mod"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("module acme-chat") || !tt.HasText("8 lines") {
		t.Fatal("sheet content missing")
	}
}

func TestToolApproval(t *testing.T) {
	tt := harness(ToolApproval, 640, 460)
	if err := tt.Click("Send message"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Thinking") {
		t.Fatal("thinking row missing")
	}
	tt.Advance(time.Second)
	if !tt.HasText("Run rm -rf dist?") {
		t.Fatal("approval prompt missing")
	}
	if err := tt.Click("Approve"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Ran rm -rf dist") || !tt.HasText("Removed the dist folder.") {
		t.Fatal("approved result missing")
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Ran rm -rf dist") {
		t.Fatal("reset did not clear the conversation")
	}
}

func TestMessageActions(t *testing.T) {
	tt := harness(MessagePattern, 640, 460)
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got == "" {
		t.Fatal("copy did not reach the clipboard")
	}
	if !tt.HasText("Copied") {
		t.Fatal("copy did not swap to its pressed state")
	}
	tt.Advance(3 * time.Second)
	if !tt.HasText("Copy") {
		t.Fatal("copy did not restore after the timer")
	}
}

func TestModelSelectorMenus(t *testing.T) {
	tt := harness(ModelSelectorDemo, 640, 360)
	if err := tt.Click("Model: GPT-5"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Claude Sonnet 4.5"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Model: Claude Sonnet 4.5"); !ok {
		t.Fatal("model trigger did not update")
	}
	if err := tt.Click("Effort: Medium"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("High"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Effort: High"); !ok {
		t.Fatal("effort trigger did not update")
	}
}

func TestPromptInputAttachAndSend(t *testing.T) {
	tt := harness(PromptInputDemo, 640, 420)
	if err := tt.Click("Attach files"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("design-system.png") {
		t.Fatal("attachment chip missing")
	}
	if err := tt.Click("Remove"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("design-system.png") {
		t.Fatal("attachment was not removed")
	}
	if err := tt.Click("Attach files"); err != nil {
		t.Fatal(err)
	}
	// Typing activates the send button and sends on Enter.
	field, ok := tt.AccessByRole(ui.RoleTextField, "Prompt")
	if !ok {
		t.Fatalf("prompt field missing: %+v", field)
	}
	tt.Click("Prompt")
	tt.Type("Hello")
	if err := tt.Click("Send"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("design-system.png") {
		t.Fatal("send did not clear the attachments")
	}
}

func TestChatSendAndReset(t *testing.T) {
	tt := harness(ChatDemo, 640, 640)
	if !tt.HasText("What should we build?") {
		t.Fatal("empty state missing")
	}
	if err := tt.Click("Send"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Add a dark mode toggle to the settings page.") || !tt.HasText("Thinking") {
		t.Fatal("scripted turn did not start")
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("Ran rg -l ThemeProvider app") || !tt.HasText("next-themes is already set up") {
		t.Fatal("scripted reply missing")
	}
	if err := tt.Click("Reset conversation"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("What should we build?") {
		t.Fatal("reset did not restore the empty state")
	}
}

// The transcript scrolls inside the card: the composer stays pinned to the
// bottom as turns arrive, old turns scroll out above, and the scroller's
// jump-to-end button brings them back.
func TestChatScrollsWithMessageScroller(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(ChatDemo)
	}, 638, 800)
	send, ok := tt.Find("Send")
	if !ok {
		t.Fatal("send button missing")
	}
	for i := range chatScript {
		if err := tt.Click("Send"); err != nil {
			t.Fatalf("send %d: %v", i, err)
		}
		tt.Advance(3 * time.Second)
		if got, ok := tt.Find("Send"); !ok || got.Y != send.Y {
			t.Fatalf("turn %d: composer moved from %v to %v (found %v)", i, send.Y, got.Y, ok)
		}
	}
	first, ok := tt.Find(chatScript[0].user)
	if !ok || first.Y+first.H > 0 {
		t.Fatalf("first turn was not scrolled out: %+v", first)
	}
	last, ok := tt.Find(chatScript[len(chatScript)-1].user)
	if !ok || last.Y <= 0 || last.Y+last.H >= send.Y {
		t.Fatalf("last turn is not in view: %+v", last)
	}

	tt.Scroll(ui.Point{X: 300, Y: 400}, 0, -4000)
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.Find("Scroll to end"); !ok {
		t.Fatal("jump-to-end button missing after scrolling away from the foot")
	}
	if err := tt.Click("Scroll to end"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	if _, ok := tt.Find("Scroll to end"); ok {
		t.Fatal("jump-to-end button stayed at the foot")
	}
	if got, ok := tt.Find(chatScript[len(chatScript)-1].user); !ok || got.Y <= 0 || got.Y+got.H >= send.Y {
		t.Fatalf("jump did not bring the last turn back: %+v", got)
	}
}

func TestChainOfThoughtReplay(t *testing.T) {
	tt := harness(ChainOfThoughtDemo, 640, 460)
	if tt.HasText("Reading the build log for dpl_8Kx2") {
		t.Fatal("steps show while the summary is folded")
	}
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Researching") || !tt.HasText("Reading the build log for dpl_8Kx2") {
		t.Fatal("running step missing")
	}
	tt.Advance(time.Second)
	if !tt.HasText("Read the build log for dpl_8Kx2") || !tt.HasText("Searching the web for next.js image cache key") {
		t.Fatal("second step did not start")
	}
	if !tt.HasText("install    41s") {
		t.Fatal("build log detail missing")
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("Researched in 3 steps") || !tt.HasText(cotReply) {
		t.Fatal("settled summary missing")
	}
	if tt.HasText("Searched the code for cacheKey") {
		t.Fatal("steps stayed open after the run")
	}
	if err := tt.Click("Researched in 3 steps"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Searched the code for cacheKey") {
		t.Fatal("settled steps did not open")
	}
	if err := tt.Click("Searched the code for cacheKey"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("next.config.ts") {
		t.Fatal("code search results did not open")
	}
}

func TestPlanReplay(t *testing.T) {
	tt := harness(PlanDemo, 640, 460)
	if !tt.HasText("4 of 4 done") {
		t.Fatal("settled plan should count every step")
	}
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("0 of 4 done") || !tt.HasText("Install @base-ui/react") {
		t.Fatal("replay did not restart the plan")
	}
	tt.Advance(1500 * time.Millisecond)
	if !tt.HasText("2 of 4 done") {
		t.Fatal("plan did not advance")
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("4 of 4 done") || !tt.HasText(planReply) {
		t.Fatal("plan did not settle")
	}
}

func TestQueueReplay(t *testing.T) {
	tt := harness(QueueDemo, 640, 480)
	if !tt.HasText("4 completed") {
		t.Fatal("settled queue should list every completed todo")
	}
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("4 to do") || tt.HasText("completed") {
		t.Fatal("queue did not restart with every todo to do")
	}
	tt.Advance(1700 * time.Millisecond)
	if !tt.HasText("2 to do") || !tt.HasText("2 completed") {
		t.Fatal("queue did not move a todo to completed")
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("4 completed") || !tt.HasText(queueReply) {
		t.Fatal("queue did not settle")
	}
}

func TestTaskReplay(t *testing.T) {
	tt := harness(TaskDemo, 640, 420)
	if !tt.HasText("Found the project files") || !tt.HasText("Updated the page metadata") {
		t.Fatal("settled tasks missing")
	}
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Finding the project files") || !tt.HasText("Searching for generateMetadata") {
		t.Fatal("running task missing")
	}
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("Searched for generateMetadata") || !tt.HasText("Reading app/layout.tsx") {
		t.Fatal("task did not advance")
	}
	tt.Advance(4 * time.Second)
	if !tt.HasText("Found the project files") || !tt.HasText("Updated the page metadata") || !tt.HasText(taskReply) {
		t.Fatal("tasks did not settle")
	}
}

func TestTerminalReplay(t *testing.T) {
	tt := harness(TerminalDemo, 640, 680)
	if !tt.HasText("Ran pnpm lint") || !tt.HasText("Ran pnpm build") {
		t.Fatal("settled terminal missing")
	}
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Running pnpm lint") {
		t.Fatal("first command did not start")
	}
	tt.Advance(900 * time.Millisecond)
	if !tt.HasText("Ran pnpm lint") || !tt.HasText("Running pnpm test") {
		t.Fatal("second command did not start")
	}
	tt.Advance(5 * time.Second)
	if !tt.HasText("Ran pnpm build") || !tt.HasText(terminalReply) {
		t.Fatal("terminal did not settle")
	}
}

func TestStackTraceReplay(t *testing.T) {
	tt := harness(StackTraceDemo, 640, 560)
	if !tt.HasText("Failed: TypeError: Cannot read properties of undefined (reading 'email')") {
		t.Fatal("settled stack missing")
	}
	if !tt.HasText("seedUsers in prisma/seed.ts:27") {
		t.Fatal("app frame missing")
	}
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Running pnpm prisma migrate reset --skip-seed") {
		t.Fatal("first command did not start")
	}
	tt.Advance(time.Second)
	if !tt.HasText("Running pnpm prisma db seed") || tt.HasText("seedUsers in prisma/seed.ts:27") {
		t.Fatal("second command did not start cleanly")
	}
	tt.Advance(time.Second)
	if !tt.HasText("Failed: TypeError") || !tt.HasText("seedUsers in prisma/seed.ts:27") {
		t.Fatal("stack did not settle")
	}
	if err := tt.Click("4 framework frames"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("at Module._compile (node:internal/modules/cjs/loader:1554:14)") {
		t.Fatal("framework frames did not open")
	}
	if err := tt.Click("seedUsers in prisma/seed.ts:27"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "prisma/seed.ts:27" {
		t.Fatalf("frame link copied %q", got)
	}
}

func TestTestResultsReplay(t *testing.T) {
	tt := harness(TestResultsDemo, 640, 620)
	if !tt.HasText("Ran 5 tests, 1 failed") {
		t.Fatal("settled summary missing")
	}
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Running pnpm test checkout") {
		t.Fatal("test run did not start")
	}
	tt.Advance(time.Second)
	if !tt.HasText("Ran 5 tests, 1 failed") || !tt.HasText("payment.test.ts, 2 tests, 1 failed") {
		t.Fatal("test results did not settle")
	}
	if !tt.HasText("Expected 2 charge attempts, received 1") {
		t.Fatal("failed test error hidden")
	}
}

func TestTestResultsSuites(t *testing.T) {
	tt := harness(TestResultsSuites, 640, 560)
	if !tt.HasText("Skipped deletes a user") {
		t.Fatal("skipped test missing")
	}
	if tt.HasText("Exceeded timeout of 5000 ms") {
		t.Fatal("failed test error open by default in the suites example")
	}
	if err := tt.Click("times out a slow query"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Exceeded timeout of 5000 ms") {
		t.Fatal("failed test error did not open")
	}
}

func TestSubagentReplay(t *testing.T) {
	tt := harness(SubagentDemo, 640, 560)
	if !tt.HasText("Ran the research subagent") || !tt.HasText(subagentReport) {
		t.Fatal("settled subagent missing")
	}
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Running the research subagent") {
		t.Fatal("subagent did not start")
	}
	tt.Advance(900 * time.Millisecond)
	if !tt.HasText("Running grep -rn cacheKey scripts") {
		t.Fatal("first tool call did not start")
	}
	tt.Advance(3 * time.Second)
	if !tt.HasText("Ran the research subagent") || !tt.HasText(subagentReport) || !tt.HasText(subagentReply) {
		t.Fatal("subagent did not settle")
	}
}

// The running line keeps its shimmer moving while lines stream into the open
// panel, instead of restarting on every line and never sweeping into the title.
func TestTerminalRunningShimmerContinues(t *testing.T) {
	tt := harness(TerminalDemo, 638, 680)
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(1100 * time.Millisecond)
	title, ok := tt.Find("Running pnpm test")
	if !ok {
		t.Fatal("running line missing")
	}
	before := cropPix(tt.Image(), title)
	tt.Advance(600 * time.Millisecond)
	after := cropPix(tt.Image(), title)
	if len(before) == 0 || len(after) == 0 {
		t.Fatal("empty title crop")
	}
	if bytes.Equal(before, after) {
		t.Fatal("shimmer restarted while the command kept running")
	}
}

func cropPix(img *image.RGBA, r ui.Rect) []byte {
	x0, y0 := max(0, int(r.X)), max(0, int(r.Y))
	x1, y1 := min(img.Rect.Dx(), int(r.X+r.W)), min(img.Rect.Dy(), int(r.Y+r.H))
	var out []byte
	for y := y0; y < y1; y++ {
		out = append(out, img.Pix[y*img.Stride+x0*4:y*img.Stride+x1*4]...)
	}
	return out
}

func TestSourcesReplay(t *testing.T) {
	tt := harness(SourcesDemo, 640, 460)
	if !tt.HasText(sourcesAnswer) || !tt.HasText("Used 3 sources") {
		t.Fatal("settled answer missing")
	}
	if err := tt.Click("Replay"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText(sourcesAnswer) || tt.HasText("Used 3 sources") {
		t.Fatal("answer shows while it streams")
	}
	tt.Advance(600 * time.Millisecond)
	if !tt.HasText(sourcesAnswer) || tt.HasText("Used 3 sources") {
		t.Fatal("text did not stream before the sources")
	}
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("Used 3 sources") || !tt.HasText("pnpm create | pnpm.io") {
		t.Fatal("sources did not settle")
	}
}

func TestSuggestionPick(t *testing.T) {
	tt := harness(SuggestionDemo, 640, 460)
	if err := tt.Click("Fix the failing build"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Fix the failing build") || !tt.HasText(suggestionReplies["Fix the failing build"]) {
		t.Fatal("scripted reply missing")
	}
	if err := tt.Click("Prompt"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Explain this repo")
	if err := tt.Click("Send"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(suggestionFallback) {
		t.Fatal("fallback reply missing")
	}
}

func TestSuggestionRowScrollsSideways(t *testing.T) {
	tt := harness(SuggestionDemo, 638, 400)
	first, ok := tt.Find("Add a dark mode toggle")
	if !ok {
		t.Fatal("first suggestion missing")
	}
	last, ok := tt.Find("Find unused dependencies")
	if !ok || last.X+last.W <= 638 {
		t.Fatalf("last suggestion should start out of view: %+v", last)
	}
	tt.Scroll(ui.Point{X: 319, Y: first.Y + first.H/2}, 4000, 0)
	tt.Advance(300 * time.Millisecond)
	moved, ok := tt.Find("Add a dark mode toggle")
	if !ok || moved.X >= first.X {
		t.Fatalf("row did not scroll sideways: %+v -> %+v", first, moved)
	}
	if end, ok := tt.Find("Find unused dependencies"); !ok || end.X+end.W > 638 {
		t.Fatalf("last suggestion stayed out of view: %+v", end)
	}
}

func TestConfirmationDeny(t *testing.T) {
	tt := harness(ConfirmationDemo, 640, 460)
	if err := tt.Click("Send message"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Thinking") {
		t.Fatal("thinking row missing")
	}
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("Run rm -rf dist?") {
		t.Fatal("approval prompt missing")
	}
	if err := tt.Click("Deny"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Denied rm -rf dist") {
		t.Fatal("denied line missing")
	}
	tt.Advance(1200 * time.Millisecond)
	if !tt.HasText("Okay, I left the dist folder in place.") {
		t.Fatal("denied reply missing")
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Denied rm -rf dist") {
		t.Fatal("reset did not clear the conversation")
	}
}

func TestContextHover(t *testing.T) {
	tt := harness(ContextDemo, 640, 300)
	if !tt.HasText("8% context") {
		t.Fatal("context trigger missing")
	}
	if err := tt.Hover("8% context"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("10.7k / 128k") || !tt.HasText("8.4k") || !tt.HasText("1.3k") || !tt.HasText("980") {
		t.Fatal("context card missing")
	}
}

func TestCheckpointRestore(t *testing.T) {
	tt := harness(CheckpointDemo, 640, 460)
	if !tt.HasText("Updated the Button page to say Action.") {
		t.Fatal("later turn missing")
	}
	if err := tt.Click("Restore to Button renamed"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Updated the Button page to say Action.") || !tt.HasText("Button renamed") {
		t.Fatal("restore did not cut the transcript")
	}
	if err := tt.Click("Continue"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Updated the Button page to say Action.") {
		t.Fatal("continue did not replay the turn")
	}
	if _, ok := tt.Find("Continue"); ok {
		t.Fatal("continue button stayed after the transcript ended")
	}
}

func TestFileTreeCollapse(t *testing.T) {
	tt := harness(FileTreeDemo, 640, 360)
	if !tt.HasText("login-form.tsx") {
		t.Fatal("folders are not open by default")
	}
	if err := tt.Click("components"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("login-form.tsx") || !tt.HasText("page.tsx") {
		t.Fatal("components folder did not collapse on its own")
	}
	if err := tt.Click("components"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("login-form.tsx") {
		t.Fatal("components folder did not reopen")
	}
	if err := tt.Click("ui"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("button.tsx") || !tt.HasText("login-form.tsx") {
		t.Fatal("ui folder did not collapse on its own")
	}
}

func TestInlineCitationHover(t *testing.T) {
	tt := harness(InlineCitationDemo, 640, 460)
	if tt.HasText("Linking and Navigating") {
		t.Fatal("citation card shows before the pointer rests on the pill")
	}
	if err := tt.Hover("nextjs.org"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("Linking and Navigating") || !tt.HasText("How the App Router streams a route to the browser.") {
		t.Fatal("citation card missing")
	}
}
