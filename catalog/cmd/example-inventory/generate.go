package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const catalogPath = "github.com/mingslife/shadcn-mygo-website/catalog"

type catalogDependencyError struct{ path string }

func (e *catalogDependencyError) Error() string {
	return fmt.Sprintf("catalog dependency %s requires flattening", e.path)
}

type packageInfo struct {
	Dir, ImportPath, Export string
	GoFiles                 []string
}

func listPackages(root string) (map[string]packageInfo, error) {
	args := []string{"list", "-deps", "-export", "-json"}
	for _, target := range targets {
		args = append(args, "./"+target)
	}
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w: %s", err, commandStderr(err))
	}
	packages := map[string]packageInfo{}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p packageInfo
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		packages[p.ImportPath] = p
	}
	return packages, nil
}

func commandStderr(err error) string {
	if e, ok := err.(*exec.ExitError); ok {
		return string(e.Stderr)
	}
	return ""
}

type unit struct {
	node ast.Node
	decl ast.Decl
}

// embedDecl converts the simple single-file string/[]byte embed form to an
// equivalent literal. Other embed forms must not be silently discarded.
func (p *parsedPackage) embedDecl(u *unit) (ast.Decl, error) {
	var directive string
	for _, cg := range p.fileOf[u.node].Comments {
		for _, c := range cg.List {
			if strings.HasPrefix(c.Text, "//go:embed ") && c.End() < u.node.Pos() &&
				p.fset.Position(u.node.Pos()).Line-p.fset.Position(c.End()).Line <= 1 {
				directive = strings.TrimSpace(strings.TrimPrefix(c.Text, "//go:embed "))
			}
		}
	}
	if directive == "" {
		return u.decl, nil
	}
	spec, ok := u.node.(*ast.ValueSpec)
	if !ok || len(spec.Names) != 1 || len(spec.Values) != 0 ||
		strings.ContainsAny(directive, "*?[ \t\"`") || !filepath.IsLocal(directive) {
		return nil, fmt.Errorf("unsupported go:embed form at %s", p.fset.Position(u.node.Pos()))
	}
	value, err := os.ReadFile(filepath.Join(filepath.Dir(p.fset.Position(u.node.Pos()).Filename), directive))
	if err != nil {
		return nil, fmt.Errorf("read embedded asset %s: %w", directive, err)
	}
	var expr ast.Expr = &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(string(value))}
	typ := p.info.Defs[spec.Names[0]].Type()
	if types.Identical(typ, types.NewSlice(types.Typ[types.Byte])) {
		expr = &ast.CallExpr{Fun: &ast.ArrayType{Elt: ast.NewIdent("byte")}, Args: []ast.Expr{expr}}
	} else if !types.Identical(typ, types.Typ[types.String]) {
		return nil, fmt.Errorf("unsupported go:embed type %s at %s", typ, p.fset.Position(u.node.Pos()))
	}
	copySpec := *spec
	copySpec.Values = []ast.Expr{expr}
	return &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&copySpec}}, nil
}

type parsedPackage struct {
	fset    *token.FileSet
	info    *types.Info
	pkg     *types.Package
	objects map[types.Object]*unit
	methods map[*types.TypeName][]*unit
	inits   []*unit
	byUnit  []*unit
	fileOf  map[ast.Node]*ast.File
}

// initTouchesSelected follows same-package declarations referenced by init,
// including helper functions and variable initializers.
func initTouchesSelected(p *parsedPackage, init *unit, selected func(*unit) bool) bool {
	queue := []*unit{init}
	seen := map[*unit]bool{init: true}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		found := false
		ast.Inspect(u.node, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			dep := p.objects[p.info.Uses[id]]
			if dep == nil {
				return true
			}
			if selected(dep) {
				found = true
			}
			if !seen[dep] {
				seen[dep] = true
				queue = append(queue, dep)
			}
			return true
		})
		if found {
			return true
		}
	}
	return false
}

func loadPackage(p packageInfo, packages map[string]packageInfo) (*parsedPackage, error) {
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range p.GoFiles {
		f, err := parser.ParseFile(fset, filepath.Join(p.Dir, name), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	lookup := func(path string) (io.ReadCloser, error) {
		p, ok := packages[path]
		if !ok || p.Export == "" {
			return nil, fmt.Errorf("no export data for %s", path)
		}
		return os.Open(p.Export)
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "gc", lookup)}
	pkg, err := conf.Check(p.ImportPath, fset, files, info)
	if err != nil {
		return nil, fmt.Errorf("type checking %s: %w", p.ImportPath, err)
	}
	res := &parsedPackage{
		fset: fset, info: info, pkg: pkg, objects: map[types.Object]*unit{},
		methods: map[*types.TypeName][]*unit{}, fileOf: map[ast.Node]*ast.File{},
	}
	add := func(n ast.Node, d ast.Decl, f *ast.File) *unit {
		u := &unit{node: n, decl: d}
		res.byUnit = append(res.byUnit, u)
		res.fileOf[n] = f
		return u
	}
	for _, f := range files {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				u := add(d, d, f)
				if d.Name.Name == "init" {
					// Registration is not part of an independent example.
					if filepath.Base(fset.Position(d.Pos()).Filename) != "register.go" {
						res.inits = append(res.inits, u)
					}
					continue
				}
				obj := info.Defs[d.Name]
				res.objects[obj] = u
				if d.Recv != nil {
					fn, _ := obj.(*types.Func)
					if fn != nil {
						recv := fn.Type().(*types.Signature).Recv().Type()
						if ptr, ok := recv.(*types.Pointer); ok {
							recv = ptr.Elem()
						}
						if named, ok := types.Unalias(recv).(*types.Named); ok {
							res.methods[named.Obj()] = append(res.methods[named.Obj()], u)
						}
					}
				}
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				if d.Tok == token.CONST {
					// Keep the whole const group: implicit values and iota depend
					// on preceding specs and their positions.
					u := add(d, d, f)
					for _, spec := range d.Specs {
						for _, id := range spec.(*ast.ValueSpec).Names {
							res.objects[info.Defs[id]] = u
						}
					}
					continue
				}
				for _, spec := range d.Specs {
					copyDecl := &ast.GenDecl{Tok: d.Tok, Specs: []ast.Spec{spec}}
					u := add(spec, copyDecl, f)
					switch s := spec.(type) {
					case *ast.ValueSpec:
						for _, id := range s.Names {
							res.objects[info.Defs[id]] = u
						}
					case *ast.TypeSpec:
						res.objects[info.Defs[s.Name]] = u
					}
				}
			}
		}
	}
	return res, nil
}

func (p *parsedPackage) extract(e entry) (string, error) {
	obj := p.pkg.Scope().Lookup(e.Function)
	if obj == nil || p.objects[obj] == nil {
		return "", fmt.Errorf("entry %s not found", e.Function)
	}
	selected := map[*unit]bool{}
	usedObjects := map[types.Object]bool{obj: true}
	imports := map[string]string{}
	blankImports := map[string]bool{}
	var queue []*unit
	include := func(u *unit) {
		if u != nil && !selected[u] {
			selected[u] = true
			queue = append(queue, u)
		}
	}
	include(p.objects[obj])
	var processErr error
	addImport := func(alias, path string) {
		if old, ok := imports[alias]; ok && old != path {
			processErr = fmt.Errorf("import alias %s conflicts: %s and %s", alias, old, path)
		}
		if strings.HasPrefix(path, catalogPath+"/") {
			processErr = &catalogDependencyError{path: path}
		}
		imports[alias] = path
	}
	for {
		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, spec := range p.fileOf[u.node].Imports {
				path, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return "", err
				}
				if spec.Name != nil && isCatalog(path) && (spec.Name.Name == "_" || spec.Name.Name == ".") {
					return "", fmt.Errorf("side-effect-only or dot catalog import %s is unsupported", path)
				}
				if spec.Name != nil && spec.Name.Name == "_" {
					// The embed directive is replaced by a literal below.
					if path != "embed" {
						blankImports[path] = true
					}
				}
			}
			ast.Inspect(u.node, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				ref := p.info.Uses[id]
				if imp, ok := ref.(*types.PkgName); ok {
					addImport(imp.Name(), imp.Imported().Path())
				}
				if ref != nil && ref.Pkg() == p.pkg {
					usedObjects[ref] = true
					include(p.objects[ref])
					if typ, ok := ref.(*types.TypeName); ok {
						for _, method := range p.methods[typ] {
							include(method)
						}
					}
				}
				return true
			})
			if processErr != nil {
				return "", processErr
			}
		}
		// Conservatively include non-registration init functions touching
		// selected package objects, then close dependencies again.
		changed := false
		for _, init := range p.inits {
			if foreign := catalogInitDependency(p, init); foreign != "" {
				return "", fmt.Errorf("init in %s references catalog package %s; initialization effects cannot be safely extracted", p.pkg.Path(), foreign)
			}
			if selected[init] {
				continue
			}
			if initTouchesSelected(p, init, func(u *unit) bool { return selected[u] }) {
				include(init)
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	if e.Wrapper != "" {
		// The wrapper lives in register.go; resolve its imports with type info,
		// rather than guessing package names from strings.
		parts := strings.SplitN(e.Wrapper, " = ", 2)
		if len(parts) != 2 {
			return "", fmt.Errorf("invalid wrapper")
		}
		uses := map[string]bool{}
		expr, err := parser.ParseExpr(parts[1])
		if err != nil {
			return "", err
		}
		ast.Inspect(expr, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if ok {
				if id, ok := sel.X.(*ast.Ident); ok {
					uses[id.Name] = true
				}
			}
			return true
		})
		for node, obj := range p.info.Implicits {
			spec, ok := node.(*ast.ImportSpec)
			imp, valid := obj.(*types.PkgName)
			if ok && valid && uses[imp.Name()] && strings.HasSuffix(p.fset.Position(spec.Pos()).Filename, "/register.go") {
				addImport(imp.Name(), imp.Imported().Path())
			}
		}
		for id, obj := range p.info.Defs {
			imp, ok := obj.(*types.PkgName)
			if ok && uses[imp.Name()] && strings.HasSuffix(p.fset.Position(id.Pos()).Filename, "/register.go") {
				addImport(imp.Name(), imp.Imported().Path())
			}
		}
		if processErr != nil {
			return "", processErr
		}
	}
	var b strings.Builder
	b.WriteString("package example\n\n")
	if len(imports) > 0 || len(blankImports) > 0 {
		b.WriteString("import (\n")
		aliases := make([]string, 0, len(imports))
		importedPaths := map[string]bool{}
		for alias := range imports {
			aliases = append(aliases, alias)
			importedPaths[imports[alias]] = true
		}
		sort.Strings(aliases)
		for _, alias := range aliases {
			fmt.Fprintf(&b, "%s %s\n", alias, strconv.Quote(imports[alias]))
		}
		var blankPaths []string
		for path := range blankImports {
			if !importedPaths[path] {
				blankPaths = append(blankPaths, path)
			}
		}
		sort.Strings(blankPaths)
		for _, path := range blankPaths {
			fmt.Fprintf(&b, "_ %s\n", strconv.Quote(path))
		}
		b.WriteString(")\n\n")
	}
	for _, u := range p.byUnit {
		if selected[u] {
			decl, err := p.embedDecl(u)
			if err != nil {
				return "", err
			}
			// Literal-only parallel variable declarations can be safely
			// reduced independently, without changing evaluation side effects.
			if spec, ok := u.node.(*ast.ValueSpec); ok && decl == u.decl && len(spec.Names) > 1 && len(spec.Names) == len(spec.Values) {
				allLiteral := true
				for _, value := range spec.Values {
					if _, ok := value.(*ast.BasicLit); !ok {
						allLiteral = false
					}
				}
				if allLiteral {
					var names []*ast.Ident
					var values []ast.Expr
					for i, name := range spec.Names {
						if usedObjects[p.info.Defs[name]] {
							names = append(names, name)
							values = append(values, spec.Values[i])
						}
					}
					if len(names) > 0 && len(names) < len(spec.Names) {
						copySpec := *spec
						copySpec.Names, copySpec.Values = names, values
						decl = &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&copySpec}}
					}
				}
			}
			text, err := source(p.fset, decl)
			if err != nil {
				return "", err
			}
			b.WriteString(text)
			b.WriteString("\n\n")
		}
	}
	if p.pkg.Scope().Lookup("ExampleView") != nil {
		return "", fmt.Errorf("ExampleView conflicts with an existing declaration")
	}
	if e.Wrapper == "" {
		fmt.Fprintf(&b, "func ExampleView() { %s() }\n", e.Function)
	} else {
		parts := strings.SplitN(e.Wrapper, " = ", 2)
		fmt.Fprintf(&b, "func ExampleView() { %s := %s; (%s)() }\n", parts[0], e.Function, parts[1])
	}
	out, err := format.Source([]byte(b.String()))
	if err != nil {
		return "", fmt.Errorf("format output: %w", err)
	}
	return string(out), nil
}

// verifyGenerated compiles each output as a separate package in the catalog
// module. The temporary directory is always removed, including on failure.
func verifyGenerated(root string, generated map[string]string) error {
	dir, err := os.MkdirTemp(root, "example-verify-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	names := make([]string, 0, len(generated))
	for name := range generated {
		names = append(names, name)
	}
	sort.Strings(names)
	for i, name := range names {
		f, err := parser.ParseFile(token.NewFileSet(), "example.go", generated[name], parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("%s: parse generated imports: %w", name, err)
		}
		for _, spec := range f.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return fmt.Errorf("%s: invalid import: %w", name, err)
			}
			if isCatalog(path) || path == catalogPath {
				return fmt.Errorf("%s: catalog import %s is not standalone", name, path)
			}
		}
		sub := filepath.Join(dir, fmt.Sprintf("demo%04d", i))
		if err := os.Mkdir(sub, 0700); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(sub, "example.go"), []byte(generated[name]), 0600); err != nil {
			return err
		}
	}
	cmd := exec.Command("go", "test", "./"+filepath.Base(dir)+"/...")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		var mapping strings.Builder
		for i, name := range names {
			if bytes.Contains(output, []byte(fmt.Sprintf("demo%04d", i))) {
				fmt.Fprintf(&mapping, "demo%04d = %s\n", i, name)
			}
		}
		return fmt.Errorf("generated Go failed compilation:\n%s%s", mapping.String(), output)
	}
	return nil
}

func generate(root string, entries []entry, partial bool) (map[string]string, error) {
	packages, err := listPackages(root)
	if err != nil {
		return nil, err
	}
	loaded := map[string]*parsedPackage{}
	result := map[string]string{}
	var failures []string
	for _, e := range entries {
		p := loaded[e.Package]
		if p == nil {
			info, ok := packages[catalogPath+"/"+e.Package]
			if !ok {
				return nil, fmt.Errorf("missing package %s", e.Package)
			}
			p, err = loadPackage(info, packages)
			if err != nil {
				return nil, err
			}
			loaded[e.Package] = p
		}
		text, err := p.extract(e)
		var catalogErr *catalogDependencyError
		if errors.As(err, &catalogErr) {
			text, err = flatten(p, e, packages)
		}
		if err != nil {
			failures = append(failures, e.Name+": "+err.Error())
		} else {
			result[e.Name] = text
		}
	}
	if len(failures) > 0 {
		if !partial {
			return nil, fmt.Errorf("%d examples could not be generated:\n%s", len(failures), strings.Join(failures, "\n"))
		}
		fmt.Fprintln(os.Stderr, "Skipped examples:\n"+strings.Join(failures, "\n"))
	}
	if err := verifyGenerated(root, result); err != nil {
		return nil, err
	}
	return result, nil
}
