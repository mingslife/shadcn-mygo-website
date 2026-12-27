import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import modelSelectorSrc from "@catalog/aielements/modelselector.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
]

export function AIModelSelectorPage() {
  return (
    <DocsPage
      title="Model Selector"
      description="Two menus. One picks the model the agent runs, the other picks how hard it thinks."
      toc={toc}
      prev={{ title: "Message", to: "/docs/ai-elements/message" }}
      next={{ title: "Plan", to: "/docs/ai-elements/plan" }}
    >
      <Example
        id="demo"
        demo="ai-elements/model-selector-demo"
        source={modelSelectorSrc}
        height={260}
      />
      <p>
        Model Selector is two <a href="/docs/components/dropdown-menu">Dropdown Menu</a> menus inside an{" "}
        <a href="/docs/components/input-group">Input Group</a>. One picks the model the agent runs, grouped by
        provider; the other picks the reasoning effort.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        Model Selector is built with the <a href="/docs/components/dropdown-menu">Dropdown Menu</a> and{" "}
        <a href="/docs/components/input-group">Input Group</a> components.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`model := ui.NewSignal("gpt-5")
modelOpen := ui.NewSignal(false)
effort := ui.NewSignal("medium")
effortOpen := ui.NewSignal(false)

components.InputGroup(text, components.InputGroupProps{
    Textarea:    true,
    Placeholder: "Ask the agent to change your code...",
    BlockEnd: func() {
        components.DropdownMenu(components.Button("GPT-5", components.ButtonProps{
            Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Title: "Model",
        }), modelOpen, components.DropdownMenuProps{Width: 192}, func() {
            components.DropdownMenuLabel("OpenAI")
            components.DropdownMenuRadioItem("GPT-5",
                func() bool { return model.Get() == "gpt-5" },
                components.DropdownMenuItemProps{},
            ).OnClick(func() {
                model.Set("gpt-5")
                modelOpen.Set(false)
            })
            // GPT-5 mini, Anthropic models...
        })
        components.DropdownMenu(components.Button("Medium", components.ButtonProps{
            Variant: components.ButtonOutline, Size: components.ButtonSizeSM, Title: "Effort",
        }), effortOpen, components.DropdownMenuProps{Width: 144}, func() {
            components.DropdownMenuLabel("Effort")
            components.DropdownMenuRadioItem("Medium",
                func() bool { return effort.Get() == "medium" },
                components.DropdownMenuItemProps{},
            ).OnClick(func() {
                effort.Set("medium")
                effortOpen.Set(false)
            })
            // Low, High...
        })
        components.Button("", components.ButtonProps{
            Size: components.ButtonSizeIconSM, Icon: arrowUpIcon, Title: "Send",
        }).Style(s.Radius(999))
    },
})`}
      />
      <p>
        Put both menu triggers and the send button in the field's <code>BlockEnd</code> addon. The first menu trigger
        grows to push the menus and send button to the trailing edge.
      </p>
    </DocsPage>
  )
}
