package aielements

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

type citationSource struct {
	URL, Title, Description string
}

var (
	srcStreaming = citationSource{
		URL:         "https://nextjs.org/docs/app/getting-started/linking-and-navigating#streaming",
		Title:       "Linking and Navigating",
		Description: "How the App Router streams a route to the browser.",
	}
	srcSuspense = citationSource{
		URL:         "https://react.dev/reference/react/Suspense",
		Title:       "<Suspense>",
		Description: "Display a fallback until its children have finished loading.",
	}
	srcServerComponents = citationSource{
		URL:         "https://react.dev/reference/rsc/server-components",
		Title:       "Server Components",
		Description: "Components that render ahead of time, on the server.",
	}
	srcLoading = citationSource{
		URL:         "https://nextjs.org/docs/app/api-reference/file-conventions/loading",
		Title:       "loading.js",
		Description: "Show an instant loading state for a route segment.",
	}
	srcChunked = citationSource{
		URL:         "https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Transfer-Encoding",
		Title:       "Transfer-Encoding",
		Description: "Send a response as a series of chunks.",
	}
)

// citationHost is the url's host without a www. prefix, as new URL().hostname.
func citationHost(raw string) string {
	rest := strings.TrimPrefix(strings.TrimPrefix(raw, "https://"), "http://")
	host, _, _ := strings.Cut(rest, "/")
	return strings.TrimPrefix(host, "www.")
}

// citation is the inline source pill: a secondary xs button whose hover card
// previews the page.
func citation(src citationSource) ui.Element {
	host := citationHost(src.URL)
	open := ui.NewSignal(false)
	trigger := components.Button(host, components.ButtonProps{
		Variant: components.ButtonSecondary, Size: components.ButtonSizeXS,
	}).Style(s.Radius(999))
	components.HoverCard(trigger, open, components.HoverCardProps{
		Delay: 10 * time.Millisecond, CloseDelay: 100 * time.Millisecond,
	}, func() {
		tk := theme.TokensOf()
		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
			ui.Text(src.Title).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
			ui.Text(src.Description).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
			ui.Link(host, src.URL).Label(host+" (opens in a new tab)").Style(
				s.FontSize(12), s.TextColor(tk.MutedForeground), s.UnderlineOffset(4),
			)
		})
	})
	return trigger
}

// citationParagraph lays a sentence with inline citations in the prose flow.
func citationParagraph(lead string, first citationSource, mid string, second *citationSource, tail string) {
	ui.RichText(func() {
		ui.Text(lead)
		citation(first)
		if second != nil {
			ui.Text(mid)
			citation(*second)
			ui.Text(tail)
		}
	}).Style(s.FontSize(14), s.LineHeight(1.625))
}

// InlineCitationDemo cites its sources inline: each pill opens a hover card
// with the page's title, description and link.
func InlineCitationDemo() {
	ui.Column().Style(s.Width(previewWidth(384)), s.Gap(12), s.PaddingY(24)).Children(func() {
		citationParagraph("Next.js streams a route in chunks, so the page shows up before every request finishes. ", srcStreaming, "", nil, "")
		citationParagraph("Wrap a slow part of the page in a Suspense boundary and React sends the fallback first. When the data resolves, the finished HTML streams into the same response and replaces the fallback, with no extra request from the browser. ", srcSuspense, " Server Components help here, because their code never ships to the browser. ", &srcServerComponents, "")
		citationParagraph("A loading.tsx file does the same for a whole route segment. ", srcLoading, " It all runs over chunked transfer encoding, so there is nothing extra to set up. ", &srcChunked, "")
	})
}
