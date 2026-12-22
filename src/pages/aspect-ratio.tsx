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
        height: 300,
        preview: <div className="aspect-video w-96 rounded-lg bg-[#d3d3d3] dark:bg-[#565656]" />,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.AspectRatio(c, 16.0/9.0, func() {
    // media: the height follows the width
})`}
      sections={[
        {
          id: "square",
          title: "Square",
          description: (
            <>
              A square aspect ratio using <code>1</code> as the ratio. Useful for displaying
              content in a square format.
            </>
          ),
          demo: "aspect-ratio/square",
          source: demoSrc,
          height: 280,
          preview: <div className="size-48 rounded-lg bg-[#d3d3d3] dark:bg-[#565656]" />,
        },
        {
          id: "portrait",
          title: "Portrait",
          description: (
            <>
              A portrait aspect ratio using <code>9.0/16.0</code> as the ratio. Useful for
              displaying content in a portrait format.
            </>
          ),
          demo: "aspect-ratio/portrait",
          source: demoSrc,
          height: 384,
          preview: <div className="h-[284px] w-40 rounded-lg bg-[#d3d3d3] dark:bg-[#565656]" />,
        },
        {
          id: "rtl",
          title: "RTL",
          description: (
            <>
              Wrap the box in <code>components.DirectionProvider</code> with{" "}
              <code>components.DirectionRightToLeft</code> to lay it out right to left.
            </>
          ),
          demo: "aspect-ratio/rtl",
          source: demoSrc,
          height: 320,
          preview: (
            <figure dir="rtl" className="w-96">
              <div className="aspect-video rounded-lg bg-[#d3d3d3] dark:bg-[#565656]" />
              <figcaption className="mt-2 text-center text-sm text-muted-foreground">
                منظر طبيعي جميل
              </figcaption>
            </figure>
          ),
        },
      ]}
      api={[
        {
          name: "AspectRatio",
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
