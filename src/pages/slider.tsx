import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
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

export function SliderPage() {
  return (
    <DocsPage
      title="Slider"
      description="An input where the user selects a value from within a given range."
      toc={toc}
      prev={{ title: "Skeleton", to: "/docs/components/skeleton" }}
      next={{ title: "Spinner", to: "/docs/components/spinner" }}
    >
      <Example id="demo" demo="slider/demo" source={demoSrc} />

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
      />

      <DocHeading id="multiple-thumbs">Multiple Thumbs</DocHeading>
      <p>
        Use <code>SliderMulti</code> with several values for multiple thumbs. A press moves the nearest thumb, which the
        arrows then step; moving a thumb past a neighbor pushes it.
      </p>
      <p>
        Currently, the thumbs share one focusable slider. Keyboard and assistive technology users cannot select a
        different thumb without a pointer.
      </p>
      <Example
        id="multiple-example"
        demo="slider/multiple"
        source={demoSrc}
      />

      <DocHeading id="vertical">Vertical</DocHeading>
      <p>
        Set <code>Vertical</code> for a vertical slider and give it a height: lo sits at the bottom.
      </p>
      <Example
        id="vertical-example"
        demo="slider/vertical"
        source={demoSrc}
      />

      <DocHeading id="controlled">Controlled</DocHeading>
      <p>
        The values signal is the source of truth: read it back, as the temperature readout beside the label.
      </p>
      <Example
        id="controlled-example"
        demo="slider/controlled"
        source={demoSrc}
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> to fade the slider and stop it responding.
      </p>
      <Example
        id="disabled-example"
        demo="slider/disabled"
        source={demoSrc}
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
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Slider</h3>
      <p>
        <code>Slider(value *ui.Signal[float64], lo, hi float64, SliderProps) ui.Element</code> draws one thumb; dragging and the
        arrows update the signal. Width (or Height when vertical) comes from the caller.
      </p>
      <h3>SliderMulti</h3>
      <p>
        <code>SliderMulti(values *ui.Signal[[]float64], lo, hi float64, SliderProps) ui.Element</code> draws several thumbs, the indicator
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