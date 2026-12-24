import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/carousel/demos.go?raw"
import sizeSrc from "@catalog/carousel/demos.go?raw"
import orientationSrc from "@catalog/carousel/demos.go?raw"
import apiSrc from "@catalog/carousel/demos.go?raw"
import pluginSrc from "@catalog/carousel/demos.go?raw"
import rtlSrc from "@catalog/carousel/demos.go?raw"

const toc: TocItem[] = [
  ["about", "About"],
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["sizes", "Sizes"],
  ["spacing", "Spacing"],
  ["orientation", "Orientation"],
  ["options", "Options"],
  ["api", "API"],
  ["events", "Events"],
  ["plugins", "Plugins"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function NumberSlide({ n, className = "size-64 text-4xl" }: { n: number; className?: string }) {
  return (
    <div className="p-1">
      <div className={`flex items-center justify-center rounded-xl border bg-card font-semibold ring-1 ring-foreground/10 ${className}`}>
        {n}
      </div>
    </div>
  )
}

function Arrow({ children, disabled = false }: { children: string; disabled?: boolean }) {
  return (
    <span
      className={`flex size-8 shrink-0 items-center justify-center rounded-full border bg-background text-muted-foreground ${disabled ? "opacity-50" : ""}`}
    >
      {children}
    </span>
  )
}

export function CarouselPage() {
  return (
    <DocsPage
      title="Carousel"
      description="A carousel with motion and swipe, drawn natively by MyGo."
      toc={toc}
      prev={{ title: "Card", to: "/docs/components/card" }}
      next={{ title: "Chart", to: "/docs/components/chart" }}
    >
      <Example
        id="demo"
        demo="carousel/demo"
        source={demoSrc}
        height={432}
        preview={
          <div className="flex items-center gap-3">
            <Arrow disabled>‹</Arrow>
            <NumberSlide n={1} />
            <Arrow>›</Arrow>
          </div>
        }
      />

      <DocHeading id="about">About</DocHeading>
      <p>
        The carousel draws its motion natively through MyGo — a clipped viewport whose
        slides glide between positions, in the shape of the{" "}
        <a href="https://www.embla-carousel.com/" target="_blank" rel="noreferrer">Embla Carousel</a>{" "}
        API the shadcn/ui component wraps.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import "github.com/mingslife/shadcn-mygo/components"`}
      />
      <CodeBlock
        lang="go"
        code={`index := ui.NewSignal(0)
p := components.CarouselProps{Index: index, Width: 260, Height: 260}
ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
    components.CarouselPrev(p, len(slides))
    components.Carousel(p, slides) // []func(), one per slide
    components.CarouselNext(p, len(slides))
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>Carousel</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Carousel
├── slides []func() (one per CarouselItem)
├── components.CarouselPrev
└── components.CarouselNext`}
      />

      <DocHeading id="sizes">Sizes</DocHeading>
      <p>
        Set <code>Props.Visible</code> to fit several slides per view, as the{" "}
        <code>basis-1/N</code> utility on <code>CarouselItem</code>; the arrows step one
        slide at a time.
      </p>
      <Example
        id="sizes-example"
        demo="carousel/size"
        source={sizeSrc}
        height={240}
        preview={
          <div className="flex items-center gap-3">
            <Arrow disabled>‹</Arrow>
            <div className="flex">
              <NumberSlide n={1} className="size-40 text-3xl" />
              <NumberSlide n={2} className="size-40 text-3xl" />
            </div>
            <Arrow>›</Arrow>
          </div>
        }
      />
      <CodeBlock
        lang="go"
        code={`// Two slides per view, as basis-1/2.
p := components.CarouselProps{Index: index, Width: 336, Height: 172, Visible: 2}`}
      />

      <DocHeading id="spacing">Spacing</DocHeading>
      <p>
        Pad each slide builder to leave gaps between items, as the{" "}
        <code>pl-[VALUE]</code> / <code>-ml-[VALUE]</code> pattern; three per view here.
      </p>
      <Example
        id="spacing-example"
        demo="carousel/spacing"
        source={sizeSrc}
        height={248}
        preview={
          <div className="flex items-center gap-3">
            <Arrow disabled>‹</Arrow>
            <div className="flex">
              <NumberSlide n={1} className="size-28 text-2xl" />
              <NumberSlide n={2} className="size-28 text-2xl" />
              <NumberSlide n={3} className="size-28 text-2xl" />
            </div>
            <Arrow>›</Arrow>
          </div>
        }
      />

      <DocHeading id="orientation">Orientation</DocHeading>
      <p>
        Set <code>Props.Vertical</code> to glide the slides top to bottom; the arrows point
        up and down.
      </p>
      <Example
        id="orientation-example"
        demo="carousel/orientation"
        source={orientationSrc}
        height={420}
        preview={
          <div className="flex flex-col items-center gap-3">
            <Arrow disabled>⌃</Arrow>
            <div className="flex flex-col">
              <NumberSlide n={1} className="h-32 w-64 text-3xl" />
              <NumberSlide n={2} className="h-32 w-64 text-3xl" />
            </div>
            <Arrow>⌄</Arrow>
          </div>
        }
      />
      <CodeBlock
        lang="go"
        code={`p := components.CarouselProps{Index: index, Width: 260, Height: 270, Visible: 2, Vertical: true}`}
      />

      <DocHeading id="options">Options</DocHeading>
      <p>
        Set <code>Props.Loop</code> to wrap the arrows past the ends, as{" "}
        <code>opts.loop</code>; the index wraps around instead of stopping.
      </p>
      <CodeBlock
        lang="go"
        code={`p := components.CarouselProps{Index: index, Loop: true}`}
      />

      <DocHeading id="api">API</DocHeading>
      <p>
        The caller&apos;s <code>Index</code> signal is the API state: read it with <code>.Get()</code> for the selected
        snap, as <code>api.selectedScrollSnap()</code>.
      </p>
      <Example
        id="api-example"
        demo="carousel/api"
        source={apiSrc}
        height={460}
        preview={
          <div className="flex flex-col items-center gap-2">
            <div className="flex items-center gap-3">
              <Arrow disabled>‹</Arrow>
              <NumberSlide n={1} />
              <Arrow>›</Arrow>
            </div>
            <p className="py-2 text-sm text-muted-foreground">Slide 1 of 5</p>
          </div>
        }
      />

      <DocHeading id="events">Events</DocHeading>
      <p>
        The arrows write to <code>Index</code>; react to a change with{" "}
        <code>ui.Watch</code> or <code>ui.Dynamic</code>, as without Embla&apos;s{" "}
        <code>select</code> event.
      </p>
      <CodeBlock
        lang="go"
        code={`ui.Watch(func() int { return index.Get() }, func(next, prev int) {
    // Do something on select.
})`}
      />

      <DocHeading id="plugins">Plugins</DocHeading>
      <p>
        Drive the index from a timer to autoplay, as the Autoplay plugin: step every 2 s
        with <code>ui.Current().After(d, fn)</code>, pausing while the pointer rests on the carousel.
      </p>
      <Example
        id="plugins-example"
        demo="carousel/plugin"
        source={pluginSrc}
        height={432}
        preview={
          <div className="flex items-center gap-3">
            <Arrow>‹</Arrow>
            <NumberSlide n={1} />
            <Arrow>›</Arrow>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the carousel in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>; the arrows swap sides and point the
        other way, as <code>opts.direction: &quot;rtl&quot;</code>.
      </p>
      <Example
        id="rtl-example"
        demo="carousel/rtl"
        source={rtlSrc}
        height={432}
        preview={
          <div dir="rtl" className="flex items-center gap-3">
            <Arrow disabled>›</Arrow>
            <NumberSlide n={1} className="size-64 text-4xl" />
            <Arrow>‹</Arrow>
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Carousel</h3>
      <p>
        The viewport: slides glide 300 ms between positions, clipped to the box. The index
        is kept in range.
      </p>
      <ApiTable
        rows={[
          ["Index", "*ui.Signal[int]", "—"],
          ["Width", "float32", "320"],
          ["Height", "float32", "180"],
          ["Visible", "int", "0 (1)"],
          ["Vertical", "bool", "false"],
          ["Loop", "bool", "false"],
          ["slides", "[]func()", "—"],
        ]}
      />
      <h3>CarouselPrev / CarouselNext</h3>
      <p>
        The round outline arrows, disabled at the ends (or wrapping with Loop); the second
        result reports a step.
      </p>
      <ApiTable
        rows={[
          ["p", "Props", "—"],
          ["n", "int (slide count)", "—"],
        ]}
      />
    </DocsPage>
  )
}
