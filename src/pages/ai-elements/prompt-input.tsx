import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import promptInputSrc from "@catalog/aielements/promptinput.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["attachments", "Attachments"],
  ["model-and-effort", "Model and Effort"],
  ["keyboard", "Keyboard"],
]

export function AIPromptInputPage() {
  return (
    <DocsPage
      title="Prompt Input"
      description="A message field with attachments and a send button."
      toc={toc}
      prev={{ title: "Plan", to: "/docs/ai-elements/plan" }}
      next={{ title: "Queue", to: "/docs/ai-elements/queue" }}
    >
      <Example
        id="demo"
        demo="ai-elements/prompt-input-demo"
        source={promptInputSrc}
        height={320}
      />
      <p>
        Prompt Input is the field the person types into to message the agent. It is an{" "}
        <a href="/docs/components/input-group">Input Group</a> with a textarea, an attach button, the{" "}
        <a href="/docs/ai-elements/model-selector">Model Selector</a> menus and a send button. Attached files show as{" "}
        <a href="/docs/components/attachment">Attachment</a> chips above the text.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Prompt Input is built with the <a href="/docs/components/input-group">Input Group</a>,{" "}
        <a href="/docs/components/attachment">Attachment</a> and{" "}
        <a href="/docs/components/dropdown-menu">Dropdown Menu</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`text := ui.NewSignal("")

components.InputGroup(text, components.InputGroupProps{
    Textarea: true,
    BlockEnd: func() {
        components.Button("", components.ButtonProps{
            Variant: components.ButtonOutline, Size: components.ButtonSizeIconSM,
            Icon: plusIcon, Title: "Attach files",
        })
        ui.Box().Style(s.Grow(1), s.Height(1))
        // model and effort menus
        components.Button("", components.ButtonProps{
            Size: components.ButtonSizeIconSM, Icon: arrowUpIcon,
            Title: "Send", Disabled: text.Peek() == "",
        }).Style(s.Radius(999))
    },
})`}
      />

      <DocHeading id="attachments">Attachments</DocHeading>
      <p>
        The attach button adds files. Show each file as an <code>Attachment</code> in the <code>BlockStart</code>{" "}
        addon, with an action to remove it.
      </p>
      <CodeBlock
        lang="go"
        code={`components.Attachment(components.AttachmentProps{
    Title:     "design-system.png",
    Icon:      fileTextIcon,
    Size:      components.AttachmentSizeSM,
    Removable: true,
    OnRemove:  func() { /* remove the file */ },
})`}
      />

      <DocHeading id="model-and-effort">Model and Effort</DocHeading>
      <p>
        Put the two <a href="/docs/ai-elements/model-selector">Model Selector</a> menus in the <code>BlockEnd</code>{" "}
        addon, between the attach and send buttons. Push the menus to the trailing edge with a grow spacer after the
        attach button, so both menus sit next to the send button.
      </p>

      <DocHeading id="keyboard">Keyboard</DocHeading>
      <p>
        Enter sends the message. Shift+Enter adds a new line. Intercept the key with{" "}
        <code>OnTextKey</code> on the textarea so plain Enter does not break the line.
      </p>
      <CodeBlock
        lang="go"
        code={`ui.TextAreaBase(text).OnTextKey(func(k ui.TextKey) bool {
    if k.Key == ui.KeyEnter && k.Mods == 0 {
        send()
        return true
    }
    return false
}).Placeholder("Ask the agent to change your code...")`}
      />

    </DocsPage>
  )
}
