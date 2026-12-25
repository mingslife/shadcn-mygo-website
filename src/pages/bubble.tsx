import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/bubble/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["features", "Features"],
  ["variants", "Variants"],
  ["alignment", "Alignment"],
  ["bubble-group", "Bubble Group"],
  ["links-and-buttons", "Links and Buttons"],
  ["reactions", "Reactions"],
  ["show-more--collapsible", "Show More / Collapsible"],
  ["tooltip", "Tooltip"],
  ["popover", "Popover"],
  ["accessibility", "Accessibility"],
  ["api-reference", "API Reference"],
]

export function BubblePage() {
  return (
    <DocsPage
      title="Bubble"
      description="Displays conversational content in a message bubble. Supports variants, alignment, grouping, reactions, and collapsible content."
      toc={toc}
      prev={{ title: "Breadcrumb", to: "/docs/components/breadcrumb" }}
      next={{ title: "Button", to: "/docs/components/button" }}
    >
      <Example
        id="demo"
        demo="bubble/demo"
        source={demoSrc}
        height={450}
        align="start"
      />
      <p>
        The <code>Bubble</code> component displays framed conversational content. Use it for chat
        text, short structured output, quoted replies, suggestions, and reactions.
      </p>
      <p>
        For full-featured chat interfaces, use the <a href="/docs/components/message">Message</a>{" "}
        component. <code>Bubble</code> is intentionally scoped to the bubble surface. Place avatars,
        names, timestamps, metadata, and message-level actions in <code>Message</code>.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import "github.com/mingslife/shadcn-mygo/components"

components.Bubble(components.BubbleProps{Reactions: "👍"},
	"I checked the registry output and removed the stale route.")`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use the following composition to build a bubble:</p>
      <CodeBlock
        lang="text"
        code={`Bubble
├── Content (text or Content func)
└── Reactions (emoji row or ReactionsContent func)`}
      />
      <p>
        Use <code>BubbleGroup</code> to group consecutive bubbles from the same sender:
      </p>
      <CodeBlock
        lang="text"
        code={`BubbleGroup
├── Bubble
│   └── Content
└── Bubble
    └── Content`}
      />

      <DocHeading id="features">Features</DocHeading>
      <ul>
        <li>Seven visual variants, from a strong primary bubble to unframed ghost content</li>
        <li>Start and end alignment for sender and receiver bubbles</li>
        <li>Reactions that anchor to the bubble edge with configurable side and alignment</li>
        <li>Bubbles size to their content, up to 80% of the container width</li>
        <li>Interactive content via Interactive and Href for link and button bubbles</li>
        <li>Customizable styling through the theme tokens on every part</li>
      </ul>

      <DocHeading id="variants">Variants</DocHeading>
      <p>
        Use <code>Variant</code> to change the visual treatment of the bubble.
      </p>
      <Example
        id="variants-example"
        demo="bubble/variants"
        source={demoSrc}
        height={880}
        align="start"
      />
      <table>
        <thead>
          <tr>
            <th>Variant</th>
            <th>Description</th>
          </tr>
        </thead>
        <tbody>
          <tr><td><code>Default</code></td><td>A strong primary bubble, usually for the current user.</td></tr>
          <tr><td><code>Secondary</code></td><td>The standard neutral bubble for conversation content.</td></tr>
          <tr><td><code>Muted</code></td><td>A lower-emphasis bubble for quiet supporting content.</td></tr>
          <tr><td><code>Tinted</code></td><td>A subtle primary-tinted bubble.</td></tr>
          <tr><td><code>Outline</code></td><td>A bordered bubble for secondary or rich content.</td></tr>
          <tr><td><code>Ghost</code></td><td>Unframed content for assistant text or rich content.</td></tr>
          <tr><td><code>Destructive</code></td><td>A destructive bubble for error or failed actions.</td></tr>
        </tbody>
      </table>
      <p>
        A bubble sizes to its content, up to 80% of the container width. The <code>Ghost</code>{" "}
        variant removes the max-width so assistant text and rich content can span the full row.
      </p>

      <DocHeading id="alignment">Alignment</DocHeading>
      <p>
        Use <code>Align</code> on <code>Bubble</code> to align the bubble to the start or end of the
        conversation.
      </p>
      <Example
        id="alignment-example"
        demo="bubble/alignment"
        source={demoSrc}
        height={220}
        align="start"
      />
      <table>
        <thead>
          <tr>
            <th>Align</th>
            <th>Description</th>
          </tr>
        </thead>
        <tbody>
          <tr><td><code>Start</code></td><td>Align the bubble to the start of the conversation.</td></tr>
          <tr><td><code>End</code></td><td>Align the bubble to the end of the conversation.</td></tr>
        </tbody>
      </table>
      <p>
        <strong>Note:</strong> When building chat interfaces, you probably want to use alignment on
        the <code>Message</code> component itself, not the <code>Bubble</code> component.
      </p>

      <DocHeading id="bubble-group">Bubble Group</DocHeading>
      <p>
        Use <code>BubbleGroup</code> to group consecutive bubbles from the same sender. Note the{" "}
        <code>Align</code> prop should be set on the <code>Bubble</code> itself, not the group.
      </p>
      <Example
        id="group-example"
        demo="bubble/group"
        source={demoSrc}
        height={360}
        align="start"
      />

      <DocHeading id="links-and-buttons">Links and Buttons</DocHeading>
      <p>
        You can turn a bubble into a link or button with <code>Interactive</code> (reporting the
        click) or <code>Href</code> (opening a url), as the <code>render</code> prop on{" "}
        <code>BubbleContent</code>.
      </p>
      <Example
        id="link-button-example"
        demo="bubble/link-button"
        source={demoSrc}
        height={300}
        align="start"
      />
      <CodeBlock
        lang="go"
        code={`components.Bubble(components.BubbleProps{
	Variant: components.BubbleMuted, Interactive: true,
}, "Click here")`}
      />

      <DocHeading id="reactions">Reactions</DocHeading>
      <p>
        Use <code>Reactions</code> for an emoji row, or <code>ReactionsContent</code> for quick
        action buttons. <code>ReactionsSide</code> and <code>ReactionsAlign</code> position the row —
        it anchors to the bottom-end corner by default, and <code>BubbleTop</code> moves it to the
        upper edge. Reactions overlap the bubble edge, so leave vertical space between rows — the
        examples use a larger gap for this reason.
      </p>
      <Example
        id="reactions-example"
        demo="bubble/reactions"
        source={demoSrc}
        height={480}
        align="start"
      />

      <DocHeading id="show-more--collapsible">Show More / Collapsible</DocHeading>
      <p>
        Long bubble content can be composed with <code>Content</code> and a{" "}
        <a href="/docs/components/collapsible">Collapsible</a>-style trigger to allow for a show more
        or show less interaction.
      </p>
      <Example
        id="collapsible-example"
        demo="bubble/collapsible"
        source={demoSrc}
        height={560}
        align="start"
      />

      <DocHeading id="tooltip">Tooltip</DocHeading>
      <p>
        Wrap a reaction trigger in a <a href="/docs/components/tooltip">Tooltip</a> to reveal
        metadata on hover, such as when a message was read.
      </p>
      <Example
        id="tooltip-example"
        demo="bubble/tooltip"
        source={demoSrc}
        height={200}
        align="start"
      />

      <DocHeading id="popover">Popover</DocHeading>
      <p>
        Pair a bubble with a <a href="/docs/components/popover">Popover</a> to surface more
        information on demand, such as the full error message for a failed action.
      </p>
      <Example
        id="popover-example"
        demo="bubble/popover"
        source={demoSrc}
        height={200}
        align="start"
      />

      <DocHeading id="accessibility">Accessibility</DocHeading>
      <p>
        <code>Bubble</code> renders the presentational message surface. Keep conversation-level
        semantics on the surrounding container and follow the guidelines below.
      </p>
      <h3>Labeling Reactions</h3>
      <p>
        Reactions render as a row of emoji. Group the row as a single image with a descriptive label
        so it announces once; the Go row takes a <code>Label</code> for assistive technology.
      </p>
      <CodeBlock
        lang="go"
        code={`components.Bubble(components.BubbleProps{
	Reactions: "👍 🔥 +8",
}, "Shipping it.")`}
      />
      <p>
        When reactions are interactive, render buttons via <code>ReactionsContent</code> and give
        icon-only buttons a label.
      </p>
      <h3>Interactive Bubbles</h3>
      <p>
        When a bubble is clickable, set <code>Interactive</code> or <code>Href</code> so it is
        focusable and exposes the correct role; the accessible name comes from the bubble text.
      </p>
      <CodeBlock
        lang="go"
        code={`components.Bubble(components.BubbleProps{
	Variant: components.BubbleMuted, Align: components.BubbleEnd, Interactive: true,
}, "I forgot my password")`}
      />
      <h3>Meaning Beyond Color</h3>
      <p>
        Bubble variants signal role and tone with color. Pair them with text, alignment, or icons so
        meaning is not conveyed by color alone. For a <code>Destructive</code> bubble, keep the error
        context in the message text rather than relying on the color treatment.
      </p>

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Bubble</h3>
      <p>The root bubble wrapper; the second result reports an interactive bubble's click.</p>
      <ApiTable
        rows={[
          ["Props.Variant", "Default | Secondary | Muted | Tinted | Outline | Ghost | Destructive", "Default"],
          ["Props.Align", "Start | End", "Start"],
          ["Props.Reactions", "string", '""'],
          ["Props.ReactionsContent", "func()", "nil"],
          ["Props.ReactionsSide", "Bottom | Top", "Bottom"],
          ["Props.ReactionsAlign", "ReactionsEnd | ReactionsStart", "ReactionsEnd"],
          ["Props.Content", "func()", "nil"],
          ["Props.Interactive", "bool", "false"],
          ["Props.Href", "string", '""'],
          ["text", "string", "—"],
        ]}
      />
      <h3>BubbleGroup</h3>
      <p>Groups consecutive bubbles from the same sender, 8 apart.</p>
      <ApiTable rows={[["content", "func()", "—"]]} />
    </DocsPage>
  )
}