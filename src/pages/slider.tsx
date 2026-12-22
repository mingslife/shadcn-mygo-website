import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/slider/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["range", "Range"],
  ["multiple-thumbs", "Multiple Thumbs"],
  ["vertical", "Vertical"],
  ["controlled", "Controlled"],
  ["disabled", "Disabled"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

// Track is the nova slider: a 4px muted track, a primary indicator, and
// 12px white thumbs with a ring-colored border. Positions are percentages
// of the thumb travel (edge aligned).
function Track({
  values,
  disabled = false,
  className,
}: {
  values: number[]
  disabled?: boolean
  className?: string
}) {
  const lo = Math.min(...values)
  const hi = Math.max(...values)
  const span = values.length > 1
  return (
    <div className={cn("relative h-5 w-full max-w-xs", disabled && "opacity-50", className)}>
      <div className="absolute top-1/2 h-1 w-full -translate-y-1/2 rounded-full bg-muted" />
      <div
        className="absolute top-1/2 h-1 -translate-y-1/2 rounded-full bg-primary"
        style={{ left: `calc(${span ? lo : 0}% )`, width: `${span ? hi - lo : hi}%` }}
      />
      {values.map((v, i) => (
        <span
          key={i}
          className="absolute top-1/2 size-3 -translate-x-1/2 -translate-y-1/2 rounded-full border border-ring bg-white"
          style={{ left: `${v}%` }}
        />
      ))}
    </div>
  )
}

function VTrack({ value }: { value: number }) {
  return (
    <div className="relative h-40 w-5">
      <div className="absolute left-1/2 h-full w-1 -translate-x-1/2 rounded-full bg-muted" />
      <div
        className="absolute bottom-0 left-1/2 w-1 -translate-x-1/2 rounded-full bg-primary"
        style={{ height: `${value}%` }}
      />
      <span
        className="absolute left-1/2 size-3 -translate-x-1/2 translate-y-1/2 rounded-full border border-ring bg-white"
        style={{ bottom: `${value}%` }}
      />
    </div>
  )
}

export function SliderPage() {
  return (
    <DocsPage
      title="Slider"
      description="An input where the user selects a value from within a given range."
      toc={toc}
      prev={{ title: "Skeleton", to: "/docs/components/skeleton" }}
      next={{ title: "Spinner", to: "/docs/components/spinner" }}
    >
      <Example id="demo" demo="slider/demo" source={demoSrc} preview={<Track values={[75]} />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`value := ui.NewSignal(33.0)
components.Slider(value, 0, 100, components.SliderProps{Step: 1}).Style(s.Width(320))`}
      />

      <DocHeading id="range">Range</DocHeading>
      <p>
        Use <code>SliderMulti</code> with two values for a range slider: the indicator spans them.
      </p>
      <Example
        id="range-example"
        demo="slider/range"
        source={demoSrc}
        preview={<Track values={[25, 50]} />}
      />

      <DocHeading id="multiple-thumbs">Multiple Thumbs</DocHeading>
      <p>
        Use <code>SliderMulti</code> with several values for multiple thumbs. A press moves the nearest thumb, which the
        arrows then step; thumbs stay between their neighbors.
      </p>
      <Example
        id="multiple-example"
        demo="slider/multiple"
        source={demoSrc}
        preview={<Track values={[10, 20, 70]} />}
      />

      <DocHeading id="vertical">Vertical</DocHeading>
      <p>
        Set <code>Vertical</code> for a vertical slider and give it a height: lo sits at the bottom.
      </p>
      <Example
        id="vertical-example"
        demo="slider/vertical"
        source={demoSrc}
        preview={
          <div className="flex items-center justify-center gap-6">
            <VTrack value={50} />
            <VTrack value={25} />
          </div>
        }
      />

      <DocHeading id="controlled">Controlled</DocHeading>
      <p>
        The values signal is the source of truth: read it back, as the temperature readout beside the label.
      </p>
      <Example
        id="controlled-example"
        demo="slider/controlled"
        source={demoSrc}
        preview={
          <div className="grid w-full max-w-xs gap-3">
            <div className="flex items-center justify-between gap-2">
              <span className="text-sm font-medium">Temperature</span>
              <span className="text-sm text-muted-foreground">0.3, 0.7</span>
            </div>
            <Track values={[30, 70]} className="max-w-none" />
          </div>
        }
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> to fade the slider and stop it responding.
      </p>
      <Example
        id="disabled-example"
        demo="slider/disabled"
        source={demoSrc}
        preview={<Track values={[50]} disabled />}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the slider in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support: lo
        sits at the right and the fill runs from the right.
      </p>
      <Example
        id="rtl-example"
        demo="slider/rtl"
        source={demoSrc}
        preview={
          <div dir="rtl" className="relative h-5 w-full max-w-xs">
            <div className="absolute top-1/2 h-1 w-full -translate-y-1/2 rounded-full bg-muted" />
            <div className="absolute top-1/2 right-0 h-1 w-3/4 -translate-y-1/2 rounded-full bg-primary" />
            <span className="absolute top-1/2 right-3/4 size-3 translate-x-1/2 -translate-y-1/2 rounded-full border border-ring bg-white" />
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Slider</h3>
      <p>
        <code>Slider(value *ui.Signal[float64], lo, hi float64, SliderProps) ui.Element</code> draws one thumb; dragging and the
        arrows set the value and <code>Changed</code> reports it. Width (or Height when vertical) comes from the caller.
      </p>
      <h3>SliderMulti</h3>
      <p>
        <code>SliderMulti(values *[]float64, lo, hi float64, SliderProps)</code> draws several thumbs, the indicator
        spanning the outer ones. A press takes the nearest thumb; the arrows step it.
      </p>
      <ApiTable
        rows={[
          ["Step", "float64", "0 (a hundredth of the range)"],
          ["Vertical", "bool", "false (Slider only)"],
          ["Disabled", "bool", "false"],
          ["Title", "string", `""`],
        ]}
      />
    </DocsPage>
  )
}