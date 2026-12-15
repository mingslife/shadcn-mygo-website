import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/textarea/demos.go?raw"

export function TextareaPage() {
  return (
    <ComponentPage
      title="Textarea"
      description="Displays a form textarea, at least 64 DIPs tall."
      hero={{
        id: "demo",
        demo: "textarea/demo",
        source: demoSrc,
        height: 280,
        preview: <textarea placeholder="Type your message here." className="min-h-16 w-80 rounded-lg border border-input bg-transparent px-2.5 py-2 text-sm outline-none placeholder:text-muted-foreground" />,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var message string
components.Textarea(c, &message, components.TextareaProps{Placeholder: "Type your message here."})`}
      sections={[
        {
          id: "auto-grow",
          title: "Auto-growing",
          description: (
            <>
              By default the field grows with its content, as CSS{" "}
              <code>field-sizing: content</code>. <code>MinRows</code> sets the smallest line
              count; <code>MaxRows</code> caps the growth, past which it scrolls. Try typing
              several lines below.
            </>
          ),
          demo: "textarea/auto-grow",
          source: demoSrc,
          height: 300,
          preview: (
            <div className="w-80 space-y-2">
              <label className="text-sm font-medium">Auto-growing</label>
              <textarea
                placeholder="Type a few lines and watch it grow..."
                className="min-h-12 w-full rounded-lg border border-input bg-transparent px-2.5 py-2 text-sm outline-none placeholder:text-muted-foreground"
                style={{ fieldSizing: "content" } as React.CSSProperties}
              />
              <p className="text-[13px] text-muted-foreground">The field grows with its content.</p>
            </div>
          ),
        },
        {
          id: "fixed",
          title: "Fixed height",
          description: (
            <>
              Set <code>Height</code> to fix the field&apos;s height in DIPs, disabling
              auto-grow; content scrolls past it.
            </>
          ),
          demo: "textarea/fixed",
          source: demoSrc,
          height: 300,
          preview: (
            <div className="w-80 space-y-2">
              <label className="text-sm font-medium">Fixed height</label>
              <textarea
                placeholder="This field stays 120px tall."
                className="h-[120px] w-full resize-none rounded-lg border border-input bg-transparent px-2.5 py-2 text-sm outline-none placeholder:text-muted-foreground"
              />
              <p className="text-[13px] text-muted-foreground">Height fixes the field; content scrolls past it.</p>
            </div>
          ),
        },
        {
          id: "plain",
          title: "Without label",
          demo: "textarea/plain",
          source: demoSrc,
          preview: <textarea placeholder="Type your message here." className="min-h-16 w-80 rounded-lg border border-input bg-transparent px-2.5 py-2 text-sm outline-none" />,
        },
      ]}
      api={[
        {
          name: "Textarea",
          rows: [
            ["Placeholder", "string", '""'],
            ["Disabled", "bool", "false"],
            ["Invalid", "bool", "false"],
            ["MinRows", "int", "3"],
            ["MaxRows", "int", "0 (no cap)"],
            ["Height", "float32", "0 (auto-grow)"],
          ],
        },
      ]}
      prev={{ title: "Tabs", to: "/docs/components/tabs" }}
      next={{ title: "Toast", to: "/docs/components/toast" }}
    />
  )
}