import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/toast/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["types", "Types"],
  ["action", "Action"],
  ["promise", "Promise"],
  ["api-reference", "API Reference"],
]

function PreviewButton({ children }: { children: React.ReactNode }) {
  return <button type="button" className="h-8 rounded-lg border bg-background px-2.5 text-sm font-medium">{children}</button>
}

export function ToastPage() {
  return (
    <DocsPage
      title="Toast"
      description="A succinct message that is displayed temporarily."
      toc={toc}
      prev={{ title: "Textarea", to: "/docs/components/textarea" }}
      next={{ title: "Toggle", to: "/docs/components/toggle" }}
    >
      <Example id="demo" demo="toast/demo" source={demoSrc} height={300}
        preview={<PreviewButton>Show Toast</PreviewButton>}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />
      <p>Add the toast host once to your window&apos;s view:</p>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"

components.ToastHost()`} />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`components.ToastShow("Event created", "Sunday, December 3 at 9:00 AM")`} />
      <p>For more control, use <code>ui.Current().AddToast(ui.Toast{"{…}"})</code>.</p>

      <DocHeading id="types">Types</DocHeading>
      <p>Set <code>Type</code> to show a status icon: <code>success</code>, <code>info</code>, <code>warning</code>, <code>error</code>, or <code>loading</code>.</p>
      <Example id="types-example" demo="toast/types" source={demoSrc} height={300}
        preview={<div className="flex flex-wrap justify-center gap-2">{["Default", "Success", "Info", "Warning", "Error"].map((label) => <PreviewButton key={label}>{label}</PreviewButton>)}</div>}
      />

      <DocHeading id="action">Action</DocHeading>
      <p>Set <code>Action</code> and <code>OnAction</code> to render a button. Activating it runs the callback and closes the toast, unless the callback updates the same ID.</p>
      <CodeBlock lang="go" code={`ui.Current().AddToast(ui.Toast{
    Title:       "Event created",
    Description: "Sunday, December 3 at 9:00 AM",
    Action:      "Undo",
    OnAction:    func() { /* undo the event */ },
})`} />

      <DocHeading id="promise">Promise</DocHeading>
      <p>Show a loading toast while work is in progress, then update the same ID when it succeeds or fails. The example simulates an event being created.</p>
      <Example id="promise-example" demo="toast/promise" source={demoSrc} height={300}
        preview={<PreviewButton>Create Event</PreviewButton>}
      />
      <CodeBlock lang="go" code={`id := ui.Current().AddToast(ui.Toast{
    Type: "loading", Title: "Creating event…", Timeout: -1,
})`} />
      <p>Keep <code>id</code> in your view state and, on a later view update after the work completes, add the result with the same ID:</p>
      <CodeBlock lang="go" code={`ui.Current().AddToast(ui.Toast{ID: id, Type: "success", Title: "Event created."})`} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>ToastHost</h3>
      <p><code>components.ToastHost()</code> renders the window&apos;s toast viewport. Call it once in the view.</p>
      <h3>ToastShow</h3>
      <p><code>components.ToastShow(title, description)</code> shows a basic toast.</p>
      <h3>ui.Toast</h3>
      <p><code>ui.Current().AddToast(toast)</code> returns an ID. Add another toast with that ID to update it, or call <code>ui.Current().CloseToast(id)</code> to close it.</p>
      <ApiTable rows={[
        ["ID", "string", `"" (generated)`],
        ["Title, Description", "string", `""`],
        ["Type", "string", `""`],
        ["Timeout", "time.Duration", "0 (4 seconds); negative keeps it open"],
        ["Action", "string", `""`],
        ["OnAction, OnClose", "func()", "nil"],
      ]} />
      <p>Timers pause while the pointer or keyboard focus is over the toast viewport.</p>
    </DocsPage>
  )
}