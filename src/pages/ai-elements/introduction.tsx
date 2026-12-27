import { Link } from "react-router-dom"
import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { LinkedCard } from "@/components/ui/linked-card"
import { aiElementTitle, aiElements } from "@/components/site-sidebar"

const toc: TocItem[] = [
  ["patterns", "Patterns"],
  ["usage", "Usage"],
]

// Each pattern's one-line summary, as the cards on ui.shadcn.com read.
const descriptions: Record<string, string> = {
  "chain-of-thought": "A summary that expands into the steps an agent took.",
  chat: "The thread. Message Scroller keeps your place while the reply streams.",
  checkpoint: "A point in the conversation you can return to.",
  confirmation: "A prompt to approve or deny a tool before it runs.",
  context: "How much of the context window the conversation has used.",
  "file-tree": "The files the agent changed, as a folder tree.",
  "inline-citation": "A source in the sentence that opens on hover.",
  message: "One turn. The person's message, and the agent's reply with its actions.",
  "model-selector":
    "Two menus. One picks the model the agent runs, the other picks how hard it thinks.",
  plan: "The steps the agent plans to take, and how far it has got.",
  "prompt-input": "A message field with attachments and a send button.",
  queue: "The agent's todo list, split into what is left and what is done.",
  reasoning: "The agent's thinking as it streams.",
  sources: "The links the agent used for a reply.",
  "stack-trace": "A failed tool call and its stack frames.",
  subagent: "A subagent run, with its tool calls and result.",
  suggestion: "A short prompt you can send to the agent in one click.",
  task: "The steps the agent takes, as it takes them.",
  terminal: "A command the agent runs, with its output as it streams.",
  "test-results": "A test run by the agent, with its suites and failures.",
  tool: "A tool call the agent makes, from input to output.",
}

// AI Elements is the introduction of the AI Elements section: what the
// patterns are, and a card for each one, as on ui.shadcn.com without its AI
// SDK content.
export function AIElementsPage() {
  return (
    <DocsPage
      title="AI Elements"
      description="Patterns for agentic interfaces, built from shadcn-mygo components."
      toc={toc}
      prev={{ title: "Typography", to: "/docs/components/typography" }}
      next={{ title: "Chain of Thought", to: "/docs/ai-elements/chain-of-thought" }}
    >
      <p>
        AI Elements are patterns for building agentic interfaces. Each one is a composition of
        shadcn-mygo components, written in Go in your own app. There is no AI Elements package to
        install: a pattern is the components put together, and the code is yours.
      </p>
      <p>
        A <Link to="/docs/ai-elements/chat">Chat</Link> is a list of{" "}
        <Link to="/docs/ai-elements/message">Message</Link> turns inside a{" "}
        <Link to="/docs/components/message-scroller">Message Scroller</Link>. The steps an agent
        takes inside a turn, like <Link to="/docs/ai-elements/reasoning">Reasoning</Link>,{" "}
        <Link to="/docs/ai-elements/tool">Tool</Link> and{" "}
        <Link to="/docs/ai-elements/plan">Plan</Link>, are built on{" "}
        <Link to="/docs/components/trace">Trace</Link>, so every step has the same shape.
      </p>

      <DocHeading id="patterns">Patterns</DocHeading>
      <div className="mt-6 grid gap-4 sm:grid-cols-2">
        {aiElements.map((slug) => (
          <LinkedCard
            key={slug}
            href={`/docs/ai-elements/${slug}`}
            className="items-start gap-1 p-6 text-sm md:p-6"
          >
            <div className="font-medium">{aiElementTitle(slug)}</div>
            <div className="leading-relaxed text-muted-foreground">{descriptions[slug]}</div>
          </LinkedCard>
        ))}
      </div>

      <DocHeading id="usage">Usage</DocHeading>
      <p>AI Elements are composed from the shadcn-mygo components. Add the library to your app:</p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />
      <p>
        Then open a pattern above and copy its code into your app. Each page lists the components
        the pattern is built with and shows the Go code of its example.
      </p>
    </DocsPage>
  )
}
