import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/skeleton/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["avatar", "Avatar"],
  ["card", "Card"],
  ["text", "Text"],
  ["form", "Form"],
  ["table", "Table"],
  ["rtl", "RTL"],
]

// Sk is the nova skeleton: an 8px-rounded muted box pulsing in a loop.
function Sk({ className }: { className?: string }) {
  return <div className={cn("animate-pulse rounded-lg bg-muted", className)} />
}

function Hero({ rtl = false }: { rtl?: boolean }) {
  return (
    <div dir={rtl ? "rtl" : undefined} className="flex items-center gap-4">
      <Sk className="size-12 rounded-full" />
      <div className="space-y-2">
        <Sk className="h-4 w-[250px]" />
        <Sk className="h-4 w-[200px]" />
      </div>
    </div>
  )
}

export function SkeletonPage() {
  return (
    <DocsPage
      title="Skeleton"
      description="Use to show a placeholder while content is loading."
      toc={toc}
      prev={{ title: "Sidebar", to: "/docs/components/sidebar" }}
      next={{ title: "Slider", to: "/docs/components/slider" }}
    >
      <Example id="demo" demo="skeleton/demo" source={demoSrc} preview={<Hero />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.Skeleton().Style(s.Height(20), s.Width(100), s.Radius(999))`}
      />

      <DocHeading id="avatar">Avatar</DocHeading>
      <Example
        id="avatar-example"
        demo="skeleton/avatar"
        source={demoSrc}
        preview={
          <div className="flex w-fit items-center gap-4">
            <Sk className="size-10 shrink-0 rounded-full" />
            <div className="grid gap-2">
              <Sk className="h-4 w-[150px]" />
              <Sk className="h-4 w-[100px]" />
            </div>
          </div>
        }
      />

      <DocHeading id="card">Card</DocHeading>
      <Example
        id="card-example"
        demo="skeleton/card"
        source={demoSrc}
        height={320}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-4 rounded-[14px] py-4 ring-1 ring-foreground/10">
            <div className="grid gap-1 px-4">
              <Sk className="h-4 w-2/3" />
              <Sk className="h-4 w-1/2" />
            </div>
            <div className="px-4">
              <Sk className="aspect-video w-full" />
            </div>
          </div>
        }
      />

      <DocHeading id="text">Text</DocHeading>
      <Example
        id="text-example"
        demo="skeleton/text"
        source={demoSrc}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-2">
            <Sk className="h-4 w-full" />
            <Sk className="h-4 w-full" />
            <Sk className="h-4 w-3/4" />
          </div>
        }
      />

      <DocHeading id="form">Form</DocHeading>
      <Example
        id="form-example"
        demo="skeleton/form"
        source={demoSrc}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-7">
            <div className="flex flex-col gap-3">
              <Sk className="h-4 w-20" />
              <Sk className="h-8 w-full" />
            </div>
            <div className="flex flex-col gap-3">
              <Sk className="h-4 w-24" />
              <Sk className="h-8 w-full" />
            </div>
            <Sk className="h-8 w-24" />
          </div>
        }
      />

      <DocHeading id="table">Table</DocHeading>
      <Example
        id="table-example"
        demo="skeleton/table"
        source={demoSrc}
        preview={
          <div className="flex w-full max-w-sm flex-col gap-2">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="flex gap-4">
                <Sk className="h-4 flex-1" />
                <Sk className="h-4 w-24" />
                <Sk className="h-4 w-20" />
              </div>
            ))}
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the placeholders in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support:
        the circle moves to the reading start and the lines align to the right.
      </p>
      <Example id="rtl-example" demo="skeleton/rtl" source={demoSrc} preview={<Hero rtl />} />
    </DocsPage>
  )
}