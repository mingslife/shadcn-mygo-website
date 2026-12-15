import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/bubble/demos.go?raw"

export function BubblePage() {
  return (
    <ComponentPage
      title="Bubble"
      description="A chat balloon in the theme's surfaces, aligned to either side, with reaction chips."
      hero={{
        id: "demo",
        demo: "bubble/demo",
        source: demoSrc,
        height: 300,
        preview: (
          <div className="flex w-96 flex-col gap-2 text-sm">
            <p className="w-fit max-w-[80%] rounded-xl bg-muted px-3 py-2">Hey! How&apos;s the new dashboard coming along?</p>
            <p className="w-fit max-w-[80%] self-end rounded-xl bg-primary px-3 py-2 text-primary-foreground">Almost done! Shipping the charts today.</p>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.BubbleGroup(c, func() {
    components.Bubble(c, components.BubbleProps{Variant: components.BubbleMuted}, "Hey there!")
    components.Bubble(c, components.BubbleProps{Align: components.BubbleEnd, Reactions: "👍 2"}, "Hello!")
})`}
      sections={[
        {
          id: "variants",
          title: "Variants",
          description: (
            <>
              Default fills with primary; Secondary and Muted with the neutral surfaces; Outline sits
              on the background; Destructive tints red; Ghost draws the text alone.
            </>
          ),
          demo: "bubble/variants",
          source: demoSrc,
          height: 420,
          preview: (
            <div className="flex w-80 flex-col gap-2 text-sm">
              <p className="w-fit rounded-xl bg-primary px-3 py-2 text-primary-foreground">Default</p>
              <p className="w-fit rounded-xl bg-muted px-3 py-2">Muted</p>
              <p className="w-fit rounded-xl border px-3 py-2">Outline</p>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Bubble",
          description: (
            <>
              One balloon of text, rounded 14 with 8×12 of padding, aligned to its side. Reactions
              overlaps a chip on the balloon&apos;s foot.
            </>
          ),
          rows: [
            ["Props.Variant", "Variant", "Default"],
            ["Props.Align", "Align", "Start"],
            ["Props.Reactions", "string", '""'],
            ["text", "string", "—"],
          ],
        },
        {
          name: "Group",
          description: <>The conversation&apos;s bubbles stacked, 8 apart.</>,
          rows: [["content", "func()", "—"]],
        },
      ]}
      prev={{ title: "Breadcrumb", to: "/docs/components/breadcrumb" }}
      next={{ title: "Button", to: "/docs/components/button" }}
    />
  )
}
