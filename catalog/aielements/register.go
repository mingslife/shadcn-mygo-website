package aielements

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("ai-elements/tool-demo", ToolDemo)
	registry.Add("ai-elements/tool-states", ToolStates)
	registry.Add("ai-elements/tool-sheet", ToolSheet)
	registry.Add("ai-elements/tool-approval", ToolApproval)
	registry.Add("ai-elements/message-pattern", MessagePattern)
	registry.Add("ai-elements/model-selector-demo", ModelSelectorDemo)
	registry.Add("ai-elements/prompt-input-demo", PromptInputDemo)
	registry.Add("ai-elements/chat-demo", ChatDemo)
	registry.Add("ai-elements/reasoning-demo", ReasoningDemo)
	registry.Add("ai-elements/reasoning-duration", ReasoningDuration)

	registry.Add("ai-elements/chain-of-thought-demo", ChainOfThoughtDemo)
	registry.Add("ai-elements/plan-demo", PlanDemo)
	registry.Add("ai-elements/plan-description", PlanDescription)
	registry.Add("ai-elements/queue-demo", QueueDemo)
	registry.Add("ai-elements/queue-descriptions", QueueDescriptions)
	registry.Add("ai-elements/task-demo", TaskDemo)
	registry.Add("ai-elements/terminal-demo", TerminalDemo)
	registry.Add("ai-elements/terminal-error", TerminalError)
	registry.Add("ai-elements/stack-trace-demo", StackTraceDemo)
	registry.Add("ai-elements/stack-trace-frames", StackTraceFrames)
	registry.Add("ai-elements/test-results-demo", TestResultsDemo)
	registry.Add("ai-elements/test-results-suites", TestResultsSuites)
	registry.Add("ai-elements/subagent-demo", SubagentDemo)
	registry.Add("ai-elements/subagent-running", SubagentRunning)
	registry.Add("ai-elements/subagent-details", SubagentDetails)

	registry.Add("ai-elements/sources-demo", SourcesDemo)
	registry.Add("ai-elements/suggestion-demo", SuggestionDemo)
	registry.Add("ai-elements/confirmation-demo", ConfirmationDemo)
	registry.Add("ai-elements/context-demo", ContextDemo)
	registry.Add("ai-elements/checkpoint-demo", CheckpointDemo)
	registry.Add("ai-elements/file-tree-demo", FileTreeDemo)
	registry.Add("ai-elements/inline-citation-demo", InlineCitationDemo)
}
