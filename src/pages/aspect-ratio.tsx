import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/aspectratio/demos.go?raw"

// The docs' photo: avatar.vercel.sh/shadcn1, grayscale, dimmed in dark mode.
function Photo() {
  return (
    <img
      src="https://avatar.vercel.sh/shadcn1"
      alt="Photo"
      className="absolute inset-0 size-full rounded-lg object-cover grayscale dark:brightness-20"
    />
  )
}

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
        preview: (
          <div className="relative aspect-video w-96 rounded-lg bg-muted">
            <Photo />
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.AspectRatio(16.0/9.0, func() {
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
          preview: (
            <div className="relative size-48 rounded-lg bg-muted">
              <Photo />
            </div>
          ),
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
          preview: (
            <div className="relative h-[284px] w-40 rounded-lg bg-muted">
              <Photo />
            </div>
          ),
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
              <div className="relative aspect-video rounded-lg bg-muted">
                <Photo />
              </div>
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
