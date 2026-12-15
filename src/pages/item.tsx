import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/item/demos.go?raw"

export function ItemPage() {
  return (
    <ComponentPage
      title="Item"
      description="A container that pairs a media element with content and actions."
      hero={{
        id: "demo",
        demo: "item/demo",
        source: demoSrc,
        height: 200,
        preview: (
          <div className="flex w-[420px] items-center gap-2.5 rounded-lg border p-3 text-sm">
            <div className="size-8 rounded-md bg-muted" />
            <div className="flex-1">
              <p className="font-medium">Two-factor authentication</p>
              <p className="text-muted-foreground">Add a second step to your sign-in.</p>
            </div>
            <button className="h-8 rounded-md border px-3 text-sm">Enable</button>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Item(c, components.ItemProps{Variant: components.ItemOutline, Group: components.ItemRow}, func() {
    components.ItemMedia(c, func() { /* icon or picture */ })
    components.ItemContent(c, func() {
        components.ItemTitle(c, "Two-factor authentication")
        components.ItemDescription(c, "Add a second step to your sign-in.")
    })
    components.ItemActions(c, func() { /* buttons */ })
})`}
      sections={[
        {
          id: "column",
          title: "Column",
          description: <>A column item stacks a header, a rule and a footer, as a card does.</>,
          demo: "item/column",
          source: demoSrc,
          height: 220,
          preview: (
            <div className="w-80 rounded-lg border p-3 text-sm">
              <div className="flex items-center gap-2.5">
                <div className="size-8 rounded-full bg-muted" />
                <div>
                  <p className="font-medium">Pedro Duarte</p>
                  <p className="text-muted-foreground">@peduarte</p>
                </div>
              </div>
              <div className="my-3 border-t" />
              <button className="h-8 rounded-md bg-primary px-3 text-sm text-primary-foreground">
                Follow
              </button>
            </div>
          ),
        },
        {
          id: "muted",
          title: "Muted",
          description: <>The muted variant fills the box, for items on a card.</>,
          demo: "item/muted",
          source: demoSrc,
          height: 200,
          preview: (
            <div className="flex w-96 flex-col gap-2">
              {["Profile", "Notifications"].map((t) => (
                <div key={t} className="flex items-center gap-2.5 rounded-lg bg-muted/50 p-3 text-sm">
                  <div className="size-4 rounded bg-muted-foreground/20" />
                  <span className="flex-1 font-medium">{t}</span>
                  <span className="text-muted-foreground">Open</span>
                </div>
              ))}
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Item",
          description: (
            <>
              The box: a row by default, a column with <code>Group: Column</code>. Content builds
              inside it.
            </>
          ),
          rows: [
            ["Variant", "Default | Outline | Muted", "Default"],
            ["Group", "Row | Column", "Row"],
            ["Size", "SizeDefault | SizeSM | SizeXS", "SizeDefault"],
            ["Title", "string", '""'],
          ],
        },
        {
          name: "Media, Content, Actions",
          description: (
            <>
              The leading element, the text block that grows to fill, and the trailing buttons.
            </>
          ),
          rows: [["content", "func()", "—"]],
        },
        {
          name: "Header, Footer, Separator",
          description: (
            <>
              A column item's header row, footer row, and the hairline between the parts.
            </>
          ),
          rows: [["content", "func()", "—"]],
        },
        {
          name: "Title, Description",
          description: <>The heading in the medium weight, and the muted line under it.</>,
          rows: [["text", "string", "—"]],
        },
      ]}
      prev={{ title: "Input Group", to: "/docs/components/input-group" }}
      next={{ title: "Kbd", to: "/docs/components/kbd" }}
    />
  )
}
