package codeblock

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

const snippet = `package main

import "fmt"

func main() {
    fmt.Println("Hello, world!")
}`

const diff = `func greet(name string) {
-    println("hi " + name)
+    fmt.Printf("Hello, %s!\n", name)
}`

// Demo is a titled Go file with line numbers and the copy action.
func Demo(c *ui.Context) {
	ui.Column(c).Width(480).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockHeader(c, "main.go", func() {
				components.CodeBlockCopyButton(c, snippet)
			})
			components.CodeBlockContent(c, snippet, components.CodeBlockContentProps{LineNumbers: true})
		})
	})
}

// Diff marks the changed lines.
func Diff(c *ui.Context) {
	ui.Column(c).Width(480).Children(func() {
		components.CodeBlock(c, func() {
			components.CodeBlockHeader(c, "greet.go", func() {
				components.CodeBlockCopyButton(c, diff)
			})
			components.CodeBlockContent(c, diff, components.CodeBlockContentProps{
				States: map[int]components.CodeBlockLineState{1: components.CodeBlockRemoved, 2: components.CodeBlockAdded},
			})
			components.CodeBlockFooter(c, func() {
				ui.Text(c, "2 changes").FontSize(12).
					TextColor(theme.TokensOf(c).MutedForeground)
			})
		})
	})
}
