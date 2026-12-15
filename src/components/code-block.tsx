import * as React from "react"
import { Check, Copy } from "lucide-react"
import { useHighlightedCode } from "@/lib/highlight"
import { cn } from "@/lib/utils"

// A shiki code figure as on ui.shadcn.com: rounded-2xl surface card, dual
// github themes, optional title bar and line numbers, copy button top-right.
export function CodeBlock({
  code,
  lang = "tsx",
  title,
  lineNumbers = false,
  className,
}: {
  code: string
  lang?: string
  title?: string
  lineNumbers?: boolean
  className?: string
}) {
  const html = useHighlightedCode(code, lang, lineNumbers)
  return (
    <figure data-rehype-pretty-code-figure="" data-not-typeset className={className}>
      <CopyButton value={code} />
      {title && (
        <div data-rehype-pretty-code-title="" className="font-mono">
          {title}
        </div>
      )}
      {html ? (
        <div dangerouslySetInnerHTML={{ __html: html }} />
      ) : (
        <pre data-language={lang} className="px-4 py-3.5">
          <code className="font-mono">{code}</code>
        </pre>
      )}
    </figure>
  )
}

export function CopyButton({ value }: { value: string }) {
  const [copied, setCopied] = React.useState(false)
  return (
    <button
      data-slot="copy-button"
      data-copied={copied}
      aria-label="Copy code"
      onClick={() => {
        navigator.clipboard.writeText(value)
        setCopied(true)
        setTimeout(() => setCopied(false), 1500)
      }}
      className={cn(
        "absolute top-3 right-2 z-10 flex size-7 items-center justify-center rounded-lg bg-code text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
      )}
    >
      {copied ? <Check className="size-3.5" /> : <Copy className="size-3.5" />}
    </button>
  )
}
