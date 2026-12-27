package aielements

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

type fileNode struct {
	name, path string
	folder     bool
	children   []fileNode
}

var fileTree = []fileNode{
	{name: "app", path: "app", folder: true, children: []fileNode{
		{name: "layout.tsx", path: "app/layout.tsx"},
		{name: "page.tsx", path: "app/page.tsx"},
	}},
	{name: "components", path: "components", folder: true, children: []fileNode{
		{name: "ui", path: "components/ui", folder: true, children: []fileNode{
			{name: "button.tsx", path: "components/ui/button.tsx"},
		}},
		{name: "login-form.tsx", path: "components/login-form.tsx"},
	}},
}

// fileTreeFrame pads a row by one pixel: the row box is 28 tall and 2 wider
// than its pill, as the docs' button clips its background to the padding box
// inside its transparent border, leaving a 2px gap between neighbouring pills.
func fileTreeFrame(content func()) ui.Element {
	e := ui.Column().Style(s.Width(s.Fill), s.Padding(1))
	e.Children(content)
	return e
}

// styleFileTreeRow dresses a row's ghost sm button as the docs' rhea one: 26
// inside the frame, 12 px sides, 4 gap, 14 text, pill radius, and the accent
// foreground when selected.
func styleFileTreeRow(b ui.Element, label string, on bool) {
	tk := theme.TokensOf()
	fg := tk.Foreground
	if on {
		fg = tk.AccentForeground
	}
	b.Style(
		s.Height(26), s.Width(s.Fill), s.Radius(999),
		s.Justify(s.Start), s.Align(s.Center), s.Gap(4),
		s.PaddingStart(12), s.PaddingEnd(12),
		s.FontSize(14), s.FontWeight(400), s.TextColor(fg),
	).Label(label)
}

func fileTreeFolder(node fileNode, selected *ui.Signal[string]) {
	open := ui.NewSignal(true)
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		// New builds the trigger under the frame, so the trigger sits inside it.
		var parts components.CollapsibleParts
		fileTreeFrame(func() {
			parts = components.CollapsibleNew(open)
			trigger := components.StyleButton(parts.Trigger(), "", components.ButtonProps{
				Variant: components.ButtonGhost, Size: components.ButtonSizeSM,
			})
			styleFileTreeRow(trigger, node.name, false)
			trigger.Children(func() {
				ui.Icon(chevronRight).Style(s.FontSize(16), s.NoShrink(true), s.Rotate(func() float32 { return 90 * parts.Progress() }))
				ui.Icon(folderIcon).Style(s.FontSize(16), s.NoShrink(true))
				ui.Text(node.name).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(400))
			})
		})
		parts.Content(func() {
			// Padding, not margin: the children keep ending at the tree's right
			// edge, each level 16 narrower, as the docs' ml-4 flex column does.
			ui.Column().Style(s.Width(s.Fill), s.PaddingStart(16)).Children(func() {
				for _, child := range node.children {
					fileTreeNode(child, selected)
				}
			})
		}, s.Width(s.Fill))
	})
}

func fileTreeNode(node fileNode, selected *ui.Signal[string]) {
	if node.folder {
		fileTreeFolder(node, selected)
		return
	}
	ui.Dynamic(func() {
		tk := theme.TokensOf()
		on := selected.Get() == node.path
		fileTreeFrame(func() {
			row := components.Button("", components.ButtonProps{
				Variant: components.ButtonGhost, Size: components.ButtonSizeSM,
			})
			styleFileTreeRow(row, node.name, on)
			if on {
				row.Style(s.Background(tk.Accent))
			}
			row.Children(func() {
				fg := tk.Foreground
				if on {
					fg = tk.AccentForeground
				}
				ui.Icon(fileIcon).Style(s.FontSize(16), s.NoShrink(true), s.TextColor(fg))
				ui.Text(node.name).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(400), s.TextColor(fg))
			})
			row.OnClick(func() { selected.Set(node.path) })
		})
	})
}

// FileTreeDemo is the explorer of two folders: folders collapse, files pick
// a row and the selected file keeps the accent fill.
func FileTreeDemo() {
	selected := ui.NewSignal("components/ui/button.tsx")
	ui.Column().Style(s.Width(previewWidth(320)), s.PaddingY(24)).Children(func() {
		for _, node := range fileTree {
			fileTreeNode(node, selected)
		}
	})
}
