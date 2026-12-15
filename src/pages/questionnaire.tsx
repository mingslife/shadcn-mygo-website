import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/questionnaire/demos.go?raw"

export function QuestionnairePage() {
  return (
    <ComponentPage
      title="Questionnaire"
      description="A wizard of questions with single- or multi-choice answers, a progress line and previous / skip / next actions."
      hero={{
        id: "demo",
        demo: "questionnaire/demo",
        source: demoSrc,
        height: 520,
        preview: (
          <div className="flex w-96 flex-col gap-4 text-sm">
            <p className="text-xs font-medium text-muted-foreground">Question 1 of 3</p>
            <div>
              <p className="text-lg font-semibold">What brings you here?</p>
              <p className="text-muted-foreground">Pick the closest match.</p>
            </div>
            <div className="flex flex-col gap-2">
              <p className="flex items-center gap-2.5 rounded-lg border px-3 py-2.5"><span className="size-4 rounded-full border" />Building a product</p>
              <p className="flex items-center gap-2.5 rounded-lg border border-ring px-3 py-2.5"><span className="flex size-4 items-center justify-center rounded-full bg-primary"><span className="size-1.5 rounded-full bg-primary-foreground" /></span>Learning MyGo</p>
            </div>
            <div className="flex gap-2">
              <span className="rounded-md border px-3 py-1.5 text-muted-foreground">Previous</span>
              <span className="flex-1" />
              <span className="rounded-md border px-3 py-1.5">Skip</span>
              <span className="rounded-md bg-primary px-3 py-1.5 text-primary-foreground">Next</span>
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var state components.QuestionnaireState // Index + Answers, the caller's
if _, submitted := components.Questionnaire(c, questions, &state); submitted {
    // record state.Answers
}`}
      api={[
        {
          name: "Questionnaire",
          description: (
            <>
              The current question: progress line, title, description, the choices and the actions.
              Previous steps back, Skip advances unanswered, Next advances and becomes Submit on
              the last question, reporting through the second result.
            </>
          ),
          rows: [
            ["qs", "[]Question", "—"],
            ["s", "*State", "—"],
          ],
        },
        {
          name: "Question, State",
          description: (
            <>
              A step: title, description and choices; Multi keeps several answers, otherwise one, as
              a radio. State holds the index and the chosen indexes per question.
            </>
          ),
          rows: [
            ["Question.Title", "string", "—"],
            ["Question.Description", "string", '""'],
            ["Question.Choices", "[]string", "—"],
            ["Question.Multi", "bool", "false"],
            ["State.Index", "int", "0"],
            ["State.Answers", "[][]int", "nil"],
          ],
        },
      ]}
      prev={{ title: "Progress", to: "/docs/components/progress" }}
      next={{ title: "Radio Group", to: "/docs/components/radio-group" }}
    />
  )
}
