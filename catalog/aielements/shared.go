package aielements

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func svg(paths string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + paths + `</svg>`))
}

func svgFilled(paths string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + paths + `</svg>`))
}

var (
	terminalIcon  = svg(`<path d="m4 17 6-6-6-6"/><path d="M12 19h8"/>`)
	fileTextIcon  = svg(`<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M10 9H8"/><path d="M16 13H8"/><path d="M16 17H8"/>`)
	chevronDown   = svg(`<path d="m6 9 6 6 6-6"/>`)
	chevronRight  = svg(`<path d="m9 18 6-6-6-6"/>`)
	folderIcon    = svg(`<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`)
	fileIcon      = svg(`<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>`)
	plusIcon      = svg(`<path d="M5 12h14"/><path d="M12 5v14"/>`)
	arrowUpIcon   = svg(`<path d="m5 12 7-7 7 7"/><path d="M12 19V5"/>`)
	copyIcon      = svg(`<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>`)
	checkIcon     = svg(`<path d="M20 6 9 17l-5-5"/>`)
	pencilIcon    = svg(`<path d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z"/><path d="m15 5 4 4"/>`)
	refreshIcon   = svg(`<path d="M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M3 12a9 9 0 0 0 9 9 9.75 9.75 0 0 0 6.74-2.74L21 16"/><path d="M16 16h5v5"/>`)
	circleCheck   = svg(`<circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/>`)
	circleIcon    = svg(`<circle cx="12" cy="12" r="10"/>`)
	circleDot     = svg(`<circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="1"/>`)
	circleAlert   = svg(`<circle cx="12" cy="12" r="10"/><path d="M12 8v4"/><path d="M12 16h.01"/>`)
	circleXIcon   = svg(`<circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/>`)
	xIcon         = svg(`<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`)
	circleDashed  = svg(`<path d="M10.1 2.182a10 10 0 0 1 3.8 0"/><path d="M13.9 21.818a10 10 0 0 1-3.8 0"/><path d="M17.609 3.72a10 10 0 0 1 2.69 2.7"/><path d="M2.182 13.9a10 10 0 0 1 0-3.8"/><path d="M20.28 17.61a10 10 0 0 1-2.7 2.69"/><path d="M21.818 10.1a10 10 0 0 1 0 3.8"/><path d="M3.721 6.391a10 10 0 0 1 2.7-2.69"/><path d="m6.163 21.117-2.906.85a1 1 0 0 1-1.236-1.169l.965-2.98"/>`)
	routeIcon     = svg(`<circle cx="6" cy="19" r="3"/><path d="M9 19h8.5a3.5 3.5 0 0 0 0-7h-11a3.5 3.5 0 0 1 0-7H15"/><circle cx="18" cy="5" r="3"/>`)
	listTodoIcon  = svg(`<rect x="3" y="5" width="6" height="6" rx="1"/><path d="m3 17 2 2 4-4"/><path d="M13 6h8"/><path d="M13 12h8"/><path d="M13 18h8"/>`)
	listChecks    = svg(`<path d="m3 17 2 2 4-4"/><path d="m3 7 2 2 4-4"/><path d="M13 6h8"/><path d="M13 12h8"/><path d="M13 18h8"/>`)
	arrowUpRight  = svg(`<path d="M7 7h10v10"/><path d="M7 17 17 7"/>`)
	fileCodeIcon  = svg(`<path d="M10 12.5 8 15l2 2.5"/><path d="m14 12.5 2 2.5-2 2.5"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7z"/>`)
	layersIcon    = svg(`<path d="M12.83 2.18a2 2 0 0 0-1.66 0L2.6 6.08a1 1 0 0 0 0 1.83l8.58 3.91a2 2 0 0 0 1.66 0l8.58-3.9a1 1 0 0 0 0-1.83Z"/><path d="m22 17.65-9.17 4.16a2 2 0 0 1-1.66 0L2 17.65"/><path d="m22 12.65-9.17 4.16a2 2 0 0 1-1.66 0L2 12.65"/>`)
	flaskIcon     = svg(`<path d="M14 2v6a2 2 0 0 0 .245.96l5.51 10.08A2 2 0 0 1 18 22H6a2 2 0 0 1-1.755-2.96l5.51-10.08A2 2 0 0 0 10 8V2"/><path d="M6.453 15h11.094"/><path d="M8.5 2h7"/>`)
	messageDashed = svg(`<path d="M10.1 2.182a10 10 0 0 1 3.8 0"/><path d="M13.9 21.818a10 10 0 0 1-3.8 0"/><path d="M17.609 3.72a10 10 0 0 1 2.69 2.7"/><path d="M2.182 13.9a10 10 0 0 1 0-3.8"/><path d="M20.28 17.61a10 10 0 0 1-2.7 2.69"/><path d="M21.818 10.1a10 10 0 0 1 0 3.8"/><path d="M3.721 6.391a10 10 0 0 1 2.7-2.69"/><path d="m6.163 21.117-2.906.85a1 1 0 0 1-1.236-1.169l.965-2.98"/>`)
	rotateCw      = svg(`<path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/>`)
	paperclip     = svg(`<path d="m21.44 11.05-9.19 9.19a6 6 0 0 1-8.49-8.49l8.57-8.57A4 4 0 1 1 18 8.84l-8.59 8.57a2 2 0 0 1-2.83-2.83l8.49-8.48"/>`)
	telescope     = svg(`<path d="m10.065 12.493-6.18 1.318a.934.934 0 0 1-1.108-.702l-.537-2.15a1.07 1.07 0 0 1 .691-1.265l13.504-4.44"/><path d="m13.56 11.747 4.332-.924"/><path d="m16 21-3.105-6.21"/><path d="M16.485 5.94a2 2 0 0 1 1.455-2.425l1.09-.272a1 1 0 0 1 1.212.727l1.515 6.06a1 1 0 0 1-.727 1.213l-1.09.272a2 2 0 0 1-2.425-1.455z"/><path d="m6.158 8.633 1.114 4.456"/><path d="m8 21 3.105-6.21"/><circle cx="12" cy="13" r="2"/>`)
	globeIcon     = svg(`<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>`)

	thumbUp         = svg(`<path d="M7 10v12"/><path d="M15 5.88 14 10h5.83a2 2 0 0 1 1.92 2.56l-2.33 8A2 2 0 0 1 17.5 22H4a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2h2.76a2 2 0 0 0 1.79-1.11L12 2a3.13 3.13 0 0 1 3 3.88Z"/>`)
	thumbDown       = svg(`<path d="M17 14V2"/><path d="M9 18.12 10 14H4.17a2 2 0 0 1-1.92-2.56l2.33-8A2 2 0 0 1 6.5 2H20a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-2.76a2 2 0 0 0-1.79 1.11L12 22a3.13 3.13 0 0 1-3-3.88Z"/>`)
	thumbUpFilled   = svgFilled(`<path d="M7 10v12"/><path d="M15 5.88 14 10h5.83a2 2 0 0 1 1.92 2.56l-2.33 8A2 2 0 0 1 17.5 22H4a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2h2.76a2 2 0 0 0 1.79-1.11L12 2a3.13 3.13 0 0 1 3 3.88Z"/>`)
	thumbDownFilled = svgFilled(`<path d="M17 14V2"/><path d="M9 18.12 10 14H4.17a2 2 0 0 1-1.92-2.56l2.33-8A2 2 0 0 1 6.5 2H20a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-2.76a2 2 0 0 0-1.79 1.11L12 22a3.13 3.13 0 0 1-3-3.88Z"/>`)
)

// previewWidth is the docs' max-width, capped to the preview canvas.
func previewWidth(limit float32) float32 {
	w := ui.Current().Size().Get().Width - 40
	return min(limit, max(1, w))
}

func paragraph(text string) {
	tk := theme.TokensOf()
	ui.Text(text).Style(s.FontSize(14), s.LineHeight(1.625), s.TextColor(tk.Foreground))
}

// conversation is the docs' message column: max-w-sm, gap 4, vertical padding
// and the min-height the preview leaves around the replay button.
func conversation() ui.Element {
	return ui.Column().Style(
		s.Width(previewWidth(384)), s.Gap(16), s.PaddingY(24), s.MinHeight(288),
	)
}

// userTurn draws the person's turn as an end-aligned muted bubble.
func userTurn(text string) {
	components.Message(components.MessageEnd, nil, func() {
		components.MessageContent(components.MessageEnd, func() {
			components.Bubble(components.BubbleProps{
				Align: components.BubbleEnd, Variant: components.BubbleMuted,
			}, text)
		})
	})
}

// assistantTurn draws the agent's turn with the docs' gap-4 content column.
func assistantTurn(content func()) {
	components.Message(components.MessageStart, nil, func() {
		components.MessageContent(components.MessageStart, content).Style(s.Gap(16))
	})
}

// replayButton is the outline sm button pinned to the foot of a scripted
// conversation, as the docs' Replay. The docs' rhea buttons are rounded-2xl,
// which reads as a pill at sm height.
func replayButton(label string, action func()) ui.Element {
	b := components.Button(label, components.ButtonProps{
		Variant: components.ButtonOutline, Size: components.ButtonSizeSM,
	}).Style(s.AlignSelf(s.Start), s.MarginTop(s.AutoMargin), s.Radius(999))
	if action != nil {
		b.OnClick(action)
	}
	return b
}

// statusGlyph picks a step's glyph from its status: the spinner while running
// (a nil icon asks Trace for one), an alert on error, and settled otherwise.
func statusGlyph(status components.TraceStatus, settled *ui.SVG) *ui.SVG {
	switch status {
	case components.TraceRunning:
		return nil
	case components.TraceError:
		return circleAlert
	}
	return settled
}

// linkRow is a trace line inside an anchor-styled row that opens a url, as
// <a href> around a TraceLine.
func linkRow(icon *ui.SVG, title, desc, url string) ui.Element {
	b := ui.ButtonBase().Style(
		s.AlignSelf(s.Start), s.Justify(s.Start), s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Shrink(1),
		s.Cursor(s.CursorPointer), s.Radius(theme.TokensOf().Radius),
	).Role(ui.RoleLink).Label(title).Focusable().FocusRing(false)
	b.Children(func() { components.TraceLine(icon, title, desc, components.TraceDone) })
	b.OnClick(func() { ui.Current().OpenURL(url) })
	return b
}

// traceLink wraps a trace line with a leading glyph in an anchor-styled row
// that opens a url.
func traceLink(icon *ui.SVG, title, url string) ui.Element {
	return linkRow(icon, title, "", url)
}

// descriptionCode is the muted monospace list the stack trace and framework
// frames render their lines in.
func descriptionCode(lines []string, dim func(i int) bool) ui.Element {
	tk := theme.TokensOf()
	e := ui.Column().Style(
		s.Gap(4), s.Padding(12), s.Radius(tk.Radius-2), s.Background(tk.Muted),
		s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.ScrollX),
	)
	e.Children(func() {
		for i, line := range lines {
			fg := theme.Adaptive(func(t *theme.Tokens) s.Color {
				if dim != nil && dim(i) {
					return t.MutedForeground
				}
				return t.Foreground
			})
			ui.Text(line).Style(
				s.Font("Geist Mono"), s.FontSize(12), s.LineHeight(1.5), s.SingleLine(true), s.Shrink(0), s.TextColor(fg),
			)
		}
	})
	return e
}

// badges lays badges eight apart in a wrapping row, as flex flex-wrap gap-1.5.
func badges(content func()) ui.Element {
	e := ui.Row().Style(s.Gap(6), s.Wrap(true), s.Align(s.Center), s.Width(s.Fill))
	e.Children(content)
	return e
}

func codeSmall(text string) {
	components.CodeBlockWith(components.CodeBlockProps{Small: true}, func() {
		components.CodeBlockContent(text, components.CodeBlockContentProps{Wrap: true, MaxHeight: 256})
	})
}

func modelName(id string) string {
	for _, p := range modelProviders {
		for _, m := range p.Models {
			if m.ID == id {
				return m.Name
			}
		}
	}
	return id
}

func effortName(id string) string {
	for _, e := range effortOptions {
		if e.ID == id {
			return e.Name
		}
	}
	return id
}

type modelOption struct {
	ID, Name string
}

type providerOption struct {
	Name   string
	Models []modelOption
}

var modelProviders = []providerOption{
	{Name: "OpenAI", Models: []modelOption{{"gpt-5", "GPT-5"}, {"gpt-5-mini", "GPT-5 mini"}}},
	{Name: "Anthropic", Models: []modelOption{{"claude-sonnet-4-5", "Claude Sonnet 4.5"}, {"claude-haiku-4-5", "Claude Haiku 4.5"}}},
}

var effortOptions = []modelOption{
	{"low", "Low"}, {"medium", "Medium"}, {"high", "High"},
}

// traceButton wraps a trace line in a button, as SheetTrigger around a
// TraceLine.
func traceButton(icon *ui.SVG, title string, action func()) ui.Element {
	b := ui.ButtonBase().Style(
		s.AlignSelf(s.Start), s.Justify(s.Start), s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Shrink(1),
		s.Cursor(s.CursorPointer), s.Radius(theme.TokensOf().Radius),
	).Label(title).Focusable().FocusRing(false)
	b.Children(func() {
		components.TraceLine(icon, title, "›", components.TraceDone)
	})
	b.OnClick(action)
	return b
}

func actionButton(label string, icon *ui.SVG, onClick func()) ui.Element {
	b := components.Button("", components.ButtonProps{
		Variant: components.ButtonGhost, Size: components.ButtonSizeIconSM, Icon: icon, Title: label,
	}).Style(s.Radius(999))
	if onClick != nil {
		b.OnClick(onClick)
	}
	return components.Tooltip(b, label)
}

// richText parses inline code and bold spans in a prose paragraph.
func richText(text string) ui.Element {
	tk := theme.TokensOf()
	e := ui.RichText(func() {
		for len(text) > 0 {
			bi := strings.Index(text, "**")
			ci := strings.Index(text, "`")
			next := -1
			var kind byte
			if bi >= 0 && (ci < 0 || bi < ci) {
				next, kind = bi, '*'
			} else if ci >= 0 {
				next, kind = ci, '`'
			}
			if next < 0 {
				ui.Text(text)
				return
			}
			if next > 0 {
				ui.Text(text[:next])
			}
			rest := text[next+1:]
			if kind == '*' {
				rest = text[next+2:]
				end := strings.Index(rest, "**")
				if end < 0 {
					ui.Text(text[next:])
					return
				}
				ui.Text(rest[:end]).Style(s.FontWeight(600))
				text = rest[end+2:]
				continue
			}
			end := strings.Index(rest, "`")
			if end < 0 {
				ui.Text(text[next:])
				return
			}
			ui.Text(rest[:end]).Style(
				s.Font("Geist Mono"), s.FontSize(12.6), s.Background(tk.Muted), s.Radius(6), s.Padding(2, 4),
			)
			text = rest[end+1:]
		}
	})
	e.Style(s.FontSize(14), s.LineHeight(1.625), s.TextColor(tk.Foreground))
	return e
}

// markdown renders prose paragraphs, bullets and fenced code blocks.
func markdown(text string) ui.Element {
	e := ui.Column().Style(s.Gap(10), s.Width(s.Fill))
	e.Children(func() {
		lines := strings.Split(strings.TrimSpace(text), "\n")
		var para []string
		flush := func() {
			if len(para) == 0 {
				return
			}
			join := ""
			for i, line := range para {
				if i > 0 {
					join += " "
				}
				join += line
			}
			richText(join)
			para = nil
		}
		for i := 0; i < len(lines); i++ {
			line := lines[i]
			trim := strings.TrimSpace(line)
			switch {
			case strings.HasPrefix(trim, "```"):
				flush()
				var code []string
				for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```"); i++ {
					code = append(code, lines[i])
				}
				components.CodeBlockWith(components.CodeBlockProps{}, func() {
					components.CodeBlockContent(strings.Join(code, "\n"), components.CodeBlockContentProps{Wrap: true})
				})
			case strings.HasPrefix(trim, "- "):
				flush()
				ui.Row().Style(s.Gap(8), s.Width(s.Fill), s.Align(s.Start)).Children(func() {
					ui.Text("•").Style(s.FontSize(14), s.LineHeight(1.625), s.TextColor(theme.TokensOf().MutedForeground))
					richText(strings.TrimPrefix(trim, "- "))
				})
			case trim == "":
				flush()
			default:
				para = append(para, trim)
			}
		}
		flush()
	})
	return e
}
