import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/questionnaire/demos.go?raw"

const examples = [
  { id: "multiple", title: "Multiple Selection", description: "Select more than one answer for a question.", height: 420 },
  { id: "freeform", title: "Freeform Answer", description: "Combine fixed choices with a freeform answer.", height: 420 },
  { id: "skip", title: "Explicit Skip", description: "Allow an optional question to be intentionally skipped.", height: 520 },
  { id: "shortcuts", title: "Shortcuts", description: "Use keyboard shortcuts to select an answer.", height: 480 },
  { id: "validation", title: "Custom Validation", description: "Validate answers and return to the question that needs attention.", height: 520 },
  { id: "controlled", title: "Controlled", description: "Control the active question from the host state.", height: 520 },
  { id: "resume", title: "Resume", description: "Restore a saved question and answers, and reset changes to the saved state.", height: 520 },
  { id: "conditional", title: "Conditional Items", description: "Include questions according to earlier answers.", height: 520 },
  { id: "navigation-state", title: "Navigation State", description: "Use the current answer state to control navigation.", height: 480 },
  { id: "progress", title: "Custom Progress", description: "Display a custom progress indicator.", height: 520 },
  { id: "animated", title: "Animated Items", description: "Animate the active question while keeping navigation in place.", height: 520 },
  { id: "card", title: "Card", description: "Compose a questionnaire inside a card.", height: 560 },
  { id: "dialog", title: "Dialog", description: "Compose a questionnaire inside a dialog; the host controls dismissal.", height: 560 },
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

export function QuestionnairePage() {
  return (
    <DocsPage
      title="Questionnaire"
      description="A multi-step questionnaire with single-choice, multiple-choice, freeform, and skippable questions."
      toc={toc}
      prev={{ title: "Progress", to: "/docs/components/progress" }}
      next={{ title: "Radio Group", to: "/docs/components/radio-group" }}
    >
      <Example id="demo" demo="questionnaire/demo" source={demoSrc} height={560} />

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
components.Questionnaire(questions, &state, func() {
    // Use state.Answers.
})`} />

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

      {examples.map(({ id, title, description, height }) => (
        <section key={id}>
          <DocHeading id={id}>{title}</DocHeading>
          <p>{description}</p>
          <Example id={`${id}-example`} demo={`questionnaire/${id}`} source={demoSrc} height={height} />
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
        ["Progress", "func(current, total int)", "nil"],
        ["Actions", "func(actions func())", "nil"],
      ]} />
    </DocsPage>
  )
}
