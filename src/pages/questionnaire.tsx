import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Button } from "@/components/ui/button"
import demoSrc from "@catalog/questionnaire/demos.go?raw"

const examples = [
  { id: "multiple", title: "Multiple Selection", description: "Select more than one answer for a question.", heading: "What context should the agent inspect?", choices: ["Relevant source files", "Existing tests", "Architecture documentation", "Recent commit history"], height: 420 },
  { id: "freeform", title: "Freeform Answer", description: "Combine fixed choices with a freeform answer.", heading: "How should the agent approach this refactor?", choices: ["Make the smallest safe change", "Refactor one module at a time", "Replace the implementation completely"], height: 420 },
  { id: "skip", title: "Explicit Skip", description: "Allow an optional question to be intentionally skipped.", heading: "What kind of change is this?", choices: ["New feature", "Bug fix", "Refactor"], height: 520 },
  { id: "shortcuts", title: "Shortcuts", description: "Use keyboard shortcuts to select an answer.", heading: "What should the agent do next?", choices: ["Inspect the implementation", "Run the relevant tests", "Prepare the patch"], height: 480 },
  { id: "validation", title: "Custom Validation", description: "Validate answers and return to the question that needs attention.", heading: "How much detail should the answer include?", choices: ["Concise summary", "Complete answer"], height: 520 },
  { id: "controlled", title: "Controlled", description: "Control the active question from the host state.", heading: "What may the agent change?", choices: ["Only the target component", "Component and related tests", "The complete feature area"], height: 520 },
  { id: "resume", title: "Resume", description: "Restore a saved question and answers, and reset changes to the saved state.", heading: "What kind of migration is this?", choices: ["Incremental migration", "Single cutover"], height: 520 },
  { id: "conditional", title: "Conditional Items", description: "Include questions according to earlier answers.", heading: "Where should the agent run?", choices: ["Local workspace", "Cloud workspace"], height: 520 },
  { id: "navigation-state", title: "Navigation State", description: "Use the current answer state to control navigation.", heading: "What may the agent modify?", choices: ["Project files", "Project files and tests", "Files, tests, and configuration"], height: 480 },
  { id: "progress", title: "Custom Progress", description: "Display a custom progress indicator.", heading: "How large is the change?", choices: ["Small", "Medium", "Large"], height: 520 },
  { id: "animated", title: "Animated Items", description: "Animate the active question while keeping navigation in place.", heading: "What should the agent do?", choices: ["Implement the requested change", "Debug the current behavior", "Review the implementation"], height: 520 },
  { id: "card", title: "Card", description: "Compose a questionnaire inside a card.", heading: "What should the agent work on?", choices: ["Fix the failing tests", "Refactor the data layer", "Update the integration guide"], height: 560 },
  { id: "dialog", title: "Dialog", description: "Compose a questionnaire inside a dialog; the host controls dismissal.", heading: "", choices: [], height: 560 },
]

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["server-rendering", "Server Rendering"],
  ...examples.map(({ id, title }): TocItem => [id, title]),
  ["accessibility", "Accessibility"],
  ["unstyled", "Unstyled"],
  ["api-reference", "API Reference"],
]

function QuestionPreview({ heading, choices }: { heading: string; choices: string[] }) {
  return (
    <div className="flex w-full max-w-md flex-col gap-4 text-sm">
      <div>
        <p className="font-medium">{heading}</p>
        <p className="text-muted-foreground">Choose an answer to continue.</p>
      </div>
      <div className="flex flex-col gap-2">
        {choices.map((choice) => <div key={choice} className="rounded-lg border px-3 py-2">{choice}</div>)}
      </div>
    </div>
  )
}

export function QuestionnairePage() {
  return (
    <DocsPage
      title="Questionnaire"
      description="A multi-step questionnaire with single-choice, multiple-choice, freeform, and skippable questions."
      toc={toc}
      prev={{ title: "Progress", to: "/docs/components/progress" }}
      next={{ title: "Radio Group", to: "/docs/components/radio-group" }}
    >
      <Example id="demo" demo="questionnaire/demo" source={demoSrc} height={560}
        preview={<QuestionPreview heading="What should the agent build next?" choices={["Tool call timeline", "Approval checkpoints", "Sub-agent handoffs"]} />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"

var state components.QuestionnaireState

questions := []components.QuestionnaireQuestion{
    {Title: "What should we prototype next?", Choices: []string{
        "Delegation", "Question prompts", "Both together",
    }},
    {Title: "How much detail should it include?", Choices: []string{
        "Focused", "Complete flow",
    }},
}
if _, submitted := components.Questionnaire(c, questions, &state); submitted {
    // Use state.Answers.
}`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>The questionnaire renders the current question and actions; the host owns persistence and dismissal.</p>
      <CodeBlock lang="text" code={`Questionnaire
├── Progress
├── Current question
│   ├── Title and description
│   └── Choices and optional input
└── Actions`} />

      <DocHeading id="server-rendering">Server Rendering</DocHeading>
      <p>MyGo renders the questionnaire in its application window; React server rendering does not apply.</p>

      {examples.map(({ id, title, description, heading, choices, height }) => (
        <section key={id}>
          <DocHeading id={id}>{title}</DocHeading>
          <p>{description}</p>
          <Example id={`${id}-example`} demo={`questionnaire/${id}`} source={demoSrc} height={height}
            preview={id === "dialog" ? <Button variant="outline">Open clarification</Button> : <QuestionPreview heading={heading} choices={choices} />} />
        </section>
      ))}

      <DocHeading id="accessibility">Accessibility</DocHeading>
      <p>Provide clear question text and accessible labels for any freeform input.</p>

      <DocHeading id="unstyled">Unstyled</DocHeading>
      <p>Use MyGo primitives to build a custom presentation when the styled questionnaire does not fit your application.</p>

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Questionnaire</h3>
      <ApiTable rows={[
        ["questions", "[]QuestionnaireQuestion", "—"],
        ["state", "*QuestionnaireState", "—"],
      ]} />
      <p>Use <code>QuestionnaireWithProps</code> to configure presentation and navigation.</p>
      <h3>QuestionnaireQuestion</h3>
      <ApiTable rows={[
        ["Title", "string", '""'],
        ["Description", "string", '""'],
        ["Choices", "[]string", "nil"],
        ["ChoiceDescriptions", "[]string", "nil"],
        ["Multi", "bool", "false"],
        ["Required", "bool", "false"],
        ["Disabled", "bool", "false"],
        ["InputLabel", "string", '""'],
        ["Placeholder", "string", '""'],
      ]} />
      <h3>QuestionnaireState</h3>
      <ApiTable rows={[
        ["Index", "int", "0"],
        ["Answers", "[][]int", "nil"],
        ["Text", "[]string", "nil"],
        ["Errors", "[]string", "nil"],
        ["Skipped", "[]bool", "nil"],
      ]} />
      <h3>QuestionnaireProps</h3>
      <ApiTable rows={[
        ["Shortcuts", 'string ("letters" | "numbers")', '""'],
        ["HideSkip", "bool", "false"],
        ["HideProgress", "bool", "false"],
        ["DisableNextWhenUnanswered", "bool", "false"],
        ["SubmitLabel", "string", '""'],
        ["HideFirstPrevious", "bool", "false"],
        ["AnimateItems", "bool", "false"],
        ["Progress", "func(*ui.Context, int, int)", "nil"],
        ["Actions", "func(*ui.Context, func())", "nil"],
      ]} />
    </DocsPage>
  )
}
