import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import taskSrc from "@catalog/aielements/task.go?raw"

const toc: TocItem[] = [
  ["task-or-plan", "Task or Plan"],
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["status", "Status"],
  ["api-reference", "API Reference"],
]

export function AITaskPage() {
  return (
    <DocsPage
      title="Task"
      description="Displays the steps the agent takes, as it takes them."
      toc={toc}
      prev={{ title: "Suggestion", to: "/docs/ai-elements/suggestion" }}
      next={{ title: "Terminal", to: "/docs/ai-elements/terminal" }}
    >
      <Example
        id="demo"
        demo="ai-elements/task-demo"
        source={taskSrc}
        height={420}
      />
      <p>
        Task is a piece of work the agent is doing, such as finding the project files or updating a page. Each step,
        like a search, a read or an edit, appears under the task when the agent takes it.
      </p>
      <p>
        Task is built with <a href="/docs/components/trace">Trace</a> with a <code>TraceCollapsible</code> for each
        task.
      </p>

      <DocHeading id="task-or-plan">Task or Plan</DocHeading>
      <p>
        Both are a list of steps under a collapsible line. The difference is when the steps are known.
      </p>
      <p>
        Use <a href="/docs/ai-elements/plan">Plan</a> when the agent decides the steps before it starts. Use Task when
        the steps come from the work itself, and the agent only knows the next one once it has taken the last.
      </p>
      <div className="not-typeset overflow-x-auto" data-not-typeset>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b text-left">
              <th className="py-2 pe-4 font-medium" />
              <th className="py-2 pe-4 font-medium">Plan</th>
              <th className="py-2 font-medium">Task</th>
            </tr>
          </thead>
          <tbody>
            <tr className="border-b">
              <td className="py-2 pe-4">Steps</td>
              <td className="py-2 pe-4 text-muted-foreground">Every step, from the start</td>
              <td className="py-2 text-muted-foreground">Each step, once the agent takes it</td>
            </tr>
            <tr className="border-b">
              <td className="py-2 pe-4">Pending steps</td>
              <td className="py-2 pe-4 text-muted-foreground">Yes, waiting their turn</td>
              <td className="py-2 text-muted-foreground">None</td>
            </tr>
            <tr className="border-b">
              <td className="py-2 pe-4">Title</td>
              <td className="py-2 pe-4 text-muted-foreground">The goal, with progress: "2 of 4 done"</td>
              <td className="py-2 text-muted-foreground">What the agent is doing, then what it did</td>
            </tr>
            <tr>
              <td className="py-2 pe-4">Per reply</td>
              <td className="py-2 pe-4 text-muted-foreground">One plan</td>
              <td className="py-2 text-muted-foreground">One or more tasks, each closing when it is done</td>
            </tr>
          </tbody>
        </table>
      </div>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Task is built with the <a href="/docs/components/trace">Trace</a> component.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`open := ui.NewSignal(true)

components.Trace(func() {
    components.TraceCollapsible(open, circleCheck, "Found the project files", "", components.TraceDone, func() {
        components.Trace(func() {
            components.TraceLine(searchIcon, "Searched for app/page.tsx", "", components.TraceDone)
            components.TraceLine(fileTextIcon, "Read app/page.tsx", "", components.TraceDone)
        })
    })
})`}
      />

      <DocHeading id="status">Status</DocHeading>
      <p>
        Set the task's status from its steps. Write the title in the present tense while the task runs, and in the
        past tense once it is done.
      </p>
      <div className="not-typeset overflow-x-auto" data-not-typeset>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b text-left">
              <th className="py-2 pe-4 font-medium">Steps</th>
              <th className="py-2 pe-4 font-medium">Status</th>
              <th className="py-2 font-medium">Title</th>
            </tr>
          </thead>
          <tbody>
            <tr className="border-b">
              <td className="py-2 pe-4">A step is still running</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceRunning</td>
              <td className="py-2 text-muted-foreground">Updating the page metadata</td>
            </tr>
            <tr className="border-b">
              <td className="py-2 pe-4">A step failed</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceError</td>
              <td className="py-2 text-muted-foreground">Failed to update the page metadata</td>
            </tr>
            <tr>
              <td className="py-2 pe-4">Every step is done</td>
              <td className="py-2 pe-4 font-mono text-[13px]">TraceDone</td>
              <td className="py-2 text-muted-foreground">Updated the page metadata</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p>
        Put several tasks in one <code>Trace</code>. Keep the running task open, and close each task once it is done.
      </p>

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        See <a href="/docs/components/trace">Trace</a> for the line, collapsible, description and status API.
      </p>
    </DocsPage>
  )
}
