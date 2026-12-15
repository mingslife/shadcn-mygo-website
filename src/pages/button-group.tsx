import { ArrowLeft, AudioLines, Ellipsis, Minus, Plus } from "lucide-react"
import { Button } from "@/components/ui/button"
import { ButtonGroup, ButtonGroupSeparator } from "@/components/ui/button-group"
import { CodeBlock } from "@/components/code-block"
import { Example } from "@/components/example"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import demoSrc from "@catalog/buttongroup/demo.go?raw"
import orientationSrc from "@catalog/buttongroup/orientation.go?raw"
import sizeSrc from "@catalog/buttongroup/size.go?raw"
import nestedSrc from "@catalog/buttongroup/nested.go?raw"
import separatorSrc from "@catalog/buttongroup/separator.go?raw"
import splitSrc from "@catalog/buttongroup/split.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["accessibility", "Accessibility"],
  ["orientation", "Orientation"],
  ["size", "Size"],
  ["nested", "Nested"],
  ["separator", "Separator"],
  ["split", "Split"],
  ["api-reference", "API Reference"],
]

export function ButtonGroupPage() {
  return (
    <DocsPage
      title="Button Group"
      description="A container that groups related buttons together with consistent styling."
      toc={toc}
      prev={{ title: "Button", to: "/docs/components/button" }}
      next={{ title: "Calendar", to: "/docs/components/calendar" }}
    >
      <Example
        id="demo"
        demo="button-group/demo"
        source={demoSrc}
        height={260}
        preview={
          <ButtonGroup aria-label="Message actions">
            <ButtonGroup>
              <Button variant="outline" size="icon" aria-label="Go Back">
                <ArrowLeft />
              </Button>
            </ButtonGroup>
            <ButtonGroup>
              <Button variant="outline">Archive</Button>
              <Button variant="outline">Report</Button>
            </ButtonGroup>
            <ButtonGroup>
              <Button variant="outline">Snooze</Button>
              <Button variant="outline" size="icon" aria-label="More Options">
                <Ellipsis />
              </Button>
            </ButtonGroup>
          </ButtonGroup>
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
    items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)} // true = Outline
    components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
        components.ButtonGroupStyleItem(c, components.Button(c, "Button 1", components.ButtonProps{Variant: components.ButtonOutline}), 0, components.ButtonGroupHorizontal, items)
        components.ButtonGroupStyleItem(c, components.Button(c, "Button 2", components.ButtonProps{Variant: components.ButtonOutline}), 1, components.ButtonGroupHorizontal, items)
    })
}`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        The group is declared up front: one <code>components.ButtonGroupItem</code> per child, then
        the children in the same order, each wrapped with{" "}
        <code>components.ButtonGroupStyleItem</code>.
      </p>
      <CodeBlock
        lang="text"
        code={`components.ButtonGroup
├── components.ButtonGroupButton (or any styled element)
├── components.ButtonGroupSeparator
└── components.ButtonGroupText`}
      />

      <DocHeading id="accessibility">Accessibility</DocHeading>
      <ul>
        <li>The group is exposed with the group role.</li>
        <li>Use Tab to navigate between the buttons in the group.</li>
        <li>
          Set <code>Props.Title</code> to label the group (aria-label).
        </li>
      </ul>

      <DocHeading id="orientation">Orientation</DocHeading>
      <p>
        Set <code>Props.Orientation</code> to change the button group layout.
      </p>
      <Example
        id="orientation-example"
        demo="button-group/orientation"
        source={orientationSrc}
        preview={
          <ButtonGroup orientation="vertical" aria-label="Media controls">
            <Button variant="outline" size="icon" aria-label="Zoom in">
              <Plus />
            </Button>
            <Button variant="outline" size="icon" aria-label="Zoom out">
              <Minus />
            </Button>
          </ButtonGroup>
        }
      />
      <DocHeading id="size">Size</DocHeading>
      <p>
        Control the size of buttons using the <code>Size</code> field on individual buttons.
      </p>
      <Example
        id="size-example"
        demo="button-group/size"
        source={sizeSrc}
        height={300}
        preview={
          <div className="flex flex-col items-start gap-8">
            {(["sm", "default", "lg"] as const).map((size, i) => (
              <ButtonGroup key={size}>
                <Button variant="outline" size={size}>{["Small", "Default", "Large"][i]}</Button>
                <Button variant="outline" size={size}>Button</Button>
                <Button variant="outline" size={size}>Group</Button>
                <Button
                  variant="outline"
                  size={size === "sm" ? "icon-sm" : size === "lg" ? "icon-lg" : "icon"}
                  aria-label="Add"
                >
                  <Plus />
                </Button>
              </ButtonGroup>
            ))}
          </div>
        }
      />
      <DocHeading id="nested">Nested</DocHeading>
      <p>Nest groups to create button groups with spacing.</p>
      <Example
        id="nested-example"
        demo="button-group/nested"
        source={nestedSrc}
        preview={
          <ButtonGroup>
            <ButtonGroup>
              <Button variant="outline" size="icon" aria-label="Add">
                <Plus />
              </Button>
            </ButtonGroup>
            <ButtonGroup>
              <div className="flex h-9 w-60 items-center rounded-lg border border-input bg-transparent dark:bg-input/30">
                <input
                  placeholder="Send a message..."
                  className="h-full min-w-0 flex-1 bg-transparent px-2.5 text-sm outline-none placeholder:text-muted-foreground"
                />
                <span className="px-2 text-muted-foreground">
                  <AudioLines className="size-4" />
                </span>
              </div>
            </ButtonGroup>
          </ButtonGroup>
        }
      />
      <DocHeading id="separator">Separator</DocHeading>
      <p>
        <code>components.ButtonGroupSeparator</code> visually divides buttons within a group. Buttons with variant{" "}
        <code>Outline</code> do not need a separator since they have a border.
      </p>
      <Example
        id="separator-example"
        demo="button-group/separator"
        source={separatorSrc}
        preview={
          <ButtonGroup>
            <Button variant="secondary" size="sm">Copy</Button>
            <ButtonGroupSeparator />
            <Button variant="secondary" size="sm">Paste</Button>
          </ButtonGroup>
        }
      />
      <DocHeading id="split">Split</DocHeading>
      <p>Create a split button group by adding two buttons separated by a separator.</p>
      <Example
        id="split-example"
        demo="button-group/split"
        source={splitSrc}
        preview={
          <ButtonGroup>
            <Button variant="secondary">Button</Button>
            <ButtonGroupSeparator />
            <Button variant="secondary" size="icon" aria-label="Add">
              <Plus />
            </Button>
          </ButtonGroup>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Group</h3>
      <p>A container that groups related buttons together with consistent styling.</p>
      <ApiTable
        rows={[
          ["Orientation", "Horizontal | Vertical", "Horizontal"],
          ["Items", "[]Item", "nil"],
          ["Title", "string", '""'],
        ]}
      />
      <h3>Item</h3>
      <ApiTable
        rows={[
          ["Kind", "ButtonItem | TextItem | GroupItem", "ButtonItem"],
          ["Bordered", "bool", "false"],
        ]}
      />
      <h3>Separator</h3>
      <p>A rule dividing buttons within a group. Orientation names the rule&apos;s own direction.</p>
      <ApiTable rows={[["orientation", "Horizontal | Vertical", "Horizontal (pass Vertical in a row)"]]} />
      <h3>Text</h3>
      <p>A muted, bordered box displaying text within a button group.</p>
    </DocsPage>
  )
}
