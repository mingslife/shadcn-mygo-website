import {
  ArrowLeft,
  ArrowRight,
  ArrowUp,
  ArrowUpRight,
  CircleFadingArrowUp,
  GitBranch,
  GitFork,
  Loader2,
  MoreHorizontal,
  Plus,
} from "lucide-react"
import { Button, buttonVariants } from "@/components/ui/button"
import { CodeBlock } from "@/components/code-block"
import { Example } from "@/components/example"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import demoSrc from "@catalog/button/demo.go?raw"
import defaultSrc from "@catalog/button/default.go?raw"
import outlineSrc from "@catalog/button/outline.go?raw"
import secondarySrc from "@catalog/button/secondary.go?raw"
import ghostSrc from "@catalog/button/ghost.go?raw"
import destructiveSrc from "@catalog/button/destructive.go?raw"
import linkSrc from "@catalog/button/link.go?raw"
import sizeSrc from "@catalog/button/size.go?raw"
import iconSrc from "@catalog/button/icon.go?raw"
import withIconSrc from "@catalog/button/withicon.go?raw"
import roundedSrc from "@catalog/button/rounded.go?raw"
import spinnerSrc from "@catalog/button/spinner.go?raw"
import groupSrc from "@catalog/buttongroup/demo.go?raw"
import renderSrc from "@catalog/button/render.go?raw"
import rtlSrc from "@catalog/button/rtl.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["cursor", "Cursor"],
  ["size", "Size"],
  ["default", "Default"],
  ["outline", "Outline"],
  ["secondary", "Secondary"],
  ["ghost", "Ghost"],
  ["destructive", "Destructive"],
  ["link", "Link"],
  ["icon", "Icon"],
  ["with-icon", "With Icon"],
  ["rounded", "Rounded"],
  ["spinner", "Spinner"],
  ["button-group", "Button Group"],
  ["as-link", "As Link"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function ButtonPage() {
  return (
    <DocsPage
      title="Button"
      description="Displays a button or a component that looks like a button."
      toc={toc}
      prev={{ title: "Bubble", to: "/docs/components/bubble" }}
      next={{ title: "Button Group", to: "/docs/components/button-group" }}
    >
      <Example
        id="demo"
        demo="button/demo"
        source={demoSrc}
        height={300}
        preview={
          <div className="flex flex-wrap items-center gap-2">
            <Button variant="outline">Button</Button>
            <Button variant="outline" size="icon" aria-label="Submit">
              <ArrowUp />
            </Button>
          </div>
        }
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

func view(c *ui.Context) {
    components.Button(c, "Button", components.ButtonProps{Variant: components.ButtonOutline})
}`}
      />

      <DocHeading id="cursor">Cursor</DocHeading>
      <p>
        Tailwind v4{" "}
        <a href="https://tailwindcss.com/docs/upgrade-guide#buttons-use-the-default-cursor">
          switched
        </a>{" "}
        from <code>cursor: pointer</code> to <code>cursor: default</code> for the button component.
        The Go <code>Button</code> keeps the pointer cursor on its own; for web buttons, add the
        following code to your CSS file:
      </p>
      <CodeBlock
        lang="css"
        code={`@layer base {
  button:not(:disabled),
  [role="button"]:not(:disabled) {
    cursor: pointer;
  }
}`}
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Use the <code>Size</code> field to change the size of the button.
      </p>
      <Example
        id="size-example"
        demo="button/size"
        source={sizeSrc}
        height={220}
        preview={
          <div className="flex flex-col items-start gap-8 sm:flex-row">
            {(
              [
                ["Extra Small", "xs", "icon-xs"],
                ["Small", "sm", "icon-sm"],
                ["Default", "default", "icon"],
                ["Large", "lg", "icon-lg"],
              ] as const
            ).map(([label, size, iconSize]) => (
              <div key={label} className="flex items-start gap-2">
                <Button size={size} variant="outline">
                  {label}
                </Button>
                <Button size={iconSize} aria-label="Submit" variant="outline">
                  <ArrowUpRight />
                </Button>
              </div>
            ))}
          </div>
        }
      />

      <DocHeading id="default">Default</DocHeading>
      <Example
        id="default-example"
        demo="button/default"
        source={defaultSrc}
        preview={<Button>Button</Button>}
      />

      <DocHeading id="outline">Outline</DocHeading>
      <Example
        id="outline-example"
        demo="button/outline"
        source={outlineSrc}
        preview={<Button variant="outline">Outline</Button>}
      />

      <DocHeading id="secondary">Secondary</DocHeading>
      <Example
        id="secondary-example"
        demo="button/secondary"
        source={secondarySrc}
        preview={<Button variant="secondary">Secondary</Button>}
      />

      <DocHeading id="ghost">Ghost</DocHeading>
      <Example
        id="ghost-example"
        demo="button/ghost"
        source={ghostSrc}
        preview={<Button variant="ghost">Ghost</Button>}
      />

      <DocHeading id="destructive">Destructive</DocHeading>
      <Example
        id="destructive-example"
        demo="button/destructive"
        source={destructiveSrc}
        preview={<Button variant="destructive">Destructive</Button>}
      />

      <DocHeading id="link">Link</DocHeading>
      <Example
        id="link-example"
        demo="button/link"
        source={linkSrc}
        preview={<Button variant="link">Link</Button>}
      />

      <DocHeading id="icon">Icon</DocHeading>
      <Example
        id="icon-example"
        demo="button/icon"
        source={iconSrc}
        preview={
          <Button variant="outline" size="icon" aria-label="Upgrade">
            <CircleFadingArrowUp />
          </Button>
        }
      />

      <DocHeading id="with-icon">With Icon</DocHeading>
      <p>
        Set <code>IconEnd</code> to place the icon after the label; the padding on the icon&apos;s
        side shrinks, as the <code>data-icon=&quot;inline-start&quot;</code> /{" "}
        <code>data-icon=&quot;inline-end&quot;</code> attributes do.
      </p>
      <Example
        id="with-icon-example"
        demo="button/with-icon"
        source={withIconSrc}
        preview={
          <div className="flex gap-2">
            <Button variant="outline">
              <GitBranch /> New Branch
            </Button>
            <Button variant="outline">
              Fork <GitFork />
            </Button>
          </div>
        }
      />

      <DocHeading id="rounded">Rounded</DocHeading>
      <p>
        Chain a full radius on the returned element to make the button rounded, as the{" "}
        <code>rounded-full</code> class does.
      </p>
      <Example
        id="rounded-example"
        demo="button/rounded"
        source={roundedSrc}
        preview={
          <div className="flex gap-2">
            <Button className="rounded-full">Get Started</Button>
            <Button variant="outline" size="icon" className="rounded-full" aria-label="Submit">
              <ArrowUp />
            </Button>
          </div>
        }
      />

      <DocHeading id="spinner">Spinner</DocHeading>
      <p>
        Set <code>Spinner</code> (or <code>SpinnerEnd</code>) to draw the rotating loading arc in
        the button&apos;s text color, as rendering a <code>&lt;Spinner /&gt;</code> inside the
        button does.
      </p>
      <Example
        id="spinner-example"
        demo="button/spinner"
        source={spinnerSrc}
        preview={
          <div className="flex gap-2">
            <Button variant="outline" disabled>
              <Loader2 className="animate-spin" /> Generating
            </Button>
            <Button variant="secondary" disabled>
              Downloading <Loader2 className="animate-spin" />
            </Button>
          </div>
        }
      />

      <DocHeading id="button-group">Button Group</DocHeading>
      <p>
        To create a button group, use the <code>buttongroup</code> package. See the{" "}
        <a href="/docs/components/button-group">Button Group</a> documentation for more details.
      </p>
      <Example
        id="button-group-example"
        demo="button-group/demo"
        source={groupSrc}
        height={500}
        preview={
          <div className="flex [&>div>button:first-child]:rounded-r-none [&>div>button:last-child]:rounded-l-none [&>div>button:last-child]:border-l-0">
            <div className="flex">
              <Button variant="outline" size="icon" aria-label="Go Back">
                <ArrowLeft />
              </Button>
            </div>
            <div className="flex">
              <Button variant="outline">Archive</Button>
              <Button variant="outline">Report</Button>
            </div>
            <div className="flex">
              <Button variant="outline">Snooze</Button>
              <Button variant="outline" size="icon" aria-label="More Options">
                <MoreHorizontal />
              </Button>
            </div>
          </div>
        }
      />

      <DocHeading id="as-link">As Link</DocHeading>
      <p>
        Set <code>Href</code> to open a url on click, as the <code>buttonVariants</code> helper
        makes a link look like a button. Keep real links semantic: style a plain anchor rather
        than forcing a button role onto it.
      </p>
      <Example
        id="as-link-example"
        demo="button/render"
        source={renderSrc}
        preview={
          <a href="#" className={buttonVariants({ variant: "secondary", size: "sm" })}>
            Login
          </a>
        }
      />
      <CodeBlock
        lang="go"
        code={`components.Button(c, "Login", components.ButtonProps{
	Variant: components.ButtonSecondary, Size: components.ButtonSizeSM,
	Href: "https://example.com/login",
})`}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the row in <code>direction.Provider</code> with{" "}
        <code>direction.RightToLeft</code>; the trailing icon points the way the reading goes, as{" "}
        <code>rtl:rotate-180</code> does.
      </p>
      <Example
        id="rtl-example"
        demo="button/rtl"
        source={rtlSrc}
        height={220}
        preview={
          <div className="flex flex-wrap items-center gap-2" dir="rtl">
            <Button variant="outline">زر</Button>
            <Button variant="destructive">حذف</Button>
            <Button variant="outline">
              إرسال <ArrowRight className="rtl:rotate-180" />
            </Button>
            <Button variant="outline" size="icon" aria-label="Add">
              <Plus />
            </Button>
            <Button variant="secondary" disabled>
              <Loader2 className="animate-spin" /> جاري التحميل
            </Button>
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Button</h3>
      <p>
        The <code>Button</code> function wraps MyGo&apos;s <code>ui.ButtonBase</code> with the shadcn
        variants and sizes. Events are per-frame queries on the returned element: <code>.Clicked()</code>.
      </p>
      <ApiTable
        rows={[
          ["Variant", "Default | Destructive | Outline | Secondary | Ghost | Link", "Default"],
          [
            "Size",
            "SizeDefault | SizeXS | SizeSM | SizeLG | SizeIcon | SizeIconXS | SizeIconSM | SizeIconLG",
            "SizeDefault",
          ],
          ["Icon", "*ui.SVG", "nil"],
          ["IconEnd", "bool", "false"],
          ["Spinner", "bool", "false"],
          ["SpinnerEnd", "bool", "false"],
          ["Disabled", "bool", "false"],
          ["Title", "string", '""'],
          ["Href", "string", '""'],
        ]}
      />
    </DocsPage>
  )
}