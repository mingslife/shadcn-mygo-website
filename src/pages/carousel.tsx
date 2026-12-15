import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/carousel/demos.go?raw"

export function CarouselPage() {
  return (
    <ComponentPage
      title="Carousel"
      description="A clipped viewport of slides that glide sideways, with round arrows stepping through them."
      hero={{
        id: "demo",
        demo: "carousel/demo",
        source: demoSrc,
        height: 260,
        preview: (
          <div className="flex items-center gap-3">
            <span className="flex size-8 items-center justify-center rounded-full border text-muted-foreground">‹</span>
            <div className="flex h-40 w-72 items-center justify-center rounded-lg border text-3xl font-semibold">1</div>
            <span className="flex size-8 items-center justify-center rounded-full border">›</span>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var index int
p := components.CarouselProps{Index: &index, Width: 280, Height: 160}
ui.Row(c).Center().Gap(12).Children(func() {
    components.CarouselPrev(c, p, len(slides))
    components.Carousel(c, p, slides) // []func(), one per slide
    components.CarouselNext(c, p, len(slides))
})`}
      api={[
        {
          name: "Carousel",
          description: (
            <>
              The viewport: slides glide 300 ms between them, clipped to the box. The index is kept
              in range.
            </>
          ),
          rows: [
            ["Props.Index", "*int", "—"],
            ["Props.Width", "float32", "320"],
            ["Props.Height", "float32", "180"],
            ["slides", "[]func()", "—"],
          ],
        },
        {
          name: "Prev, Next",
          description: (
            <>
              The round outline arrows, disabled at the ends; the second result reports a step.
            </>
          ),
          rows: [
            ["p", "Props", "—"],
            ["n", "int (slide count)", "—"],
          ],
        },
      ]}
      prev={{ title: "Card", to: "/docs/components/card" }}
      next={{ title: "Chart", to: "/docs/components/chart" }}
    />
  )
}
