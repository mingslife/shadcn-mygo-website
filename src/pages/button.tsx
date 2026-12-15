import { ArrowUp, CircleFadingArrowUp, GitBranch, GitFork, Loader2 } from "lucide-react"
import { Button } from "@/components/ui/button"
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
import disabledSrc from "@catalog/button/disabled.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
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
  ["disabled", "Disabled"],
  ["button-group", "Button Group"],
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
          <Button>
            Button <ArrowUp />
          </Button>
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

      <DocHeading id="size">Size</DocHeading>
      <p>
        Use the <code>Size</code> field to change the size of the button.
      </p>
      <Example
        id="size-example"
        demo="button/size"
        source={sizeSrc}
        preview={
          <div className="flex flex-wrap items-center justify-center gap-4">
            <Button size="xs">Extra Small</Button>
            <Button size="sm">Small</Button>
            <Button>Default</Button>
            <Button size="lg">Large</Button>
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
      <Example
        id="with-icon-example"
        demo="button/with-icon"
        source={withIconSrc}
        preview={
          <div className="flex items-center gap-4">
            <Button variant="outline" size="sm">
              <GitBranch /> New Branch
            </Button>
            <Button variant="outline" size="sm">
              Fork <GitFork />
            </Button>
          </div>
        }
      />
      <DocHeading id="rounded">Rounded</DocHeading>
      <p>Use a full radius to make the button rounded.</p>
      <Example
        id="rounded-example"
        demo="button/rounded"
        source={roundedSrc}
        preview={
          <Button className="rounded-full">
            Get Started <ArrowUp />
          </Button>
        }
      />
      <DocHeading id="disabled">Disabled</DocHeading>
      <Example
        id="disabled-example"
        demo="button/disabled"
        source={disabledSrc}
        preview={
          <Button disabled>
            <Loader2 className="animate-spin" /> Please wait
          </Button>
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
        height={220}
        preview={
          <div className="flex [&>button:first-child]:rounded-r-none [&>button:last-child]:rounded-l-none [&>button:last-child]:border-l-0">
            <Button variant="outline" size="sm">Archive</Button>
            <Button variant="outline" size="sm">Report</Button>
            <Button variant="outline" size="sm">Snooze</Button>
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
          ["Disabled", "bool", "false"],
          ["Title", "string", '""'],
        ]}
      />
    </DocsPage>
  )
}
