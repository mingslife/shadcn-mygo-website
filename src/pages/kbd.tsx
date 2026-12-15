import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/kbd/demos.go?raw"

export function KbdPage() {
  return (
    <ComponentPage
      title="Kbd"
      description="Used to display keyboard shortcuts and key combinations."
      hero={{
        id: "demo",
        demo: "kbd/demo",
        source: demoSrc,
        height: 120,
        preview: (
          <div className="flex items-center gap-1 text-xs">
            <kbd className="flex h-5 min-w-5 items-center justify-center rounded-sm bg-muted px-1 font-medium text-muted-foreground">⌘</kbd>
            <kbd className="flex h-5 min-w-5 items-center justify-center rounded-sm bg-muted px-1 font-medium text-muted-foreground">K</kbd>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Kbd(c, "⌘")              // one key cap
components.KbdGroup(c, "⌘", "K")       // a combination, 4 apart`}
      sections={[
        {
          id: "text",
          title: "In Text",
          description: <>Key caps sit in a line of text, as a shortcut hint does.</>,
          demo: "kbd/text",
          source: demoSrc,
          height: 120,
          preview: <p className="text-sm text-muted-foreground">Search with ⌘ K</p>,
        },
      ]}
      api={[
        {
          name: "Kbd, Group",
          description: (
            <>
              A 20 tall cap in the muted color, and a row of caps with 4 between them. Both take
              their text as a string.
            </>
          ),
          rows: [
            ["label", "string", "—"],
            ["keys", "...string", "—"],
          ],
        },
      ]}
      prev={{ title: "Item", to: "/docs/components/item" }}
      next={{ title: "Label", to: "/docs/components/label" }}
    />
  )
}
