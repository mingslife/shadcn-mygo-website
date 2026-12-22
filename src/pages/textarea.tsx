import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/textarea/demos.go?raw"

function exampleSource(name: string) {
  const start = demoSrc.indexOf(`func ${name}(`)
  const end = demoSrc.indexOf("\nfunc ", start + 1)
  return start < 0 ? demoSrc : `// Excerpt from catalog/textarea/demos.go\n${demoSrc.slice(start, end < 0 ? undefined : end).trim()}`
}

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["field", "Field"],
  ["disabled", "Disabled"],
  ["invalid", "Invalid"],
  ["button", "Button"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

const textareaClass =
  "field-sizing-content min-h-16 w-full rounded-lg border border-input bg-transparent px-2.5 py-2 text-sm outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-input/30"

export function TextareaPage() {
  return (
    <DocsPage
      title="Textarea"
      description="Displays a form textarea or a component that looks like a textarea."
      toc={toc}
      prev={{ title: "Tabs", to: "/docs/components/tabs" }}
      next={{ title: "Toast", to: "/docs/components/toast" }}
    >
      <Example
        id="demo"
        demo="textarea/demo"
        source={exampleSource("Demo")}
        height={200}
        preview={<textarea aria-label="Message" placeholder="Type your message here." className={`${textareaClass} max-w-xs`} />}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock lang="go" code={`message := ui.NewSignal("")
components.Textarea(message, components.TextareaProps{Placeholder: "Type your message here."})`} />

      <DocHeading id="field">Field</DocHeading>
      <p>Use <code>FieldLabel</code> and <code>FieldDescription</code> to associate a label and description with the textarea.</p>
      <Example
        id="field-example"
        demo="textarea/field"
        source={exampleSource("Field")}
        height={220}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-2">
            <label htmlFor="textarea-field" className="text-sm font-medium">Message</label>
            <p id="textarea-field-description" className="text-sm text-muted-foreground">Enter your message below.</p>
            <textarea id="textarea-field" aria-describedby="textarea-field-description" placeholder="Type your message here." className={textareaClass} />
          </div>
        }
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>Set <code>Disabled</code> on the textarea to disable it, and on the <code>Field</code> to dim its label.</p>
      <Example
        id="disabled-example"
        demo="textarea/disabled"
        source={exampleSource("Disabled")}
        height={200}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-2">
            <label htmlFor="textarea-disabled" className="text-sm font-medium opacity-50">Message</label>
            <textarea id="textarea-disabled" placeholder="Type your message here." disabled className={textareaClass} />
          </div>
        }
      />

      <DocHeading id="invalid">Invalid</DocHeading>
      <p>Set <code>Invalid</code> on the textarea and associate a description with the validation message.</p>
      <Example
        id="invalid-example"
        demo="textarea/invalid"
        source={exampleSource("Invalid")}
        height={220}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-2">
            <label htmlFor="textarea-invalid" className="text-sm font-medium text-destructive">Message</label>
            <textarea id="textarea-invalid" aria-invalid="true" aria-describedby="textarea-invalid-description" placeholder="Type your message here." className={`${textareaClass} border-destructive ring-[3px] ring-destructive/20 focus-visible:border-destructive focus-visible:ring-destructive/20 dark:border-destructive/50 dark:ring-destructive/40`} />
            <p id="textarea-invalid-description" className="text-sm text-muted-foreground">Please enter a valid message.</p>
          </div>
        }
      />

      <DocHeading id="button">Button</DocHeading>
      <p>Pair with <code>Button</code> to create a textarea with a submit button.</p>
      <Example
        id="button-example"
        demo="textarea/button"
        source={exampleSource("Button")}
        height={220}
        preview={
          <div className="grid w-full max-w-xs gap-2">
            <textarea aria-label="Message" placeholder="Type your message here." className={textareaClass} />
            <button type="button" className="h-8 rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground">Send message</button>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for right-to-left layouts.</p>
      <Example
        id="rtl-example"
        demo="textarea/rtl"
        source={exampleSource("RTL")}
        height={240}
        preview={
          <div dir="rtl" className="flex w-full max-w-xs flex-col gap-2">
            <label htmlFor="textarea-rtl" className="text-sm font-medium">التعليقات</label>
            <textarea id="textarea-rtl" aria-describedby="textarea-rtl-description" placeholder="تعليقاتك تساعدنا على التحسين..." rows={4} className={textareaClass} />
            <p id="textarea-rtl-description" className="text-sm text-muted-foreground">شاركنا أفكارك حول خدمتنا.</p>
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Textarea</h3>
      <p>
        <code>components.Textarea(value, props) ui.Element</code> edits the caller-owned string signal and returns the
        control element. It is at least 64 DIPs tall and grows with its content by default.
        Set <code>MaxRows</code> to cap growth and scroll beyond it, or <code>Height</code> to fix the height in DIPs.
      </p>
      <ApiTable rows={[
        ["value", "*ui.Signal[string]", "—"],
        ["Placeholder", "string", '""'],
        ["Disabled", "bool", "false"],
        ["Invalid", "bool", "false"],
        ["MinRows", "int", "3"],
        ["MaxRows", "int", "0 (no cap)"],
        ["Height", "float32", "0 (auto-grow)"],
      ]} />
    </DocsPage>
  )
}