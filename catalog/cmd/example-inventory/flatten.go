package main

import (
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"sort"
	"strconv"
	"strings"
)

// A reserved prefix prevents renamed package objects from being captured by a
// local declaration or colliding with an existing package-level name.
const flatPrefix = "__catalog_flat_"

func packagePrefix(path string) string {
	return flatPrefix + hex.EncodeToString([]byte(path)) + "_"
}

type flatUnit struct {
	p *parsedPackage
	u *unit
}

type flattenState struct {
	root     *parsedPackage
	packages map[string]packageInfo
	loaded   map[string]*parsedPackage
	selected map[flatUnit]bool
	queue    []flatUnit
	imports  map[string]string
	blank    map[string]bool
	edges    map[string]map[string]bool
	err      error
}

func (s *flattenState) load(path string) *parsedPackage {
	if p := s.loaded[path]; p != nil {
		return p
	}
	info, ok := s.packages[path]
	if !ok {
		s.err = fmt.Errorf("catalog package %s is missing from go list", path)
		return nil
	}
	p, err := loadPackage(info, s.packages)
	if err != nil {
		s.err = err
		return nil
	}
	s.loaded[path] = p
	return p
}

func (s *flattenState) include(p *parsedPackage, u *unit) {
	if p == nil || u == nil {
		return
	}
	key := flatUnit{p, u}
	if !s.selected[key] {
		s.selected[key] = true
		s.queue = append(s.queue, key)
	}
}

func (s *flattenState) includeObject(p *parsedPackage, obj types.Object) {
	if obj == nil {
		return
	}
	u := p.objects[obj]
	if u == nil {
		s.err = fmt.Errorf("no source declaration for %s in %s", obj.Name(), p.pkg.Path())
		return
	}
	s.include(p, u)
	if typ, ok := obj.(*types.TypeName); ok {
		for _, method := range p.methods[typ] {
			s.include(p, method)
		}
	}
}

func (s *flattenState) addImport(alias, path string) {
	if old, exists := s.imports[alias]; exists && old != path {
		s.err = fmt.Errorf("import alias %s conflicts: %s and %s", alias, old, path)
		return
	}
	s.imports[alias] = path
}

func isCatalog(path string) bool { return strings.HasPrefix(path, catalogPath+"/") }

func catalogInitDependency(p *parsedPackage, init *unit) string {
	queue := []*unit{init}
	seen := map[*unit]bool{init: true}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		found := ""
		ast.Inspect(u.node, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			obj := p.info.Uses[id]
			if obj == nil || obj.Pkg() == nil {
				return true
			}
			if obj.Pkg() != p.pkg && isCatalog(obj.Pkg().Path()) {
				found = obj.Pkg().Path()
			} else if dep := p.objects[obj]; dep != nil && !seen[dep] {
				seen[dep] = true
				queue = append(queue, dep)
			}
			return true
		})
		if found != "" {
			return found
		}
	}
	return ""
}

func (s *flattenState) includeExternal(p *parsedPackage, obj types.Object) {
	path := obj.Pkg().Path()
	if s.edges[p.pkg.Path()] == nil {
		s.edges[p.pkg.Path()] = map[string]bool{}
	}
	s.edges[p.pkg.Path()][path] = true
	child := s.load(path)
	if child == nil {
		return
	}
	if obj.Parent() == obj.Pkg().Scope() {
		local := child.pkg.Scope().Lookup(obj.Name())
		if local == nil {
			s.err = fmt.Errorf("cannot resolve %s in %s", obj.Name(), path)
			return
		}
		s.includeObject(child, local)
		return
	}
	// A method may be selected via an inferred value, without any explicit
	// reference to its receiver type in the importing package.
	if fn, ok := obj.(*types.Func); ok {
		sig := fn.Type().(*types.Signature)
		if sig.Recv() != nil {
			recv := sig.Recv().Type()
			if ptr, ok := recv.(*types.Pointer); ok {
				recv = ptr.Elem()
			}
			if named, ok := types.Unalias(recv).(*types.Named); ok {
				local := child.pkg.Scope().Lookup(named.Obj().Name())
				if local == nil {
					s.err = fmt.Errorf("cannot resolve receiver %s in %s", named.Obj().Name(), path)
					return
				}
				s.includeObject(child, local)
				return
			}
		}
	}
	// Fields, locals and interface methods are not package declarations.
}

func (s *flattenState) visit(key flatUnit) {
	p, u := key.p, key.u
	for _, spec := range p.fileOf[u.node].Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			s.err = err
			return
		}
		if spec.Name != nil && spec.Name.Name == "." && isCatalog(path) {
			s.err = fmt.Errorf("dot import of catalog package %s is unsupported", path)
			return
		}
		if spec.Name != nil && spec.Name.Name == "_" && path != "embed" {
			if isCatalog(path) {
				s.err = fmt.Errorf("side-effect-only catalog import %s is unsupported", path)
				return
			}
			s.blank[path] = true
		}
	}
	ast.Inspect(u.node, func(n ast.Node) bool {
		if s.err != nil {
			return false
		}
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		if strings.HasPrefix(id.Name, flatPrefix) {
			s.err = fmt.Errorf("identifier %s uses reserved flattening prefix", id.Name)
			return false
		}
		obj := p.info.Uses[id]
		if imp, ok := obj.(*types.PkgName); ok {
			if !isCatalog(imp.Imported().Path()) {
				s.addImport(imp.Name(), imp.Imported().Path())
			}
			return true
		}
		if obj == nil || obj.Pkg() == nil {
			return true
		}
		if obj.Pkg() == p.pkg {
			if p.objects[obj] != nil {
				s.includeObject(p, obj)
			}
		} else if isCatalog(obj.Pkg().Path()) {
			s.includeExternal(p, obj)
		}
		return true
	})
}

// textEdit offsets refer to original bytes of the declaration, not formatted
// output. Rewriting typed identifiers avoids confusing fields and locals.
type textEdit struct {
	start, end int
	text       string
}

func (s *flattenState) render(key flatUnit) (string, error) {
	p, u := key.p, key.u
	decl, err := p.embedDecl(u)
	if err != nil {
		return "", err
	}
	if decl != u.decl {
		gen := decl.(*ast.GenDecl)
		spec := gen.Specs[0].(*ast.ValueSpec)
		name := spec.Names[0].Name
		if p != s.root {
			name = packagePrefix(p.pkg.Path()) + name
		}
		value, err := source(p.fset, spec.Values[0])
		if err != nil {
			return "", err
		}
		return "var " + name + " = " + value, nil
	}
	filename := p.fset.Position(u.node.Pos()).Filename
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	file := p.fset.File(u.node.Pos())
	start, end := file.Offset(u.node.Pos()), file.Offset(u.node.End())
	if start < 0 || end > len(data) || start > end {
		return "", fmt.Errorf("invalid declaration positions in %s", filename)
	}
	var edits []textEdit
	edit := func(startPos, endPos token.Pos, text string) {
		edits = append(edits, textEdit{file.Offset(startPos) - start, file.Offset(endPos) - start, text})
	}
	ast.Inspect(u.node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.StructType:
			for _, field := range n.Fields.List {
				if len(field.Names) != 0 {
					continue
				}
				// Renaming an embedded type also renames its implicit field;
				// rewriting those field selections requires additional analysis.
				ast.Inspect(field.Type, func(child ast.Node) bool {
					id, ok := child.(*ast.Ident)
					if !ok {
						return true
					}
					obj := p.info.Uses[id]
					if typ, ok := obj.(*types.TypeName); ok && typ.Pkg() != nil &&
						(isCatalog(typ.Pkg().Path()) && typ.Pkg().Path() != s.root.pkg.Path()) {
						err = fmt.Errorf("embedded catalog type %s cannot safely be renamed", typ.Name())
					}
					return true
				})
			}
		case *ast.SelectorExpr:
			if id, ok := n.X.(*ast.Ident); ok {
				if imp, ok := p.info.Uses[id].(*types.PkgName); ok && isCatalog(imp.Imported().Path()) {
					edit(id.Pos(), n.Sel.Pos(), "")
				}
			}
		case *ast.Ident:
			// init is special: it must retain its spelling in the merged
			// package or the Go runtime will never invoke it.
			if n.Name == "init" && p.info.Defs[n] != nil {
				return true
			}
			obj := p.info.Uses[n]
			if obj == nil {
				obj = p.info.Defs[n]
			}
			if obj == nil || obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
				return true
			}
			path := obj.Pkg().Path()
			if isCatalog(path) && path != s.root.pkg.Path() {
				edit(n.Pos(), n.End(), packagePrefix(path)+n.Name)
			}
		}
		return true
	})
	if err != nil {
		return "", err
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].start > edits[j].start })
	raw := string(data[start:end])
	last := len(raw)
	for _, e := range edits {
		if e.start < 0 || e.end > last || e.start > e.end {
			return "", fmt.Errorf("overlapping or invalid rewrite in %s", filename)
		}
		raw = raw[:e.start] + e.text + raw[e.end:]
		last = e.start
	}
	if _, ok := u.node.(ast.Spec); ok {
		raw = u.decl.(*ast.GenDecl).Tok.String() + " " + raw
	}
	return raw, nil
}

func (s *flattenState) order() ([]*parsedPackage, error) {
	marks := map[string]int{}
	var result []*parsedPackage
	var visit func(string) error
	visit = func(path string) error {
		if marks[path] == 1 {
			return fmt.Errorf("catalog import cycle involving %s", path)
		}
		if marks[path] == 2 {
			return nil
		}
		marks[path] = 1
		var children []string
		for dep := range s.edges[path] {
			children = append(children, dep)
		}
		sort.Strings(children)
		for _, dep := range children {
			if err := visit(dep); err != nil {
				return err
			}
		}
		marks[path] = 2
		result = append(result, s.loaded[path])
		return nil
	}
	if err := visit(s.root.pkg.Path()); err != nil {
		return nil, err
	}
	return result, nil
}

func flatten(root *parsedPackage, e entry, packages map[string]packageInfo) (string, error) {
	s := &flattenState{
		root: root, packages: packages, loaded: map[string]*parsedPackage{root.pkg.Path(): root},
		selected: map[flatUnit]bool{}, imports: map[string]string{}, blank: map[string]bool{},
		edges: map[string]map[string]bool{},
	}
	entryObj := root.pkg.Scope().Lookup(e.Function)
	if entryObj == nil {
		return "", fmt.Errorf("entry %s not found", e.Function)
	}
	s.includeObject(root, entryObj)
	for {
		for len(s.queue) > 0 && s.err == nil {
			key := s.queue[0]
			s.queue = s.queue[1:]
			s.visit(key)
		}
		if s.err != nil {
			return "", s.err
		}
		changed := false
		for _, p := range s.loaded {
			for _, init := range p.inits {
				if s.selected[flatUnit{p, init}] {
					continue
				}
				// Catalog references inside init can trigger cross-package
				// effects even when no selected local object is referenced.
				// Do not guess whether such effects can be discarded.
				foreignInit := catalogInitDependency(p, init)
				if foreignInit != "" {
					return "", fmt.Errorf("init in %s references catalog package %s; initialization effects cannot be safely flattened", p.pkg.Path(), foreignInit)
				}
				if initTouchesSelected(p, init, func(u *unit) bool { return s.selected[flatUnit{p, u}] }) {
					s.include(p, init)
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
	order, err := s.order()
	if err != nil {
		return "", err
	}
	// Cross-package init runs before a dependent package's variable
	// initializers, but all variables precede init in a merged package. Reject
	// that situation instead of silently changing initialization semantics.
	for i, p := range order {
		hasInit := false
		for _, init := range p.inits {
			hasInit = hasInit || s.selected[flatUnit{p, init}]
		}
		if !hasInit {
			continue
		}
		for _, dependent := range order[i+1:] {
			for _, u := range dependent.byUnit {
				if spec, ok := u.node.(*ast.ValueSpec); ok && len(spec.Values) > 0 && s.selected[flatUnit{dependent, u}] {
					if gen, ok := u.decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
						return "", fmt.Errorf("cannot safely preserve init order of %s before variable initialization in %s", p.pkg.Path(), dependent.pkg.Path())
					}
				}
			}
		}
	}
	// Wrapper imports originate in register.go, outside the selected units.
	var wrapperParts []string
	if e.Wrapper != "" {
		wrapperParts = strings.SplitN(e.Wrapper, " = ", 2)
		if len(wrapperParts) != 2 {
			return "", fmt.Errorf("invalid wrapper")
		}
		expr, err := parser.ParseExpr(wrapperParts[1])
		if err != nil {
			return "", err
		}
		uses := map[string]bool{}
		ast.Inspect(expr, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok {
					uses[id.Name] = true
				}
			}
			return true
		})
		for node, obj := range root.info.Implicits {
			spec, ok := node.(*ast.ImportSpec)
			imp, valid := obj.(*types.PkgName)
			if ok && valid && uses[imp.Name()] && strings.HasSuffix(root.fset.Position(spec.Pos()).Filename, "/register.go") {
				if isCatalog(imp.Imported().Path()) {
					return "", fmt.Errorf("catalog imports in wrappers are unsupported")
				}
				s.addImport(imp.Name(), imp.Imported().Path())
			}
		}
		for id, obj := range root.info.Defs {
			imp, ok := obj.(*types.PkgName)
			if ok && uses[imp.Name()] && strings.HasSuffix(root.fset.Position(id.Pos()).Filename, "/register.go") {
				if isCatalog(imp.Imported().Path()) {
					return "", fmt.Errorf("catalog imports in wrappers are unsupported")
				}
				s.addImport(imp.Name(), imp.Imported().Path())
			}
		}
		if s.err != nil {
			return "", s.err
		}
	}
	var b strings.Builder
	b.WriteString("package example\n\nimport (\n")
	var aliases []string
	paths := map[string]bool{}
	for alias, path := range s.imports {
		aliases = append(aliases, alias)
		paths[path] = true
	}
	sort.Strings(aliases)
	for _, alias := range aliases {
		fmt.Fprintf(&b, "%s %s\n", alias, strconv.Quote(s.imports[alias]))
	}
	var blanks []string
	for path := range s.blank {
		if !paths[path] {
			blanks = append(blanks, path)
		}
	}
	sort.Strings(blanks)
	for _, path := range blanks {
		fmt.Fprintf(&b, "_ %s\n", strconv.Quote(path))
	}
	b.WriteString(")\n\n")
	for _, p := range order {
		for _, u := range p.byUnit {
			if !s.selected[flatUnit{p, u}] {
				continue
			}
			text, err := s.render(flatUnit{p, u})
			if err != nil {
				return "", err
			}
			b.WriteString(text)
			b.WriteString("\n\n")
		}
	}
	if root.pkg.Scope().Lookup("ExampleView") != nil {
		return "", fmt.Errorf("ExampleView conflicts with an existing declaration")
	}
	if len(wrapperParts) == 0 {
		fmt.Fprintf(&b, "func ExampleView() { %s() }\n", e.Function)
	} else {
		fmt.Fprintf(&b, "func ExampleView() { %s := %s; (%s)() }\n", wrapperParts[0], e.Function, wrapperParts[1])
	}
	out, err := format.Source([]byte(b.String()))
	if err != nil {
		return "", fmt.Errorf("format flattened output: %w", err)
	}
	return string(out), nil
}
