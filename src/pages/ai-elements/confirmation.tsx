import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import confirmationSrc from "@catalog/aielements/confirmation.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
]

export function AIConfirmationPage() {
  return (
    <DocsPage
      title="Confirmation"
      description="Asks for approval before a tool runs."
      toc={toc}
      prev={{ title: "Checkpoint", to: "/docs/ai-elements/checkpoint" }}
      next={{ title: "Context", to: "/docs/ai-elements/context" }}
    >
      <Example id="demo" demo="ai-elements/confirmation-demo" source={confirmationSrc} height={460} />
      <p>
        Confirmation asks the person for a yes or no before a tool runs. The question is an{" "}
        <a href="/docs/components/item">Item</a> with Deny and Approve buttons. Once the person answers, the call becomes
        a <a href="/docs/ai-elements/tool">Tool</a> line.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Confirmation is built with the <a href="/docs/components/item">Item</a> and{" "}
        <a href="/docs/components/button">Button</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.Item(components.ItemProps{Variant: components.ItemOutline, Size: components.ItemSizeSM}, func() {
    components.ItemMediaWith(components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
        ui.Icon(terminalIcon).Style(s.FontSize(16))
    })
    components.ItemContent(func() {
        components.ItemTitle("Run rm -rf dist?")
        components.ItemDescription("The command runs in this project.")
    })
    components.ItemActions(func() {
        components.Button("Deny", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM}).
            Style(s.Radius(999)).OnClick(deny)
        components.Button("Approve", components.ButtonProps{Size: components.ButtonSizeSM}).
            Style(s.Radius(999)).OnClick(approve)
    })
})`}
      />
      <p>
        Approve runs the command and shows its output. Deny leaves it unrun. Either way, the call becomes a{" "}
        <a href="/docs/ai-elements/tool#approval">Tool</a> line.
      </p>
    </DocsPage>
  )
}
