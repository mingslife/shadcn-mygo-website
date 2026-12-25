import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/progress/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["label", "Label"],
  ["controlled", "Controlled"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function ProgressPage() {
  return (
    <DocsPage
      title="Progress"
      description="Displays an indicator showing the completion progress of a task, typically displayed as a progress bar."
      toc={toc}
      prev={{ title: "Popover", to: "/docs/components/popover" }}
      next={{ title: "Questionnaire", to: "/docs/components/questionnaire" }}
    >
      <Example
        id="demo"
        demo="progress/demo"
        source={demoSrc}

      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock lang="go" code={`components.Progress(33).Style(s.Width(384))`} />

      <DocHeading id="composition">Composition</DocHeading>
      <h3>With label and value</h3>
      <p>
        Use <code>Label</code> and <code>ShowValue</code> to add a label and value display above the bar.
      </p>
      <CodeBlock
        lang="go"
        code={`components.ProgressWith(56, components.ProgressProps{
    Label:     "Upload progress",
    ShowValue: true,
}).Style(s.Width(384))`}
      />
      <CodeBlock
        lang="text"
        code={`components.Progress / ProgressWith
├── Label   (Props.Label)
├── Value   (Props.ShowValue / ValueText)
└── Track
    └── Indicator`}
      />

      <DocHeading id="label">Label</DocHeading>
      <p>
        Use <code>Label</code> and <code>ShowValue</code> to add a label and value display.
      </p>
      <Example
        id="label-example"
        demo="progress/label"
        source={demoSrc}
      />

      <DocHeading id="controlled">Controlled</DocHeading>
      <p>A progress bar that can be controlled by a slider.</p>
      <Example
        id="controlled-example"
        demo="progress/controlled"
        source={demoSrc}

      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the progress in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support. The
        bar fills from the right, and the label row flips sides.
      </p>
      <Example
        id="rtl-example"
        demo="progress/rtl"
        source={demoSrc}

      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Progress</h3>
      <p>
        <code>Progress(value float64) ui.Element</code> draws the bar at <code>value</code> percent.
        Width comes from the caller (<code>s.Fill</code> or <code>s.Width</code>); the track is 4 DIPs tall
        and reports its range to assistive technology.
      </p>
      <ApiTable
        rows={[
          ["value", "float64 (0..100)", "—"],
        ]}
      />
      <h3>ProgressWith</h3>
      <p>
        <code>ProgressWith(value, ProgressProps) ui.Element</code> draws the bar with a label row above it: the label
        at the start and the percentage at the end.
      </p>
      <ApiTable
        rows={[
          ["value", "float64 (0..100)", "—"],
          ["Label", "string", `""`],
          ["ShowValue", "bool", "false"],
          ["ValueText", "string", `""`],
        ]}
      />
    </DocsPage>
  )
}
