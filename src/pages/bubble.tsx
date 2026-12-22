import type * as React from "react"
import { Check, ChevronDown, Info } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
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

type BVariant = "default" | "secondary" | "muted" | "tinted" | "outline" | "ghost" | "destructive"

const surface: Record<BVariant, string> = {
  default: "bg-primary text-primary-foreground",
  secondary: "bg-secondary text-secondary-foreground",
  muted: "bg-muted",
  tinted:
    "bg-[oklch(from_var(--primary)_0.93_calc(c*0.4)_h)] text-foreground dark:bg-[oklch(from_var(--primary)_0.3_calc(c*0.4)_h)]",
  outline: "bg-background border-border",
  ghost: "rounded-none bg-transparent p-0",
  destructive: "bg-destructive/10 text-destructive dark:bg-destructive/20",
}

function Bub({
  variant = "default",
  align = "start",
  reactions,
  side = "bottom",
  ralign = "end",
  children,
}: {
  variant?: BVariant
  align?: "start" | "end"
  reactions?: React.ReactNode
  side?: "top" | "bottom"
  ralign?: "start" | "end"
  children: React.ReactNode
}) {
  return (
    <div
      className={cn(
        "relative flex w-fit min-w-0 flex-col",
        variant === "ghost" ? "max-w-full" : "max-w-[80%]",
        align === "end" && "self-end"
      )}
    >
      <div
        className={cn(
          "w-fit max-w-full min-w-0 overflow-hidden break-words rounded-3xl border border-transparent px-3 py-2.5 text-sm leading-relaxed",
          surface[variant],
          align === "end" && "self-end"
        )}
      >
        {children}
      </div>
      {reactions && (
        <div
          className={cn(
            "absolute z-10 flex w-fit items-center justify-center gap-1 rounded-full bg-muted px-1.5 py-0.5 text-sm ring-[3px] ring-card",
            side === "top" ? "top-0 -translate-y-3/4" : "bottom-0 translate-y-3/4",
            ralign === "start" ? "left-3" : "right-3"
          )}
        >
          {reactions}
        </div>
      )}
    </div>
  )
}

function Thread({ gap = "gap-8", children }: { gap?: string; children: React.ReactNode }) {
  return <div className={cn("theme-bubble flex w-full max-w-sm flex-col", gap)}>{children}</div>
}

function BGroup({ children }: { children: React.ReactNode }) {
  return <div className="flex min-w-0 flex-col gap-2">{children}</div>
}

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
        height={420}
        align="start"
        preview={
          <Thread>
            <Bub align="end">Hey there! what&apos;s up?</Bub>
            <BGroup>
              <Bub variant="muted">Hey! Want to see chat bubbles?</Bub>
              <Bub variant="muted" reactions={<span>👍</span>}>
                I can group messages, switch sides, and keep the whole thread easy to scan.
              </Bub>
            </BGroup>
            <Bub align="end">Sure. Hit me with your best demo.</Bub>
            <Bub variant="muted" reactions={<><span>👍</span><span>🔥</span><span>👀</span><span>+2</span></>}>
              Yes. You are reading a demo that is demoing itself. Very meta. Very on-brand.
            </Bub>
          </Thread>
        }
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

components.Bubble(c, components.BubbleProps{Reactions: "👍"},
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
        preview={
          <Thread gap="gap-12">
            <Bub>This is the default primary bubble.</Bub>
            <Bub variant="secondary" align="end">This is the secondary variant.</Bub>
            <Bub variant="muted" reactions={<span>👍</span>}>
              This one is muted. It uses a lower emphasis color for the chat bubble.
            </Bub>
            <Bub variant="tinted" align="end">
              This one is tinted. The tint is a softer color derived from the primary color.
            </Bub>
            <Bub variant="outline">We can also use an outlined variant.</Bub>
            <Bub variant="destructive" align="end" reactions={<span>🔥</span>}>
              Or a destructive variant with a reaction.
            </Bub>
            <Bub variant="ghost">
              Ghost bubbles work for assistant text, <strong>markdown</strong>, and other content
              that should not be framed.
              <br />
              <br />
              This is perfect for assistant messages that should not have a frame and can take the
              full width of the container. You can also render{" "}
              <code className="rounded-md bg-muted px-1 py-0.5 font-mono text-[12.5px]">code</code>{" "}
              in it.
              <br />
              <br />
              Ghost bubbles are full width and can take the full width of the container.
            </Bub>
          </Thread>
        }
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
        preview={
          <Thread>
            <Bub variant="muted">
              This bubble is aligned to the start. This is the default alignment.
            </Bub>
            <Bub align="end">This bubble is aligned to the end. Use this for user messages.</Bub>
          </Thread>
        }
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
        preview={
          <Thread>
            <Bub variant="muted">Can you tell me what&apos;s the issue?</Bub>
            <BGroup>
              <Bub align="end">You tell me!</Bub>
              <Bub align="end">It worked yesterday. You broke it!</Bub>
              <Bub align="end" reactions={<span>👀</span>} ralign="start">
                Find the bug and fix it.
              </Bub>
            </BGroup>
            <Bub variant="muted">
              Want me to diff yesterday&apos;s you against today&apos;s you? It&apos;s a bit
              embarrassing.
            </Bub>
          </Thread>
        }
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
        preview={
          <Thread>
            <Bub variant="muted">How can I help you today?</Bub>
            <BGroup>
              <Bub variant="tinted" align="end">I forgot my password</Bub>
              <Bub variant="tinted" align="end">I need help with my subscription</Bub>
              <Bub variant="tinted" align="end">Something else. Talk to a human.</Bub>
            </BGroup>
          </Thread>
        }
      />
      <CodeBlock
        lang="go"
        code={`components.Bubble(c, components.BubbleProps{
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
        preview={
          <Thread gap="gap-12">
            <Bub variant="muted" align="end" reactions={<><span>👍</span><span>😮</span></>} ralign="start">
              I don&apos;t need tests, I know my code works.
            </Bub>
            <Bub variant="muted" reactions={<><span>👀</span><span>🚀</span><span>+2</span></>}>
              Bold. Fine I&apos;ll add some tests. I&apos;ll let you know when they&apos;re done.
            </Bub>
            <Bub align="end" reactions={<><span>🎉</span><span>👏</span></>} side="top" ralign="start">
              Tests passed on the first try. All 142 of them. Looking good!
            </Bub>
            <Bub variant="destructive" reactions={<span className="px-2 text-xs">Yes, run it</span>}>
              Are you sure I can run this command?
            </Bub>
          </Thread>
        }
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
        preview={
          <Thread>
            <Bub variant="muted">How can I help you today?</Bub>
            <Bub variant="muted" align="end">
              The accessibility review found two focus states that were visually too subtle in dark
              mode.
              <br />
              <br />
              I checked the dialog, menu, and drawer paths because each one renders focusable
              controls inside a layered surface....
              <span className="mt-1 flex items-center gap-1 text-muted-foreground">
                Show more
                <ChevronDown className="size-3.5" />
              </span>
            </Bub>
          </Thread>
        }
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
        preview={
          <Thread gap="gap-4">
            <Bub variant="secondary">Did you remove the stale route?</Bub>
            <Bub align="end" reactions={<Check className="size-3" />}>
              Yes, removed it from the registry.
            </Bub>
          </Thread>
        }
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
        preview={
          <Thread gap="gap-4">
            <Bub align="end">Run the build script.</Bub>
            <Bub variant="destructive" reactions={<Info className="size-3" />}>
              Failed to run the command.
            </Bub>
          </Thread>
        }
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
        code={`components.Bubble(c, components.BubbleProps{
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
        code={`components.Bubble(c, components.BubbleProps{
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