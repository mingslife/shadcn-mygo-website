import { useState } from "react"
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

function QuestionPreview({ heading, choices, id }: { heading: string; choices: string[]; id: string }) {
  const [selected, setSelected] = useState<string[]>([])
  const [text, setText] = useState("")
  const [step, setStep] = useState(0)
  const [error, setError] = useState("")
  const [message, setMessage] = useState("")
  const [saved, setSaved] = useState<Record<number, { selected: string[]; text: string }>>({})
  const multiple = id === "multiple" || (id === "demo" && step === 1)
  const questions = id === "demo" ? [
    { heading, choices },
    { heading: "What should every progress update include?", choices: ["Progress", "Decisions", "Risks", "Next step"] },
    { heading: "When should work begin?", choices: ["Start now", "Next development cycle", "Add it to the backlog"] },
  ] : [{ heading, choices }]
  const question = questions[step]
  const hasInput = (id === "demo" && step === 0) || id === "freeform"
  const move = (next: number, skip = false) => {
    setSaved((current) => ({ ...current, [step]: skip ? { selected: [], text: "" } : { selected, text } }))
    setStep(next)
    setSelected(saved[next]?.selected ?? [])
    setText(saved[next]?.text ?? "")
    setError("")
  }
  return (
    <div className="flex w-full max-w-md flex-col gap-4 text-sm">
      {id !== "demo" && <p className="text-xs text-muted-foreground">Simplified preview; the full example requires the MyGo preview.</p>}
      {questions.length > 1 && <p className="text-xs text-muted-foreground">Question {step + 1} of {questions.length}</p>}
      <div>
        <p className="text-base font-medium">{question.heading}</p>
        <p className="text-muted-foreground">{multiple ? "Select all that apply." : "Choose an answer to continue."}</p>
      </div>
      <fieldset className="flex flex-col gap-2" aria-label={question.heading}>
        {question.choices.map((choice) => (
          <label key={choice} className="flex cursor-pointer items-center gap-2.5 rounded-lg border px-3 py-2.5">
            <input type={multiple ? "checkbox" : "radio"} name={`questionnaire-${id}`} checked={selected.includes(choice)} onChange={() => {
              setSelected(multiple ? selected.includes(choice) ? selected.filter((item) => item !== choice) : [...selected, choice] : [choice])
              if (!multiple) setText("")
              setError("")
            }} />
            {choice}
          </label>
        ))}
        {hasInput && <input aria-label={id === "freeform" ? "Another refactoring approach" : "Another agent feature"} placeholder={id === "freeform" ? "Describe another approach…" : "Describe another feature…"} value={text} onChange={(event) => { setText(event.target.value); setSelected([]); setError("") }} className="h-8 rounded-lg border bg-transparent px-2.5" />}
      </fieldset>
      {error && <p role="alert" className="text-destructive">{error}</p>}
      <div className="flex items-center gap-2">
        {questions.length > 1 && <Button variant="outline" disabled={step === 0} onClick={() => move(step - 1)}>Previous</Button>}
        <span className="flex-1" />
        {id === "demo" && step === 1 && <Button variant="outline" onClick={() => move(step + 1, true)}>Skip</Button>}
        <Button onClick={() => {
          if (!selected.length && !text.trim() && !(id === "demo" && step === 1)) { setError("Please answer this question."); return }
          if (step < questions.length - 1) move(step + 1)
          else setMessage("Saved")
        }}>{step < questions.length - 1 ? "Next" : id === "demo" ? "Save plan" : "Submit"}</Button>
      </div>
      {message && <p role="status" className="text-muted-foreground">{message}</p>}
    </div>
  )
}

function DialogPreview() {
  const [open, setOpen] = useState(false)
  return open ? (
    <div role="dialog" aria-modal="true" aria-label="Clarification" className="w-full max-w-md rounded-lg border bg-background p-6 shadow-lg">
      <QuestionPreview id="dialog" heading="Which files are in scope?" choices={["Component only", "Complete feature directory", "Any related workspace file"]} />
      <Button variant="outline" className="mt-4" onClick={() => setOpen(false)}>Cancel</Button>
    </div>
  ) : <Button variant="outline" onClick={() => setOpen(true)}>Open clarification</Button>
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
        preview={<QuestionPreview id="demo" heading="What should the agent build next?" choices={["Tool call timeline", "Approval checkpoints", "Sub-agent handoffs"]} />} />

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

      {examples.map(({ id, title, description, heading, choices, height }) => (
        <section key={id}>
          <DocHeading id={id}>{title}</DocHeading>
          <p>{description}</p>
          <Example id={`${id}-example`} demo={`questionnaire/${id}`} source={demoSrc} height={height}
            preview={id === "dialog" ? <DialogPreview /> : <QuestionPreview id={id} heading={heading} choices={choices} />} />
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
