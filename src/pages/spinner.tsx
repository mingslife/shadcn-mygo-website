import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/spinner/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["customization", "Customization"],
  ["size", "Size"],
  ["button", "Button"],
  ["badge", "Badge"],
  ["input-group", "Input Group"],
  ["empty", "Empty"],
  ["rtl", "RTL"],
]

// Spin is the default loader arc, sized by className (size-4 default).
function Spin({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" className={cn("size-4 animate-spin", className)} fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
      <path d="M21 12a9 9 0 1 1-6.219-8.56" />
    </svg>
  )
}

const Loader = () => (
  <svg viewBox="0 0 24 24" className="size-4 animate-spin" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    <path d="M12 2v4" /><path d="m16.2 7.8 2.9-2.9" /><path d="M18 12h4" /><path d="m16.2 16.2 2.9 2.9" /><path d="M12 18v4" /><path d="m4.9 19.1 2.9-2.9" /><path d="M2 12h4" /><path d="m4.9 4.9 2.9 2.9" />
  </svg>
)

function PaymentItem({ rtl = false }: { rtl?: boolean }) {
  return (
    <div dir={rtl ? "rtl" : undefined} className="flex w-full max-w-xs flex-col gap-4">
      <div className="flex items-center gap-2.5 rounded-2xl bg-muted/50 px-3 py-2.5 text-sm">
        <Spin />
        <span className="line-clamp-1 grow font-medium leading-snug">
          {rtl ? "جاري معالجة الدفع..." : "Processing payment..."}
        </span>
        <span className="shrink-0 tabular-nums">{rtl ? "١٠٠.٠٠ دولار" : "$100.00"}</span>
      </div>
    </div>
  )
}

// Btn is a disabled sm button with a leading spinner.
function Btn({ label, variant = "default" }: { label: string; variant?: "default" | "outline" | "secondary" }) {
  return (
    <button
      disabled
      className={cn(
        "inline-flex h-7 items-center gap-1.5 rounded-lg px-3 text-sm font-medium opacity-50",
        variant === "default" && "bg-primary text-primary-foreground",
        variant === "outline" && "border border-input bg-background",
        variant === "secondary" && "bg-secondary text-secondary-foreground"
      )}
    >
      <Spin />
      {label}
    </button>
  )
}

function Pill({ label, variant = "default" }: { label: string; variant?: "default" | "secondary" | "outline" }) {
  return (
    <span
      className={cn(
        "inline-flex h-5 items-center gap-1 rounded-full px-2 text-xs font-medium",
        variant === "default" && "bg-primary text-primary-foreground",
        variant === "secondary" && "bg-secondary text-secondary-foreground",
        variant === "outline" && "border border-border"
      )}
    >
      <Spin className="size-3" />
      {label}
    </span>
  )
}

export function SpinnerPage() {
  return (
    <DocsPage
      title="Spinner"
      description="An indicator that can be used to show a loading state."
      toc={toc}
      prev={{ title: "Slider", to: "/docs/components/slider" }}
      next={{ title: "Switch", to: "/docs/components/switch" }}
    >
      <Example id="demo" demo="spinner/demo" source={demoSrc} preview={<PaymentItem />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock lang="go" code={`components.Spinner(c)`} />

      <DocHeading id="customization">Customization</DocHeading>
      <p>
        Replace the default spinner icon with any other glyph by passing it to <code>SpinnerWith</code>.
      </p>
      <Example
        id="custom-example"
        demo="spinner/custom"
        source={demoSrc}
        preview={
          <div className="flex items-center gap-4">
            <Loader />
          </div>
        }
      />
      <CodeBlock
        lang="go"
        code={`// lucide's LoaderIcon instead of the default arc.
components.SpinnerWith(c, loaderIcon)`}
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Set <code>FontSize</code> to change the size of the spinner.
      </p>
      <Example
        id="size-example"
        demo="spinner/size"
        source={demoSrc}
        preview={
          <div className="flex items-center gap-6">
            <Spin className="size-3" />
            <Spin className="size-4" />
            <Spin className="size-6" />
            <Spin className="size-8" />
          </div>
        }
      />

      <DocHeading id="button">Button</DocHeading>
      <p>
        Set <code>Spinner</code> on a button to indicate a loading state; <code>SpinnerEnd</code> places it after the
        label.
      </p>
      <Example
        id="button-example"
        demo="spinner/button"
        source={demoSrc}
        height={320}
        preview={
          <div className="flex flex-col items-center gap-4">
            <Btn label="Loading..." />
            <Btn label="Please wait" variant="outline" />
            <Btn label="Processing" variant="secondary" />
          </div>
        }
      />

      <DocHeading id="badge">Badge</DocHeading>
      <p>
        Set <code>Spinner</code> on a badge to indicate a loading state; <code>SpinnerEnd</code> places it after the
        label.
      </p>
      <Example
        id="badge-example"
        demo="spinner/badge"
        source={demoSrc}
        preview={
          <div className="flex items-center gap-4">
            <Pill label="Syncing" />
            <Pill label="Updating" variant="secondary" />
            <Pill label="Processing" variant="outline" />
          </div>
        }
      />

      <DocHeading id="input-group">Input Group</DocHeading>
      <p>
        Place a spinner in an <code>End</code> or <code>BlockEnd</code> addon.
      </p>
      <Example
        id="input-group-example"
        demo="spinner/input-group"
        source={demoSrc}
        height={320}
        preview={
          <div className="flex w-full max-w-md flex-col gap-4">
            <div className="flex h-8 items-center justify-between rounded-[10px] border border-input bg-input/50 px-2.5 text-sm opacity-50">
              <span className="text-muted-foreground">Send a message...</span>
              <Spin className="text-muted-foreground" />
            </div>
            <div className="flex flex-col rounded-[10px] border border-input bg-input/50 opacity-50">
              <div className="min-h-16 px-2.5 py-2 text-sm text-muted-foreground">Send a message...</div>
              <div className="flex items-center gap-2 px-2.5 pt-1.5 pb-2 text-sm font-medium text-muted-foreground">
                <Spin />
                Validating...
                <span className="ml-auto inline-flex h-6 w-7 items-center justify-center rounded-[7px] bg-primary text-primary-foreground">
                  <svg viewBox="0 0 24 24" className="size-3.5" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="m5 12 7-7 7 7" /><path d="M12 19V5" /></svg>
                </span>
              </div>
            </div>
          </div>
        }
      />

      <DocHeading id="empty">Empty</DocHeading>
      <p>
        Place a spinner in the <code>EmptyMedia</code> slot to show a processing state.
      </p>
      <Example
        id="empty-example"
        demo="spinner/empty"
        source={demoSrc}
        height={360}
        preview={
          <div className="flex w-full flex-col items-center gap-4 rounded-2xl border border-dashed p-6">
            <div className="flex max-w-sm flex-col items-center gap-2 text-center">
              <span className="flex size-10 items-center justify-center rounded-lg bg-muted text-muted-foreground">
                <Spin />
              </span>
              <span className="text-lg font-medium">Processing your request</span>
              <span className="text-sm text-muted-foreground">
                Please wait while we process your request. Do not refresh the page.
              </span>
            </div>
            <button className="inline-flex h-7 items-center rounded-lg border border-input px-3 text-sm font-medium">
              Cancel
            </button>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the content in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example id="rtl-example" demo="spinner/rtl" source={demoSrc} preview={<PaymentItem rtl />} />
    </DocsPage>
  )
}