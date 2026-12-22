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
      <Example
        id="demo"
        demo="typography/demo"
        source={demoSrc}
        height={500}
        preview={
          <div className="w-full max-w-[480px] space-y-4">
            <h1 className="text-4xl font-extrabold tracking-tight">The art of simplicity</h1>
            <p className="text-xl text-muted-foreground">Design is not just what it looks like. Design is how it works.</p>
            <p className="text-base leading-7">Good design is as little design as possible. Less, but better — because it concentrates on the essential aspects, and the products are not burdened with non-essentials.</p>
            <blockquote className="border-l-2 pl-4 italic">Simplicity is the ultimate sophistication.</blockquote>
            <div className="flex items-center gap-1.5">
              <span className="text-base leading-7">Use</span>
              <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[13px] font-semibold">go get</code>
              <span className="text-base leading-7">to install.</span>
            </div>
          </div>
        }
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />
      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"

components.H1(c, "The art of simplicity")
components.P(c, "Good design is as little design as possible.")
components.Muted(c, "Enter your email address.")`} />

      <DocHeading id="headings">Headings</DocHeading>
      <p>Use H1–H6 to establish a clear visual hierarchy.</p>
      <Example id="headings-example" demo="typography/headings" source={demoSrc} height={340}
        preview={
            <div className="space-y-3">
              <p className="text-4xl font-extrabold tracking-tight">Heading 1</p>
              <p className="text-3xl font-semibold tracking-tight">Heading 2</p>
              <p className="text-2xl font-semibold tracking-tight">Heading 3</p>
              <p className="text-xl font-semibold tracking-tight">Heading 4</p>
              <p className="text-lg font-semibold tracking-tight">Heading 5</p>
              <p className="text-base font-semibold tracking-tight">Heading 6</p>
            </div>
        }
      />

      <DocHeading id="text">Text styles</DocHeading>
      <p>Choose a paragraph, emphasis, small text, or muted supporting text.</p>
      <Example id="text-example" demo="typography/text" source={demoSrc}
        preview={
            <div className="space-y-2">
              <p className="text-lg font-semibold">Large text</p>
              <p className="text-base leading-7">Default paragraph text</p>
              <p className="text-sm font-medium leading-none">Small text</p>
              <p className="text-sm text-muted-foreground">Muted text</p>
            </div>
        }
      />

      <DocHeading id="lead">Lead</DocHeading>
      <p>Introduce a section with larger, muted text.</p>
      <Example id="lead-example" demo="typography/lead" source={demoSrc}
        preview={<p className="w-full max-w-[480px] text-xl text-muted-foreground">Design is not just what it looks like. Design is how it works.</p>}
      />

      <DocHeading id="inline-code">Inline code</DocHeading>
      <p>Highlight a short command or code fragment alongside text.</p>
      <Example id="inline-code-example" demo="typography/inline-code" source={demoSrc}
        preview={
          <div className="flex items-center gap-1.5">
            <span className="text-base leading-7">Run</span>
            <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[13px] font-semibold">go get</code>
            <span className="text-base leading-7">to install.</span>
          </div>
        }
      />

      <DocHeading id="blockquote">Blockquote</DocHeading>
      <p>Set a quotation apart from the surrounding text.</p>
      <Example id="blockquote-example" demo="typography/blockquote" source={demoSrc}
        preview={<blockquote className="w-full max-w-[480px] border-l-2 py-0.5 pl-4 italic">Simplicity is the ultimate sophistication.</blockquote>}
      />

      <DocHeading id="selectable">Selectable</DocHeading>
      <p>Drag to select and copy text. A selectable container lets the selection span its text elements.</p>
      <Example id="selectable-example" demo="typography/selectable" source={demoSrc}
        preview={
          <div className="w-full max-w-[480px] space-y-2 select-text">
            <p className="text-2xl font-semibold tracking-tight">Select this text</p>
            <p className="text-base leading-7">Drag across these paragraphs to select and copy them.</p>
            <p className="text-base leading-7">The selection can span more than one text element.</p>
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>Each function accepts <code>(c *ui.Context, text string)</code> and returns a <code>ui.Element</code> that can be styled further.</p>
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
      <CodeBlock lang="go" code={`components.P(c, "Select and copy this text.").Selectable()

ui.Column(c).Selectable().Children(func() {
    components.H3(c, "A shared selection")
    components.P(c, "Select across both elements.")
})`} />
    </DocsPage>
  )
}