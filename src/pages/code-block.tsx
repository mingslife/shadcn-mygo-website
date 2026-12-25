import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/codeblock/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["features", "Features"],
  ["basic", "Basic"],
  ["header", "Header"],
  ["actions", "Actions"],
  ["floating-actions", "Floating Actions"],
  ["line-numbers", "Line Numbers"],
  ["start-line", "Start Line"],
  ["wrap", "Wrap"],
  ["highlighted-lines", "Highlighted Lines"],
  ["diff", "Diff"],
  ["height", "Height"],
  ["show-more", "Show More"],
  ["size", "Size"],
  ["destructive", "Destructive"],
  ["trace", "Trace"],
  ["tabs", "Tabs"],
  ["message", "Message"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function CodeBlockPage() {
  return (
    <DocsPage
      title="Code Block"
      description="Displays code, terminal output and diffs with an optional header, line numbers and a copy button."
      toc={toc}
      prev={{ title: "Checkbox", to: "/docs/components/checkbox" }}
      next={{ title: "Collapsible", to: "/docs/components/collapsible" }}
    >
      <Example
        id="demo"
        demo="codeblock/demo"
        source={demoSrc}
        scroll
        height={480}
      />
      <p>
        <code>CodeBlock</code> displays code, terminal output, logs and diffs. It has a
        header with a title and actions, line numbers, wrapping, diff and highlighted
        lines, and a small size for tool output in a <a href="/docs/components/trace">Trace</a>.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.CodeBlock(func() {
    components.CodeBlockHeader("Terminal", terminalIcon, func() {
        components.CodeBlockCopyButton(output)
    })
    components.CodeBlockContent(output, components.CodeBlockContentProps{})
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <CodeBlock
        lang="text"
        code={`components.CodeBlock
├── components.CodeBlockHeader (title, icon, actions)
├── components.CodeBlockFloatingActions (when there is no header)
├── components.CodeBlockContent
│   └── ContentProps.States (per-line variants)
└── components.CodeBlockFooter`}
      />
      <p>
        <code>CodeBlockContent</code> takes a string. Use <code>States</code> when you
        need line variants — added, removed or highlighted.
      </p>

      <DocHeading id="features">Features</DocHeading>
      <ul>
        <li><strong>It copies cleanly.</strong> Line numbers and diff markers are drawn separately from the code text.</li>
        <li><strong>It reads left to right.</strong> The content stays left to right; the header follows the page direction.</li>
        <li><strong>It fits where code shows up.</strong> Use it in a message, a Trace line, Tabs or a Dialog.</li>
        <li><strong>It scrolls inside.</strong> Cap the content with <code>MaxHeight</code> and it scrolls within the block.</li>
      </ul>

      <DocHeading id="basic">Basic</DocHeading>
      <p>Pass a string to <code>CodeBlockContent</code>: one monospaced line per newline.</p>
      <Example
        id="basic-example"
        demo="codeblock/basic"
        source={demoSrc}
        scroll
        height={330}
      />

      <DocHeading id="header">Header</DocHeading>
      <p>
        <code>CodeBlockHeader</code> holds a title with an optional icon, and the
        actions. <code>CodeBlockCopyButton</code> copies its value.
      </p>
      <Example
        id="header-example"
        demo="codeblock/header"
        source={demoSrc}
        scroll
        height={240}
      />

      <DocHeading id="actions">Actions</DocHeading>
      <p>
        The header&apos;s actions closure holds any number of buttons. For a wrap
        toggle, keep the state yourself and pass it to <code>Wrap</code>.
      </p>
      <Example
        id="actions-example"
        demo="codeblock/actions"
        source={demoSrc}
        scroll
        height={330}
      />
      <CodeBlock
        lang="go"
        code={`wrap := ui.NewSignal(false)

ui.Dynamic(func() {
    components.CodeBlock(func() {
        components.CodeBlockHeader("Terminal", terminalIcon, func() {
            components.CodeBlockActionButton(wrapIcon, "Wrap lines").OnClick(func() {
                wrap.Set(!wrap.Peek())
            })
            components.CodeBlockCopyButton(output)
        })
        components.CodeBlockContent(output, components.CodeBlockContentProps{Wrap: wrap.Get()})
    })
})`}
      />

      <DocHeading id="floating-actions">Floating Actions</DocHeading>
      <p>
        Without a header, call <code>CodeBlockFloatingActions</code> inside the block.
        The actions float at the top end and stay hidden until the block is hovered.
      </p>
      <Example
        id="floating-example"
        demo="codeblock/floating"
        source={demoSrc}
        scroll
        height={280}
      />

      <DocHeading id="line-numbers">Line Numbers</DocHeading>
      <p>
        Add <code>LineNumbers</code> to <code>ContentProps</code>. The string is split
        into lines and numbered in the gutter.
      </p>
      <Example
        id="line-numbers-example"
        demo="codeblock/line-numbers"
        source={demoSrc}
        scroll
        height={280}
      />

      <DocHeading id="start-line">Start Line</DocHeading>
      <p>
        Set <code>StartLine</code> to number lines from a given line, for a snippet
        from the middle of a file. The gutter grows to fit the widest number.
      </p>
      <Example
        id="start-line-example"
        demo="codeblock/start-line"
        source={demoSrc}
        scroll
        height={380}
      />

      <DocHeading id="wrap">Wrap</DocHeading>
      <p>
        Long lines clip by default. Add <code>Wrap</code> to fold them, which suits
        tool output and error messages.
      </p>
      <Example
        id="wrap-example"
        demo="codeblock/wrap"
        source={demoSrc}
        scroll
        height={330}
      />

      <DocHeading id="highlighted-lines">Highlighted Lines</DocHeading>
      <p>
        Set <code>States</code> entries to <code>CodeBlockHighlighted</code> to call
        lines out with a wash.
      </p>
      <Example
        id="highlighted-example"
        demo="codeblock/highlighted"
        source={demoSrc}
        scroll
        height={330}
      />

      <DocHeading id="diff">Diff</DocHeading>
      <p>
        Set <code>CodeBlockAdded</code> or <code>CodeBlockRemoved</code> on a line.
        Each one adds a <code>+</code> or <code>−</code> marker and its tint.
      </p>
      <Example
        id="diff-example"
        demo="codeblock/diff"
        source={demoSrc}
        scroll
        height={280}
      />

      <DocHeading id="height">Height</DocHeading>
      <p>
        Cap the height with <code>MaxHeight</code> on <code>ContentProps</code>. The
        content scrolls inside the block.
      </p>
      <Example
        id="height-example"
        demo="codeblock/height"
        source={demoSrc}
        scroll
        height={320}
      />

      <DocHeading id="show-more">Show More</DocHeading>
      <p>
        <code>CodeBlockFooter</code> is a slot below the content. For Show More, cap
        the content while it is collapsed and put a ghost XS button in the footer.
      </p>
      <Example
        id="show-more-example"
        demo="codeblock/show-more"
        source={demoSrc}
        scroll
        height={430}
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Use <code>CodeBlockProps.Small</code> for tool and Trace output. It has
        tighter padding and 12px text.
      </p>
      <Example
        id="size-example"
        demo="codeblock/size"
        source={demoSrc}
        scroll
        height={380}
      />

      <DocHeading id="destructive">Destructive</DocHeading>
      <p>
        Use <code>CodeBlockProps.Destructive</code> for errors and failed output.
      </p>
      <Example
        id="destructive-example"
        demo="codeblock/destructive"
        source={demoSrc}
        scroll
        height={240}
      />

      <DocHeading id="trace">Trace</DocHeading>
      <p>
        Put a small <code>CodeBlock</code> in a <code>TraceCollapsible</code> for tool
        and terminal output; add <code>Wrap</code> and a <code>MaxHeight</code> so
        long output wraps and scrolls inside the trace.
      </p>
      <Example
        id="trace-example"
        demo="codeblock/trace"
        source={demoSrc}
        scroll
        height={330}
      />

      <DocHeading id="tabs">Tabs</DocHeading>
      <p>
        Show several files with <a href="/docs/components/tabs">Tabs</a>, one{" "}
        <code>CodeBlock</code> per tab.
      </p>
      <Example
        id="tabs-example"
        demo="codeblock/tabs"
        source={demoSrc}
        scroll
        height={380}
      />

      <DocHeading id="message">Message</DocHeading>
      <p>
        Put a <code>CodeBlock</code> between paragraphs inside a{" "}
        <a href="/docs/components/message">Message</a>.
      </p>
      <Example
        id="message-example"
        demo="codeblock/message"
        source={demoSrc}
        scroll
        height={480}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the page in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>. Code always reads left to
        right; the header follows the page direction.
      </p>
      <Example
        id="rtl-example"
        demo="codeblock/rtl"
        source={demoSrc}
        scroll
        height={280}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>CodeBlock / CodeBlockWith</h3>
      <p>The surface that holds the header, the content and the footer.</p>
      <ApiTable
        rows={[
          ["Destructive", "bool", "false"],
          ["Small", "bool", "false"],
        ]}
      />
      <h3>CodeBlockHeader</h3>
      <p>A row above the content: an optional icon, a truncating title, and actions.</p>
      <ApiTable
        rows={[
          ["title", "string", "—"],
          ["icon", "*ui.SVG", "nil"],
          ["actions", "func()", "nil"],
        ]}
      />
      <h3>CodeBlockContent</h3>
      <p>The code, one monospaced line per newline.</p>
      <ApiTable
        rows={[
          ["code", "string", "—"],
          ["LineNumbers", "bool", "false"],
          ["StartLine", "int", "1"],
          ["States", "map[int]LineState", "nil"],
          ["Wrap", "bool", "false"],
          ["MaxHeight", "float32", "0 (uncapped)"],
        ]}
      />
      <h3>CopyButton / FloatingActions / Footer</h3>
      <p>
        The ghost copy action (clipboard, then a check for two seconds); the actions
        floating over a headerless block on hover; and the bottom slot.
      </p>
      <ApiTable
        rows={[
          ["value", "string", "—"],
          ["actions / content", "func()", "—"],
        ]}
      />
    </DocsPage>
  )
}
