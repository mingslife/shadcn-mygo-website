import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/aspectratio/demos.go?raw"

export function AspectRatioPage() {
  return (
    <ComponentPage
      title="Aspect Ratio"
      description="Displays content within a desired ratio."
      hero={{
        id: "demo",
        demo: "aspect-ratio/demo",
        source: demoSrc,
        height: 260,
        preview: <div className="aspect-video w-80 rounded-lg bg-muted" />,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.AspectRatio(c, 16.0/9.0, func() {
    // media: the height follows the width
})`}
      sections={[
        {
          id: "square",
          title: "Square and Portrait",
          description: <>The ratio is width over height: 1 for a square, 9/16 for a portrait.</>,
          demo: "aspect-ratio/square",
          source: demoSrc,
          // The portrait is 120 wide and 9/16 tall, so 213 DIPs: the preview
          // leaves room for it under the demo's 20 DIP padding.
          height: 300,
          preview: (
            <div className="flex gap-3">
              <div className="size-28 rounded-lg bg-muted" />
              <div className="h-28 w-16 rounded-lg bg-muted" />
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Box",
          description: (
            <>
              A full-width box whose height is its width over <code>ratio</code>, filled with the
              muted color and clipped to its corners. Content builds inside it.
            </>
          ),
          rows: [
            ["ratio", "float32", "16/9"],
            ["content", "func()", "—"],
          ],
        },
      ]}
      prev={{ title: "Alert Dialog", to: "/docs/components/alert-dialog" }}
      next={{ title: "Attachment", to: "/docs/components/attachment" }}
    />
  )
}
