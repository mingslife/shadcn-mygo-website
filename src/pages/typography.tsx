import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/typography/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["headings", "Headings"],
  ["text", "Text styles"],
  ["lead", "Lead"],
  ["inline-code", "Inline code"],
  ["blockquote", "Blockquote"],
  ["selectable", "Selectable"],
  ["api-reference", "API Reference"],
]

export function TypographyPage() {
  return (
    <DocsPage
      title="Typography"
      description="Styles for headings, paragraphs and inline text."
      toc={toc}
      prev={{ title: "Trace", to: "/docs/components/trace" }}
      next={{ title: "Introduction", to: "/docs" }}
    >
      <Example id="demo" demo="typography/demo" source={demoSrc} height={500} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />
      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"

components.H1("The art of simplicity")
components.P("Good design is as little design as possible.")
components.Muted("Enter your email address.")`} />

      <DocHeading id="headings">Headings</DocHeading>
      <p>Use H1–H6 to establish a clear visual hierarchy.</p>
      <Example id="headings-example" demo="typography/headings" source={demoSrc} height={340} />

      <DocHeading id="text">Text styles</DocHeading>
      <p>Choose a paragraph, emphasis, small text, or muted supporting text.</p>
      <Example id="text-example" demo="typography/text" source={demoSrc} />

      <DocHeading id="lead">Lead</DocHeading>
      <p>Introduce a section with larger, muted text.</p>
      <Example id="lead-example" demo="typography/lead" source={demoSrc} />

      <DocHeading id="inline-code">Inline code</DocHeading>
      <p>Highlight a short command or code fragment alongside text.</p>
      <Example id="inline-code-example" demo="typography/inline-code" source={demoSrc} />

      <DocHeading id="blockquote">Blockquote</DocHeading>
      <p>Set a quotation apart from the surrounding text.</p>
      <Example id="blockquote-example" demo="typography/blockquote" source={demoSrc} />

      <DocHeading id="selectable">Selectable</DocHeading>
      <p>Drag to select and copy text. A selectable container lets the selection span its text elements.</p>
      <Example id="selectable-example" demo="typography/selectable" source={demoSrc} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>Each function accepts <code>(text string)</code> and returns a <code>ui.Element</code> that can be styled further.</p>
      <ul>
        <li><code>H1</code>–<code>H6</code>: headings in six sizes.</li>
        <li><code>P</code>: paragraph text; <code>Lead</code>: larger muted introductory text.</li>
        <li><code>Large</code>, <code>Small</code>, <code>Muted</code>: supporting text styles.</li>
        <li><code>InlineCode</code>: a monospace code chip; <code>Blockquote</code>: a bordered quotation.</li>
      </ul>
      <p>These are visual presets; use the returned element to apply any additional layout or accessibility properties your UI needs.</p>
      <h3>Text selection</h3>
      <p>
        Call <code>Selectable()</code> on a returned element to allow selecting and copying its text, or on a parent
        container to share a selection across its text descendants. Use <code>Unselectable()</code> to exclude a subtree
        from a selectable container.
      </p>
      <CodeBlock lang="go" code={`components.P("Select and copy this text.").Selectable()

ui.Column().Selectable().Children(func() {
    components.H3("A shared selection")
    components.P("Select across both elements.")
})`} />
    </DocsPage>
  )
}