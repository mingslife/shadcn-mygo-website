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

function Bar({ value, className }: { value: number; className?: string }) {
  return (
    <div className={`h-1 w-full overflow-hidden rounded-full bg-muted ${className ?? ""}`}>
      <div className="h-full bg-primary transition-all" style={{ width: `${value}%` }} />
    </div>
  )
}

function SliderPreview({ value }: { value: number }) {
  return (
    <div className="relative h-5 w-full">
      <div className="absolute top-1/2 h-1 w-full -translate-y-1/2 rounded-full bg-muted" />
      <div
        className="absolute top-1/2 h-1 -translate-y-1/2 rounded-full bg-primary"
        style={{ width: `calc(8px + (100% - 16px) * ${value / 100})` }}
      />
      <span
        className="absolute top-1/2 size-4 -translate-x-1/2 -translate-y-1/2 rounded-full border border-primary bg-background"
        style={{ left: `calc(8px + (100% - 16px) * ${value / 100})` }}
      />
    </div>
  )
}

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
        height={160}
        preview={
          <div className="w-[60%]">
            <Bar value={66} />
          </div>
        }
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
        height={160}
        preview={
          <div className="flex w-full max-w-sm flex-col gap-3">
            <div className="flex items-center text-sm">
              <span className="font-medium">Upload progress</span>
              <span className="ms-auto text-muted-foreground tabular-nums">56%</span>
            </div>
            <Bar value={56} />
          </div>
        }
      />

      <DocHeading id="controlled">Controlled</DocHeading>
      <p>A progress bar that can be controlled by a slider.</p>
      <Example
        id="controlled-example"
        demo="progress/controlled"
        source={demoSrc}
        height={200}
        preview={
          <div className="flex w-full max-w-sm flex-col gap-4">
            <Bar value={50} />
            <SliderPreview value={50} />
          </div>
        }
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
        height={160}
        preview={
          <div dir="rtl" className="flex w-full max-w-sm flex-col gap-3">
            <div className="flex items-center text-sm">
              <span className="font-medium">تقدم الرفع</span>
              <span className="ms-auto text-muted-foreground tabular-nums">٥٦%</span>
            </div>
            <Bar value={56} />
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Progress</h3>
      <p>
        <code>Progress(value float64) ui.Element</code> draws the bar at <code>value</code> percent, animating as the
        value moves. Width comes from the caller (<code>s.Fill</code> or <code>s.Width</code>); the track is 4 DIPs tall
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
