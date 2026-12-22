import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/togglegroup/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["outline", "Outline"],
  ["size", "Size"],
  ["spacing", "Spacing"],
  ["vertical", "Vertical"],
  ["disabled", "Disabled"],
  ["custom", "Custom"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
  ["changelog", "Changelog"],
]

const Bold = () => (
  <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    <path d="M6 12h9a4 4 0 0 1 0 8H7a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h7a4 4 0 0 1 0 8" />
  </svg>
)
const Italic = () => (
  <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    <line x1="19" x2="10" y1="4" y2="4" /><line x1="14" x2="5" y1="20" y2="20" /><line x1="15" x2="9" y1="4" y2="20" />
  </svg>
)
const Underline = () => (
  <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    <path d="M6 4v6a6 6 0 0 0 12 0V4" /><line x1="4" x2="20" y1="20" y2="20" />
  </svg>
)

// Tgl is the nova toggle-group item: 32px (28 sm, 36 lg), rounded-lg.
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
        "inline-flex shrink-0 items-center justify-center gap-1 whitespace-nowrap text-sm font-medium",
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

const positions = ["Top", "Bottom", "Left", "Right"]

export function ToggleGroupPage() {
  return (
    <DocsPage
      title="Toggle Group"
      description="A set of two-state buttons that can be toggled on or off."
      toc={toc}
      prev={{ title: "Toggle", to: "/docs/components/toggle" }}
      next={{ title: "Tooltip", to: "/docs/components/tooltip" }}
    >
      <Example
        id="demo"
        demo="toggle-group/demo"
        source={demoSrc}
        preview={
          <div className="flex items-center gap-2">
            <Tgl outline><Bold /></Tgl>
            <Tgl outline><Italic /></Tgl>
            <Tgl outline><Underline /></Tgl>
          </div>
        }
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`bold, italic, underline := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
components.ToggleGroup(components.ToggleGroupProps{}, func() {
    components.ToggleGroupItem(bold, "Toggle bold", boldIcon)
    components.ToggleGroupItem(italic, "Toggle italic", italicIcon)
    components.ToggleGroupItem(underline, "Toggle underline", underlineIcon)
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>ToggleGroup</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.ToggleGroup
├── components.ToggleGroupItem
└── components.ToggleGroupItem`}
      />
      <p>
        Items toggle their own signals. For single selection, derive each item&apos;s signal from one selected
        value and update it in the item&apos;s click handler.
      </p>

      <DocHeading id="outline">Outline</DocHeading>
      <p>
        Use <code>Variant: components.ToggleOutline</code> for an outline style.
      </p>
      <Example
        id="outline-example"
        demo="toggle-group/outline"
        source={demoSrc}
        preview={
          <div className="flex items-center gap-2">
            <Tgl outline pressed>All</Tgl>
            <Tgl outline>Missed</Tgl>
          </div>
        }
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Use the <code>Size</code> prop to change the size of the toggle group.
      </p>
      <Example
        id="sizes-example"
        demo="toggle-group/sizes"
        source={demoSrc}
        preview={
          <div className="flex flex-col gap-4">
            <div className="flex items-center gap-2">
              {positions.map((p, i) => (
                <Tgl key={p} outline size="sm" pressed={i === 0}>{p}</Tgl>
              ))}
            </div>
            <div className="flex items-center gap-2">
              {positions.map((p, i) => (
                <Tgl key={p} outline pressed={i === 0}>{p}</Tgl>
              ))}
            </div>
          </div>
        }
      />

      <DocHeading id="spacing">Spacing</DocHeading>
      <p>
        Use <code>Spacing</code> to set the gap between items in 4px units (default 2). <code>0</code> joins the items
        into one connected strip.
      </p>
      <Example
        id="spacing-example"
        demo="toggle-group/spacing"
        source={demoSrc}
        preview={
          <div className="flex items-center gap-2">
            {positions.map((p, i) => (
              <Tgl key={p} outline size="sm" pressed={i === 0}>{p}</Tgl>
            ))}
          </div>
        }
      />

      <DocHeading id="vertical">Vertical</DocHeading>
      <p>
        Use <code>Orientation: components.ToggleGroupVertical</code> for vertical toggle groups.
      </p>
      <Example
        id="vertical-example"
        demo="toggle-group/vertical"
        source={demoSrc}
        preview={
          <div className="flex flex-col items-stretch gap-1">
            <Tgl pressed><Bold /></Tgl>
            <Tgl pressed><Italic /></Tgl>
            <Tgl><Underline /></Tgl>
          </div>
        }
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> on the group to fade every item.
      </p>
      <Example
        id="disabled-example"
        demo="toggle-group/disabled"
        source={demoSrc}
        preview={
          <div className="flex items-center gap-2 opacity-50">
            <Tgl><Bold /></Tgl>
            <Tgl><Italic /></Tgl>
            <Tgl><Underline /></Tgl>
          </div>
        }
      />

      <DocHeading id="custom">Custom</DocHeading>
      <p>
        A custom toggle group: <code>ToggleGroupItemContent</code> builds any content inside the styled item — here
        font-weight specimens beneath a field label.
      </p>
      <Example
        id="custom-example"
        demo="toggle-group/font-weight"
        source={demoSrc}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-1.5">
            <span className="text-sm font-medium">Font Weight</span>
            <div className="flex items-center gap-2">
              {[
                ["font-light", "Light"],
                ["font-normal", "Normal"],
                ["font-medium", "Medium"],
                ["font-bold", "Bold"],
              ].map(([weight, label], i) => (
                <Tgl key={label} outline size="lg" pressed={i === 1} className="size-16 flex-col rounded-[14px]">
                  <span className={cn("text-2xl leading-none", weight)}>Aa</span>
                  <span className="text-xs font-normal text-muted-foreground">{label}</span>
                </Tgl>
              ))}
            </div>
            <span className="text-sm text-muted-foreground">
              Use <code className="rounded-md bg-muted px-1 py-0.5 font-mono">font-normal</code> to set the font weight.
            </span>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the group in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example
        id="rtl-example"
        demo="toggle-group/rtl"
        source={demoSrc}
        preview={
          <div dir="rtl" className="flex items-center gap-2">
            <Tgl outline pressed>قائمة</Tgl>
            <Tgl outline>شبكة</Tgl>
            <Tgl outline>بطاقات</Tgl>
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>ToggleGroup</h3>
      <p>
        <code>ToggleGroup(ToggleGroupProps, content func()) ui.Element</code> lays the items built in content with
        the shared variant, size and spacing.
      </p>
      <ApiTable
        rows={[
          ["Variant", "ToggleDefault | ToggleOutline", "ToggleDefault"],
          ["Size", "SizeDefault | SizeSM | SizeLG", "SizeDefault (32px)"],
          ["Spacing", "*int (4px units)", "nil (2 = 8px); 0 connects"],
          ["Orientation", "Horizontal | Vertical", "Horizontal"],
          ["Disabled", "bool", "false"],
        ]}
      />
      <h3>ToggleGroupItem / ToggleGroupItemContent</h3>
      <p>
        <code>ToggleGroupItem(on *ui.Signal[bool], label string, icon *ui.SVG)</code> draws one toggle;{" "}
        <code>ToggleGroupItemContent(on, content func())</code> takes custom content. The <code>label</code>
        names icon-only items for assistive technology.
      </p>

      <DocHeading id="changelog">Changelog</DocHeading>
      <h3>2026-05-17 Default Spacing</h3>
      <p>
        Changed the default <code>Spacing</code> from <code>0</code> to <code>2</code> so toggle groups render with
        space between items by default. Use a spacing of <code>0</code> for connected items.
      </p>
    </DocsPage>
  )
}