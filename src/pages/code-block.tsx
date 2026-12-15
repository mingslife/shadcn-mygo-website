import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/codeblock/demos.go?raw"

export function CodeBlockPage() {
  return (
    <ComponentPage
      title="Code Block"
      description="A bordered code box with a title bar, numbered monospaced lines, diff marks and a copy action."
      hero={{
        id: "demo",
        demo: "codeblock/demo",
        source: demoSrc,
        height: 330,
        preview: (
          <div className="w-96 overflow-hidden rounded-xl border text-sm">
            <div className="flex h-10 items-center border-b bg-muted/50 px-3 text-xs font-medium text-muted-foreground">main.go</div>
            <pre className="overflow-x-auto p-4 font-mono text-[13px] leading-5">{`package main

import "fmt"

func main() {
    fmt.Println("Hello, world!")
}`}</pre>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.CodeBlock(c, func() {
    components.CodeBlockHeader(c, "main.go", func() { components.CodeBlockCopyButton(c, code) })
    components.CodeBlockContent(c, code, components.CodeBlockContentProps{LineNumbers: true})
})`}
      sections={[
        {
          id: "diff",
          title: "Diff",
          description: (
            <>
              States marks lines as added, removed or highlighted, tinting them green, red or muted.
            </>
          ),
          demo: "codeblock/diff",
          source: demoSrc,
          height: 260,
          preview: (
            <div className="w-96 overflow-hidden rounded-xl border font-mono text-[13px] leading-5">
              <p className="px-4 py-1">func greet(name string) {"{"}</p>
              <p className="bg-red-500/10 px-4 py-1">- println(...)</p>
              <p className="bg-green-500/10 px-4 py-1">+ fmt.Printf(...)</p>
              <p className="px-4 py-1">{"}"}</p>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "CodeBlock, Header, Footer",
          description: (
            <>
              The rounded bordered box; the title bar whose actions show on hover or focus; and the
              bottom bar.
            </>
          ),
          rows: [
            ["content", "func()", "—"],
            ["title", "string", "—"],
            ["actions", "func()", "nil"],
          ],
        },
        {
          name: "CopyButton",
          description: (
            <>
              The ghost copy action: it puts the value on the clipboard and shows a check for two
              seconds. The second result reports the click.
            </>
          ),
          rows: [["value", "string", "—"]],
        },
        {
          name: "Content",
          description: (
            <>
              The code, one monospaced 13 line per newline. LineNumbers draws the gutter from
              StartLine; States marks lines by index; Wrap folds long lines instead of clipping.
            </>
          ),
          rows: [
            ["code", "string", "—"],
            ["ContentProps.LineNumbers", "bool", "false"],
            ["ContentProps.StartLine", "int", "1"],
            ["ContentProps.States", "map[int]LineState", "nil"],
            ["ContentProps.Wrap", "bool", "false"],
          ],
        },
      ]}
      prev={{ title: "Checkbox", to: "/docs/components/checkbox" }}
      next={{ title: "Collapsible", to: "/docs/components/collapsible" }}
    />
  )
}
