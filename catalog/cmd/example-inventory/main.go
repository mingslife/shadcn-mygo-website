// Command example-inventory reports registered entry points or generates their
// standalone Go source with -generate.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

var targets = []string{
	"accordion", "aielements", "alert", "alertdialog", "aspectratio", "attachment",
	"avatar", "badge", "breadcrumb", "bubble", "button", "buttongroup",
	"calendar", "card", "carousel", "chart", "checkbox", "codeblock",
	"collapsible", "combobox", "command", "contextmenu", "datatable",
	"datepicker", "dialog", "direction", "drawer", "dropdownmenu", "empty", "field", "hovercard",
	"input", "inputgroup", "inputotp", "item", "kbd", "label", "marker", "menubar",
	"message", "messagescroller", "navigationmenu", "pagination", "popover",
	"progress", "questionnaire", "radiogroup", "resizable", "scrollarea", "selectui", "separator",
	"sheet", "sidebar", "skeleton", "slider", "spinner", "switchui",
	"table", "tabs", "textarea", "toast", "toggle", "togglegroup", "tooltip", "trace", "typography",
}

type entry struct {
	Name     string `json:"name"`
	Package  string `json:"package"`
	Function string `json:"function"`
	// Wrapper is the original registered function literal, whose view
	// parameter must be bound to Function when generating an example.
	Wrapper string `json:"wrapper,omitempty"`
}

func source(fset *token.FileSet, n ast.Node) (string, error) {
	var out strings.Builder
	if err := format.Node(&out, fset, n); err != nil {
		return "", err
	}
	return out.String(), nil
}

func stringLiteral(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

func registryAdd(e ast.Expr, alias string) (*ast.CallExpr, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Add" {
		return nil, false
	}
	id, ok := sel.X.(*ast.Ident)
	return call, ok && id.Name == alias
}

// parseRegister deliberately rejects unknown registration shapes rather than
// silently returning an incomplete manifest.
func parseRegister(pkg, path string) ([]entry, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}
	alias := ""
	for _, spec := range file.Imports {
		p, _ := strconv.Unquote(spec.Path.Value)
		if p == "github.com/mingslife/shadcn-mygo-website/catalog/registry" {
			alias = "registry"
			if spec.Name != nil {
				alias = spec.Name.Name
			}
		}
	}
	if alias == "" {
		return nil, fmt.Errorf("%s: registry import not found", path)
	}
	var result []entry
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "init" {
			continue
		}
		var helperName, prefix, wrapper string
		for _, stmt := range fn.Body.List {
			if assign, ok := stmt.(*ast.AssignStmt); ok {
				if len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
					return nil, fmt.Errorf("%s: unsupported registration helper", path)
				}
				id, ok := assign.Lhs[0].(*ast.Ident)
				lit, litOK := assign.Rhs[0].(*ast.FuncLit)
				if !ok || !litOK || helperName != "" || len(lit.Type.Params.List) != 2 || len(lit.Body.List) != 1 {
					return nil, fmt.Errorf("%s: unsupported registration helper", path)
				}
				es, ok := lit.Body.List[0].(*ast.ExprStmt)
				if !ok {
					return nil, fmt.Errorf("%s: unsupported helper body", path)
				}
				add, ok := registryAdd(es.X, alias)
				if !ok || len(add.Args) != 2 {
					return nil, fmt.Errorf("%s: helper does not register a view", path)
				}
				bin, ok := add.Args[0].(*ast.BinaryExpr)
				if !ok || bin.Op != token.ADD || len(lit.Type.Params.List[0].Names) != 1 {
					return nil, fmt.Errorf("%s: unsupported helper name", path)
				}
				param, ok := bin.Y.(*ast.Ident)
				p, pOK := stringLiteral(bin.X)
				if !ok || !pOK || param.Name != lit.Type.Params.List[0].Names[0].Name {
					return nil, fmt.Errorf("%s: unsupported helper prefix", path)
				}
				view, ok := add.Args[1].(*ast.FuncLit)
				if !ok || len(lit.Type.Params.List[1].Names) != 1 {
					return nil, fmt.Errorf("%s: unsupported helper view", path)
				}
				wrapper, err = source(fset, view)
				if err != nil {
					return nil, err
				}
				// Include the parameter name so consumers need not guess the binding.
				wrapper = lit.Type.Params.List[1].Names[0].Name + " = " + wrapper
				helperName, prefix = id.Name, p
				continue
			}
			es, ok := stmt.(*ast.ExprStmt)
			if !ok {
				return nil, fmt.Errorf("%s: unsupported init statement", path)
			}
			call, direct := registryAdd(es.X, alias)
			if !direct {
				call, ok = es.X.(*ast.CallExpr)
				if !ok {
					return nil, fmt.Errorf("%s: unsupported registration", path)
				}
				id, ok := call.Fun.(*ast.Ident)
				if !ok || helperName == "" || id.Name != helperName {
					return nil, fmt.Errorf("%s: unknown registration call", path)
				}
			}
			if len(call.Args) != 2 {
				return nil, fmt.Errorf("%s: expected two registration arguments", path)
			}
			name, ok := stringLiteral(call.Args[0])
			if !ok {
				return nil, fmt.Errorf("%s: non-literal registration name", path)
			}
			view, ok := call.Args[1].(*ast.Ident)
			if !ok {
				return nil, fmt.Errorf("%s: non-identifier entry point", path)
			}
			item := entry{Name: name, Package: pkg, Function: view.Name}
			if !direct {
				item.Name = prefix + name
				item.Wrapper = wrapper
			}
			result = append(result, item)
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("%s: no registrations", path)
	}
	return result, nil
}

func inventory(root string) ([]entry, error) {
	var entries []entry
	seen := map[string]bool{}
	for _, pkg := range targets {
		found, err := parseRegister(pkg, filepath.Join(root, pkg, "register.go"))
		if err != nil {
			return nil, err
		}
		for _, item := range found {
			if seen[item.Name] {
				return nil, fmt.Errorf("duplicate demo %q", item.Name)
			}
			seen[item.Name] = true
			entries = append(entries, item)
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries, nil
}

func main() {
	generateSource := flag.Bool("generate", false, "generate a JSON map of demo ID to Go source")
	partial := flag.Bool("partial", false, "allow unsupported demos to be skipped (with -generate)")
	outputPath := flag.String("out", "", "write output atomically to this file (default stdout)")
	flag.Parse()
	root := "."
	if flag.NArg() > 1 || (*partial && !*generateSource) {
		fmt.Fprintln(os.Stderr, "usage: example-inventory [-generate [-partial]] [catalog-root]")
		os.Exit(2)
	}
	if flag.NArg() == 1 {
		root = flag.Arg(0)
	}
	entries, err := inventory(root)
	var output any = entries
	if err == nil && *generateSource {
		output, err = generate(root, entries, *partial)
	}
	if err == nil {
		var outputFile *os.File
		if *outputPath != "" {
			outputFile, err = os.CreateTemp(filepath.Dir(*outputPath), ".example-sources-*")
		} else {
			outputFile = os.Stdout
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		encoder := json.NewEncoder(outputFile)
		encoder.SetIndent("", "  ")
		err = encoder.Encode(output)
		if outputFile != os.Stdout {
			closeErr := outputFile.Close()
			if err == nil {
				err = closeErr
			}
			if err == nil {
				err = os.Rename(outputFile.Name(), *outputPath)
			}
			_ = os.Remove(outputFile.Name())
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
