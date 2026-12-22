import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/messagescroller/demos.go?raw"

function exampleSource(name: string) {
  const start = demoSrc.indexOf(`func ${name}(`)
  if (start < 0) return demoSrc
  const rest = demoSrc.slice(start + 1)
  const next = rest.search(/\n(?:func |var |type |\/\/ ----)/)
  const end = next < 0 ? undefined : start + 1 + next
  return `// Excerpt from catalog/messagescroller/demos.go; shared helpers are omitted.\n${demoSrc.slice(start, end).trim()}`
}

const toc: TocItem[] = [
  ["what-makes", "What Makes a Great Streaming Chat Experience"],
  ["message-scroller", "MessageScroller"],
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["core-concepts", "Core Concepts"],
  ["anchoring-turns", "Anchoring Turns"],
  ["group-chat", "Group Chat"],
  ["keeping-context-visible", "Keeping Context Visible"],
  ["following-the-live-edge", "Following the Live Edge"],
  ["opening-saved-threads", "Opening Saved Threads"],
  ["avoiding-a-flash-on-reload", "Avoiding a Flash on Reload"],
  ["loading-earlier-messages", "Loading Earlier Messages"],
  ["animating-new-messages", "Animating New Messages"],
  ["jumping-to-messages", "Jumping to Messages"],
  ["tracking-the-readers-position", "Tracking the Reader's Position"],
  ["reading-scroll-state", "Reading Scroll State"],
  ["performance", "Performance"],
  ["virtualization", "Virtualization"],
  ["accessibility", "Accessibility"],
  ["unstyled", "Unstyled"],
  ["api-reference", "API Reference"],
]

function Card({ title, desc }: { title: string; desc: string }) {
  return (
    <div className="flex h-140 w-full max-w-sm flex-col overflow-hidden rounded-3xl border bg-card py-5">
      <div className="flex flex-col gap-1 border-b px-5 pb-5">
        <span className="text-base font-medium">{title}</span>
        <span className="text-sm text-muted-foreground">{desc}</span>
      </div>
      <div className="flex grow flex-col gap-8 p-5 text-sm">
        <div className="self-end max-w-[80%] rounded-2xl bg-muted px-3 py-2">A user turn.</div>
        <div className="self-start w-full">The reply streams in below it.</div>
      </div>
    </div>
  )
}

export function MessageScrollerPage() {
  return (
    <DocsPage
      title="Message Scroller"
      description="A chat scroll container that anchors turns, opens saved transcripts, follows streamed responses, loads history without jumping, and jumps to any message."
      toc={toc}
      prev={{ title: "Message", to: "/docs/components/message" }}
      next={{ title: "Navigation Menu", to: "/docs/components/navigation-menu" }}
    >
      <Example
        id="demo"
        demo="message-scroller/demo"
        source={exampleSource("Demo")}
        height={680}
        scroll
        preview={<Card title="New Chat" desc="How can I help you today?" />}
      />
      <p>Each example shows an excerpt; shared helpers are in <code>catalog/messagescroller/demos.go</code>.</p>

      <DocHeading id="what-makes">What Makes a Great Streaming Chat Experience</DocHeading>
      <p>
        Building a chat interface used to be simple. You create an inverted list with an input. Type a message, it appends
        at the bottom. When a reply comes in, the list grows and scrolls. Done.
      </p>
      <p>
        Streaming breaks that model. Messages arrive in chunks while you may still be reading, scrolling, or looking
        somewhere else entirely. The challenge is preserving the reader's place while the conversation keeps changing.
      </p>
      <p>In practice this comes down to scroll: when to follow, when to hold, and when to let the reader decide.</p>
      <p>These are design goals; individual interaction and accessibility behaviors should be verified in your application.</p>
      <ol>
        <li>Move only when the reader asked to move. Auto-scroll should never be the default.</li>
        <li>Follow only while they're following. If they scroll away, leave them there.</li>
        <li>Every interaction is a signal: selecting text, keyboard, opening a link, or searching should stop movement.</li>
        <li>Start a new turn near the top of the viewport.</li>
        <li>Then stream the answer into the room below it.</li>
        <li>Keep part of the previous conversation in context.</li>
        <li>Let new content arrive offscreen.</li>
        <li>Show what's happening out of view: streaming or new messages.</li>
        <li>Make it easy to return to the latest reply.</li>
        <li>Let people jump anywhere in the conversation.</li>
        <li>Reopen where the reader left off, often the last user message.</li>
        <li>Keep the reader's place when layout changes.</li>
        <li>Handle interruptions without stealing position.</li>
        <li>Stay responsive in long threads.</li>
        <li>Be accessible without the noise.</li>
      </ol>
      <p>
        <strong>Never move the reader against their intent.</strong>
      </p>

      <DocHeading id="message-scroller">MessageScroller</DocHeading>
      <p>
        <code>MessageScroller</code> is a chat transcript scroller built for these behaviors. It uses a caller-owned{" "}
        <code>ui.ScrollState</code> and tracks transcript rows for opening position, streamed output, turn anchoring,
        prepended history, visibility, and scroll controls.
      </p>
      <p>
        It is scoped to the scroll viewport. It does not own messages, AI state, transport, persistence, or model state.
        Your code stays focused on composing messages, markers, attachments, and prompt inputs.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)`} />
      <CodeBlock
        lang="go"
        code={`var feed ui.ScrollState
components.MessageScrollerWith(c, &feed, components.MessageScrollerProps{
    Count:      len(messages),
    AutoScroll: true,
}, func() {
    ui.Column(c).Gap(32).FillWidth().Padding(20).Children(func() {
        for _, m := range messages {
            components.MessageScrollerItem(c, m.ID, m.Own, func() {
                // a Message, Marker, or any row
            })
        }
    })
})`}
      />
      <p>
        <code>MessageScroller</code> fills its parent, so place it inside a height-constrained container.
        Keep <code>feed</code> across builds and update <code>Count</code> when rows are added or removed.
        Enable <code>PreserveOnPrepend</code> if older rows will be inserted.
        Call <code>MessageScrollerRelease(&amp;feed)</code> on the UI thread when the transcript is permanently
        removed or reset to discard its cached measurements.
      </p>

      <DocHeading id="composition">Composition</DocHeading>
      <CodeBlock
        lang="text"
        code={`components.MessageScroller / MessageScrollerWith
└── components.MessageScrollerItem   (one per row)
    └── components.Message / Marker / any row`}
      />
      <ul>
        <li>
          <strong>MessageScroller</strong> — the scroll frame. Tracks the caller's <code>ui.ScrollState</code> and runs the
          scroll behavior.
        </li>
        <li>
          <strong>MessageScrollerItem</strong> — the transcript row boundary. Wrap every row so the scroller can measure,
          anchor, preserve position, track visibility, and jump to it.
        </li>
        <li>The round jump-to-end control is built in; set <code>NoButton</code> to hide it.</li>
      </ul>

      <DocHeading id="core-concepts">Core Concepts</DocHeading>

      <h3 id="anchoring-turns">Anchoring Turns</h3>
      <p>
        A turn is the part of the conversation that starts a new exchange. Mark the row that starts it with the item's
        anchor flag. When a new anchor is appended, the viewport moves it near the top and keeps a peek of the previous
        row above it.
      </p>
      <CodeBlock lang="go" code={`components.MessageScrollerItem(c, m.ID, m.Own, func() { /* ... */ })`} />
      <p>Anchors are not tied to role: any row can start a meaningful turn.</p>
      <Example
        id="anchoring-example"
        demo="message-scroller/anchoring"
        source={exampleSource("Anchoring")}
        height={680}
        scroll
        preview={<Card title="Anchoring Turns" desc="Choose which role settles near the top edge." />}
      />

      <h3 id="group-chat">Group Chat</h3>
      <p>
        In a group chat the turn boundary is often a marker like "Marcus joined the chat". Because anchoring is
        role-independent, a marker anchors just as easily as a message.
      </p>
      <Example
        id="group-chat-example"
        demo="message-scroller/group-chat"
        source={exampleSource("GroupChat")}
        height={680}
        scroll
        preview={<Card title="Group Chat" desc="A group chat with several participants and an assistant." />}
      />

      <h3 id="keeping-context-visible">Keeping Context Visible</h3>
      <p>
        <code>Peek</code> keeps a slice of the previous row visible above the anchor, so the reader keeps their context
        instead of feeling like the conversation restarted.
      </p>
      <CodeBlock lang="go" code={`components.MessageScrollerProps{Peek: 64}`} />
      <Example
        id="previous-context-example"
        demo="message-scroller/previous-context"
        source={exampleSource("PreviousContext")}
        height={680}
        scroll
        preview={<Card title="Keeping Context Visible" desc="New turns keep part of the previous reply in view." />}
      />

      <h3 id="following-the-live-edge">Following the Live Edge</h3>
      <p>
        <code>AutoScroll</code> keeps streamed replies in view while the reader is at the live edge. Scrolling away
        releases the view, so new chunks arrive without moving the reader. With <code>AutoScroll</code> enabled,{" "}
        <code>MessageScrollerToEnd</code>, or the round button, returns to the live edge.
      </p>
      <Example
        id="streaming-example"
        demo="message-scroller/streaming"
        source={exampleSource("Streaming")}
        height={680}
        scroll
        preview={<Card title="Streaming Messages" desc="Auto-scroll follows the live edge of the conversation." />}
      />

      <h3 id="opening-saved-threads">Opening Saved Threads</h3>
      <p>
        To show the last meaningful turn instead of the absolute end, use <code>MessageScrollerLastAnchor</code>.
        For example, anchor the user's latest message with the reply below it. Use <code>MessageScrollerStart</code> to resume at the
        beginning, or <code>MessageScrollerEnd</code> for the absolute latest.
      </p>
      <CodeBlock lang="go" code={`components.MessageScrollerProps{Default: components.MessageScrollerLastAnchor}`} />
      <Example
        id="opening-position-example"
        demo="message-scroller/opening-position"
        source={exampleSource("OpeningPosition")}
        height={680}
        scroll
        preview={<Card title="Opening Position" desc="Choose where a saved transcript opens." />}
      />

      <h3 id="avoiding-a-flash-on-reload">Avoiding a Flash on Reload</h3>
      <p>
        The official web component handles an initial server-rendered scroll position with browser-specific techniques.
        MyGo uses its own layout and drawing cycle; do not assume the web component's first-paint or hydration behavior
        applies. Check the opening position in your target runtime, especially when loading a transcript asynchronously.
      </p>

      <h3 id="loading-earlier-messages">Loading Earlier Messages</h3>
      <p>
        Enable <code>PreserveOnPrepend</code> to keep the reader's place when older rows are prepended. Use stable,
        unique ids so the scroller can track rows across builds.
      </p>
      <Example
        id="load-history-example"
        demo="message-scroller/load-history"
        source={exampleSource("LoadHistory")}
        height={680}
        scroll
        preview={<Card title="Load History" desc="Prepended messages keep your place." />}
      />

      <h3 id="animating-new-messages">Animating New Messages</h3>
      <p>
        Animate the row inside the item with transform and opacity — start the sent row below its final position so it
        rises from the live edge. Avoid animating height, margin, or padding: those fight the scroller's positioning.
      </p>
      <Example
        id="animation-example"
        demo="message-scroller/animation"
        source={exampleSource("Animation")}
        height={680}
        scroll
        preview={<Card title="Animation" desc="Choose how user messages are animated." />}
      />

      <h3 id="jumping-to-messages">Jumping to Messages</h3>
      <p>
        Search results, permalinks, and toolbar buttons drive the transcript through the scroll state:{" "}
        <code>MessageScrollerToMessage</code>, <code>MessageScrollerToEnd</code>, <code>MessageScrollerToStart</code>.
        <code>MessageScrollerToMessage</code> returns false if the feed or target has not been measured.
      </p>
      <CodeBlock
        lang="go"
        code={`components.MessageScrollerToMessage(&feed, "command-activation")
components.MessageScrollerToEnd(&feed)
components.MessageScrollerToStart(&feed)`}
      />
      <Example
        id="commands-example"
        demo="message-scroller/commands"
        source={exampleSource("Commands")}
        height={680}
        scroll
        preview={<Card title="Commands" desc="Drive the transcript from outside." />}
      />

      <h3 id="tracking-the-readers-position">Tracking the Reader's Position</h3>
      <p>
        <code>MessageScrollerAnchor</code> answers "where am I" by reporting the current anchored turn;{" "}
        <code>MessageScrollerVisible</code> answers "what is on screen", in document order.
      </p>
      <Example
        id="visibility-example"
        demo="message-scroller/visibility"
        source={exampleSource("Visibility")}
        height={680}
        scroll
        preview={<Card title="Transcript Outline" desc="Track the current anchored turn." />}
      />

      <h3 id="reading-scroll-state">Reading Scroll State</h3>
      <p>
        The caller's <code>ui.ScrollState</code> carries the position: <code>Y &gt; 1</code> means the start is above,
        <code>MaxY-Y &gt; 1</code> means the end is below. Use it for status indicators or custom controls.
      </p>
      <Example
        id="scrollable-example"
        demo="message-scroller/scrollable"
        source={exampleSource("Scrollable")}
        height={680}
        scroll
        preview={<Card title="Scroll Status" desc="Where the reader can go scroll to." />}
      />

      <DocHeading id="performance">Performance</DocHeading>
      <p>
        The scroller tracks row measurements and pending scroll work across frames. The content closure still builds the
        rows supplied by your application; profile long or rich transcripts on your target runtime.
      </p>

      <DocHeading id="virtualization">Virtualization</DocHeading>
      <p>
        Virtualization is left to the application. The usage example builds every message in the content closure, so
        immediate-mode rendering alone is not a guarantee that only visible rows are built.
      </p>
      <p>
        When a transcript is large enough to need it, keep <code>MessageScrollerWith</code> as the scroll frame and let
        your own windowing decide which rows to build inside the content closure. Commands and visibility tracking depend
        on registered, measured rows; test anchoring and history preservation with your windowing strategy.
      </p>

      <DocHeading id="accessibility">Accessibility</DocHeading>
      <p>
        The web component's labelled region and live-log defaults are not automatically equivalent to MyGo semantics.
        Provide appropriate labels and keyboard access for your application, and test with assistive technology on the
        target platform. For status updates, <a href="/docs/components/marker">Marker</a> supports{" "}
        <code>MarkerProps{"{Status: true}"}</code>.
      </p>
      <p>
        The built-in jump control is labelled "Scroll to end". Verify its focus and announcement behavior in your target
        runtime.
      </p>

      <DocHeading id="unstyled">Unstyled</DocHeading>
      <p>
        The demos' card and message rows are separate from <code>MessageScrollerWith</code>, so you can compose your own
        surrounding UI and row content. The Go scroller includes its own frame and jump control;{" "}
        <code>NoButton</code> hides that control. It does not expose the web package's separate unstyled primitives.
      </p>

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>MessageScroller / MessageScrollerWith</h3>
      <p>
        <code>MessageScroller(c *ui.Context, s *ui.ScrollState, count int, content func()) ui.Element</code> is{" "}
        <code>MessageScrollerWith</code> with follow-output and prepend preservation on.
      </p>
      <p>
        <code>MessageScrollerWith(c *ui.Context, s *ui.ScrollState, p MessageScrollerProps, content func()) ui.Element</code>{" "}
        accepts these options:
      </p>
      <ApiTable
        rows={[
          ["Count", "int", "0"],
          ["Default", "MessageScrollerPosition", "MessageScrollerEnd"],
          ["Peek", "float32", "64 when ≤ 0"],
          ["AutoScroll", "bool", "false"],
          ["PreserveOnPrepend", "bool", "false"],
          ["NoButton", "bool", "false"],
          ["FadeSurface", "*ui.Color", "theme background"],
          ["FadeMask", "bool", "false"],
        ]}
      />
      <p>
        <code>Default</code> accepts <code>MessageScrollerEnd</code>, <code>MessageScrollerStart</code>, or{" "}
        <code>MessageScrollerLastAnchor</code>. <code>Count</code> can also be a content version that changes during
        streaming.
      </p>
      <p>
        The bottom fade uses a lightweight gradient over the theme background. Set <code>FadeSurface</code> to the
        surrounding opaque color when it differs, or enable <code>FadeMask</code> for a translucent or nonuniform
        background at a higher rendering cost.
      </p>
      <h3>MessageScrollerItem</h3>
      <p>
        <code>MessageScrollerItem(c *ui.Context, id string, anchor bool, content func()) ui.Element</code> registers one row: the id
        makes it addressable, the anchor flag marks a turn start.
      </p>
      <ApiTable
        rows={[
          ["id", "string", "—"],
          ["anchor", "bool", "—"],
          ["content", "func()", "—"],
        ]}
      />
      <h3>Commands and queries</h3>
      <div data-slot="api-table" data-not-typeset className="mt-6 overflow-hidden rounded-2xl border">
        <table className="w-full text-sm">
          <thead><tr className="border-b bg-muted/50 text-left">
            <th className="px-4 py-2.5 font-medium">Function</th>
            <th className="px-4 py-2.5 font-medium">Returns</th>
            <th className="px-4 py-2.5 font-medium">Description</th>
          </tr></thead>
          <tbody className="text-xs">
            {[
              ["MessageScrollerToMessage(s, id)", "bool", "Jump to a measured row"],
              ["MessageScrollerToEnd(s)", "—", "Scroll to the end"],
              ["MessageScrollerToStart(s)", "—", "Scroll to the start"],
              ["MessageScrollerRelease(s)", "—", "Discard cached measurements"],
              ["MessageScrollerAnchor(s)", "string", "Current anchored turn"],
              ["MessageScrollerVisible(s)", "[]string", "Visible rows in document order"],
            ].map(([name, result, description]) => (
              <tr key={name} className="border-b last:border-b-0">
                <td className="px-4 py-2.5 font-mono">{name}</td>
                <td className="px-4 py-2.5 font-mono text-muted-foreground">{result}</td>
                <td className="px-4 py-2.5">{description}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </DocsPage>
  )
}