import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/toggle/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["outline", "Outline"],
  ["with-text", "With Text"],
  ["size", "Size"],
  ["disabled", "Disabled"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

const Bookmark = ({ filled = false, className }: { filled?: boolean; className?: string }) => (
  <svg viewBox="0 0 24 24" className={cn("size-4", className)} fill={filled ? "currentColor" : "none"} stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    <path d="m19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z" />
  </svg>
)

const Italic = () => (
  <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    <line x1="19" x2="10" y1="4" y2="4" /><line x1="14" x2="5" y1="20" y2="20" /><line x1="15" x2="9" y1="4" y2="20" />
  </svg>
)

const Bold = () => (
  <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    <path d="M6 12h9a4 4 0 0 1 0 8H7a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h7a4 4 0 0 1 0 8" />
  </svg>
)

// Tgl is the nova toggle: 32px (28 sm, 36 lg), rounded-lg, medium label.
function Tgl({
  children,
  outline = false,
  size = "default",
  disabled = false,
  pressed = false,
  className,
}: {
  children: React.ReactNode
  outline?: boolean
  size?: "sm" | "default" | "lg"
  disabled?: boolean
  pressed?: boolean
  className?: string
}) {
  return (
    <button
      aria-pressed={pressed}
      disabled={disabled}
      className={cn(
        "inline-flex items-center justify-center gap-1 whitespace-nowrap text-sm font-medium",
        size === "default" && "h-8 min-w-8 rounded-[10px] px-2.5",
        size === "sm" && "h-7 min-w-7 rounded-[8px] px-2.5 text-[0.8rem] [&_svg]:size-3.5",
        size === "lg" && "h-9 min-w-9 rounded-[10px] px-2.5",
        outline && "border border-input",
        pressed && "bg-muted",
        disabled && "opacity-50",
        className
      )}
    >
      {children}
    </button>
  )
}

export function TogglePage() {
  return (
    <DocsPage
      title="Toggle"
      description="A two-state button that can be either on or off."
      toc={toc}
      prev={{ title: "Toast", to: "/docs/components/toast" }}
      next={{ title: "Toggle Group", to: "/docs/components/toggle-group" }}
    >
      <Example
        id="demo"
        demo="toggle/demo"
        source={demoSrc}
        preview={
          <Tgl outline size="sm" className="pl-1.5">
            <Bookmark /> Bookmark
          </Tgl>
        }
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`on := ui.NewSignal(false)
components.Toggle(on, "Toggle", components.ToggleProps{})`}
      />

      <DocHeading id="outline">Outline</DocHeading>
      <p>
        Use <code>Variant: components.ToggleOutline</code> for an outline style.
      </p>
      <Example
        id="outline-example"
        demo="toggle/outline"
        source={demoSrc}
        preview={
          <div className="flex flex-wrap items-center gap-2">
            <Tgl outline className="pl-2"><Italic /> Italic</Tgl>
            <Tgl outline className="pl-2"><Bold /> Bold</Tgl>
          </div>
        }
      />

      <DocHeading id="with-text">With Text</DocHeading>
      <Example
        id="text-example"
        demo="toggle/text"
        source={demoSrc}
        preview={
          <Tgl className="pl-2"><Italic /> Italic</Tgl>
        }
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Use the <code>Size</code> prop to change the size of the toggle.
      </p>
      <Example
        id="sizes-example"
        demo="toggle/sizes"
        source={demoSrc}
        preview={
          <div className="flex flex-wrap items-center gap-2">
            <Tgl outline size="sm">Small</Tgl>
            <Tgl outline>Default</Tgl>
            <Tgl outline size="lg">Large</Tgl>
          </div>
        }
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <Example
        id="disabled-example"
        demo="toggle/disabled"
        source={demoSrc}
        preview={
          <div className="flex flex-wrap items-center gap-2">
            <Tgl disabled>Disabled</Tgl>
            <Tgl outline disabled>Disabled</Tgl>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the toggle in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support: the
        icon moves to the reading start. <code>IconOn</code> swaps in the filled bookmark while pressed.
      </p>
      <Example
        id="rtl-example"
        demo="toggle/rtl"
        source={demoSrc}
        preview={
          <div dir="rtl">
            <Tgl outline size="sm" className="pl-1.5">
              <Bookmark /> إشارة مرجعية
            </Tgl>
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Toggle</h3>
      <p>
        <code>Toggle(on *ui.Signal[bool], label string, ToggleProps) ui.Element</code> draws the button toggling{" "}
        <code>on</code>; read the signal to render the pressed state.
      </p>
      <ApiTable
        rows={[
          ["Variant", "ToggleDefault | ToggleOutline", "ToggleDefault"],
          ["Size", "SizeDefault | SizeSM | SizeLG", "SizeDefault (32px)"],
          ["Icon", "*ui.SVG", "nil"],
          ["IconOn", "*ui.SVG", "nil (icon while pressed)"],
          ["Disabled", "bool", "false"],
          ["Title", "string", `""`],
        ]}
      />
    </DocsPage>
  )
}